// Package postgres stores items in secret_items, their sealed secrets in secret_item_versions and
// their shares in secret_item_shares.
package postgres

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/vault/app"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

type PostgresItemRepository struct {
	db       *database.DB
	envelope *kms.Envelope
	recorder audit.Recorder[domain.Event]
}

var _ domain.ItemRepository = (*PostgresItemRepository)(nil)

// NewPostgresItemRepository seals with the secrets' own master key (SECRETS_KMS_KEY_ID), never the
// signing keys' one.
func NewPostgresItemRepository(db *database.DB, envelope *kms.Envelope, auditLog audit.Log) *PostgresItemRepository {
	return &PostgresItemRepository{db: db, envelope: envelope, recorder: audit.NewRecorder(auditLog, app.AuditEventOf)}
}

// NextID makes a random ID. A collision fails the insert (primary key).
func (r *PostgresItemRepository) NextID(_ context.Context) (_ domain.ItemID, err error) {
	defer derrors.Wrap(&err, "vault.PostgresItemRepository.NextID")
	random, err := secret.RandomString(domain.ItemIDRandomLength)
	if err != nil {
		return domain.ItemID{}, err
	}
	return domain.NewItemID(domain.ItemIDPrefix + random)
}

var errNothingToSeal = errors.New("預ける秘密がありません")

func (r *PostgresItemRepository) Create(ctx context.Context, item *domain.Item) (err error) {
	defer derrors.Wrap(&err, "vault.PostgresItemRepository.Create")
	secretFields, ok := item.SecretToSeal()
	if !ok {
		return errNothingToSeal
	}
	// Sealed before the transaction: KMS is not called while rows are locked.
	sealed, err := r.envelope.Seal(ctx, secretFields.Plaintext(), sealingContext(item, item.Version()))
	if err != nil {
		return err
	}
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		querier := r.db.Q(ctx)
		_, err := querier.Exec(ctx, `
			INSERT INTO secret_items (id, group_id, kind, name, tags, usage, attributes, status, version, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
			item.ID().String(), item.GroupID().String(), item.Kind().String(), item.Name().String(),
			domain.Tags(item.Tags()), item.Usage().String(), item.Attributes().JSON(), item.Status().String(),
			item.Version(), item.CreatedAt(), item.UpdatedAt())
		if err := duplicate(err); err != nil {
			return err
		}
		_, err = querier.Exec(ctx, `
			INSERT INTO secret_item_versions (item_id, version, expires_at, ciphertext, encrypted_key, created_at)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			item.ID().String(), item.Version(), item.ExpiresAt(), sealed.Ciphertext, sealed.EncryptedKey, item.UpdatedAt())
		if err != nil {
			return err
		}
		return r.record(ctx, item)
	})
}

// Update compares updated_at, so that KMS is never called while the row is locked: the secret is
// sealed before the transaction, and the change is refused if the row moved meanwhile.
func (r *PostgresItemRepository) Update(ctx context.Context, id domain.ItemID, change func(context.Context, *domain.Item) error) (err error) {
	defer derrors.Wrap(&err, "vault.PostgresItemRepository.Update")
	item, err := r.Find(ctx, id)
	if err != nil {
		return err
	}
	if item == nil {
		return domain.ErrItemNotFound
	}
	read := item.UpdatedAt()
	if err := change(ctx, item); err != nil {
		return err
	}
	if len(item.Events()) == 0 {
		return nil
	}
	var sealed *kms.Sealed
	if secretFields, ok := item.SecretToSeal(); ok {
		s, err := r.envelope.Seal(ctx, secretFields.Plaintext(), sealingContext(item, item.Version()))
		if err != nil {
			return err
		}
		sealed = &s
	}
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		querier := r.db.Q(ctx)
		var updated time.Time
		err := querier.QueryRow(ctx, `SELECT updated_at FROM secret_items WHERE id = $1 FOR UPDATE`, id.String()).Scan(&updated)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return domain.ErrItemNotFound
		case err != nil:
			return err
		case !updated.Equal(read):
			return domain.ErrItemChanged
		}
		if item.IsDeleted() || item.SharesChanged() {
			if _, err := querier.Exec(ctx, `DELETE FROM secret_item_shares WHERE item_id = $1`, id.String()); err != nil {
				return err
			}
		}
		if item.IsDeleted() {
			if _, err := querier.Exec(ctx, `DELETE FROM secret_item_versions WHERE item_id = $1`, id.String()); err != nil {
				return err
			}
			if _, err := querier.Exec(ctx, `DELETE FROM secret_items WHERE id = $1`, id.String()); err != nil {
				return err
			}
			return r.record(ctx, item)
		}
		if _, err := querier.Exec(ctx, `
			UPDATE secret_items SET usage = $2, status = $3, version = $4, updated_at = $5,
			       rotation_interval_days = $6, rotation_failed_at = $7 WHERE id = $1`,
			id.String(), item.Usage().String(), item.Status().String(), item.Version(), item.UpdatedAt(),
			item.RotationInterval().Days(), item.RotationFailedAt()); err != nil {
			return err
		}
		if item.SharesChanged() {
			for _, share := range item.Shares() {
				if _, err := querier.Exec(ctx, `
					INSERT INTO secret_item_shares (item_id, group_id, expires_at, created_at) VALUES ($1, $2, $3, $4)`,
					id.String(), share.Group().String(), share.ExpiresAt(), share.CreatedAt()); err != nil {
					return err
				}
			}
		}
		if sealed != nil {
			if _, err := querier.Exec(ctx, `
				INSERT INTO secret_item_versions (item_id, version, expires_at, ciphertext, encrypted_key, created_at)
				VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (item_id, version) DO UPDATE -- a prepared secret
				SET expires_at = EXCLUDED.expires_at, ciphertext = EXCLUDED.ciphertext, encrypted_key = EXCLUDED.encrypted_key, created_at = EXCLUDED.created_at`,
				id.String(), item.Version(), item.ExpiresAt(), sealed.Ciphertext, sealed.EncryptedKey, item.UpdatedAt()); err != nil {
				return err
			}
			// Only the version before is kept, to go back to if the new secret is wrong (ADR-016 §6).
			if _, err := querier.Exec(ctx, `DELETE FROM secret_item_versions WHERE item_id = $1 AND version < $2`,
				id.String(), item.Version()-1); err != nil {
				return err
			}
		}
		return r.record(ctx, item)
	})
}

func (r *PostgresItemRepository) PrepareSecret(ctx context.Context, item *domain.Item, secret domain.SecretFields) (err error) {
	defer derrors.Wrap(&err, "vault.PostgresItemRepository.PrepareSecret")
	version := item.Version() + 1
	sealed, err := r.envelope.Seal(ctx, secret.Plaintext(), sealingContext(item, version))
	if err != nil {
		return err
	}
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		var current int64
		err := r.db.Q(ctx).QueryRow(ctx, `SELECT version FROM secret_items WHERE id = $1 FOR UPDATE`, item.ID().String()).Scan(&current)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return domain.ErrItemNotFound
		case err != nil:
			return err
		case current != item.Version():
			return domain.ErrItemChanged
		}
		_, err = r.db.Q(ctx).Exec(ctx, `
			INSERT INTO secret_item_versions (item_id, version, ciphertext, encrypted_key, created_at)
			VALUES ($1, $2, $3, $4, now()) ON CONFLICT (item_id, version) DO NOTHING`,
			item.ID().String(), version, sealed.Ciphertext, sealed.EncryptedKey)
		return err
	})
}

func (r *PostgresItemRepository) record(ctx context.Context, item *domain.Item) error {
	return r.recorder.Record(ctx, item.Events()...)
}

// duplicate turns a unique violation into the domain's error.
func duplicate(err error) error {
	switch constraint, _ := database.UniqueViolation(err); constraint {
	case "secret_items_pkey":
		return domain.ErrDuplicateItemID
	case "secret_items_group_id_name_key":
		return domain.ErrDuplicateItemName
	}
	return err
}

const selectItems = `
	SELECT i.id, i.group_id, i.kind, i.name, i.tags, i.usage, i.attributes::text, i.status, i.version,
	       v.expires_at, v.created_at, i.rotation_interval_days, i.rotation_failed_at, i.created_at, i.updated_at,
	       ARRAY(SELECT s.group_id FROM secret_item_shares s WHERE s.item_id = i.id ORDER BY s.created_at, s.group_id),
	       ARRAY(SELECT s.expires_at FROM secret_item_shares s WHERE s.item_id = i.id ORDER BY s.created_at, s.group_id),
	       ARRAY(SELECT s.created_at FROM secret_item_shares s WHERE s.item_id = i.id ORDER BY s.created_at, s.group_id)
	  FROM secret_items i
	  JOIN secret_item_versions v ON v.item_id = i.id AND v.version = i.version`

const itemsInOrder = ` ORDER BY i.created_at, i.id`

func (r *PostgresItemRepository) List(ctx context.Context) (_ []*domain.Item, err error) {
	defer derrors.Wrap(&err, "vault.PostgresItemRepository.List")
	return r.query(ctx, selectItems+itemsInOrder)
}

func (r *PostgresItemRepository) ListOf(ctx context.Context, groups []domain.GroupID) (_ []*domain.Item, err error) {
	defer derrors.Wrap(&err, "vault.PostgresItemRepository.ListOf")
	return r.query(ctx, selectItems+` WHERE i.group_id = ANY($1)`+itemsInOrder, groupIDs(groups))
}

func (r *PostgresItemRepository) ListOwnedOrSharedWith(ctx context.Context, groups []domain.GroupID) (_ []*domain.Item, err error) {
	defer derrors.Wrap(&err, "vault.PostgresItemRepository.ListOwnedOrSharedWith")
	return r.query(ctx, selectItems+`
		WHERE i.group_id = ANY($1)
		   OR EXISTS (SELECT 1 FROM secret_item_shares s WHERE s.item_id = i.id AND s.group_id = ANY($1))`+itemsInOrder,
		groupIDs(groups))
}

func groupIDs(groups []domain.GroupID) []string {
	ids := make([]string, len(groups))
	for i, group := range groups {
		ids[i] = group.String()
	}
	return ids
}

func (r *PostgresItemRepository) query(ctx context.Context, sql string, args ...any) ([]*domain.Item, error) {
	rows, err := r.db.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanItem)
}

func (r *PostgresItemRepository) Find(ctx context.Context, id domain.ItemID) (_ *domain.Item, err error) {
	defer derrors.Wrap(&err, "vault.PostgresItemRepository.Find")
	items, err := r.query(ctx, selectItems+` WHERE i.id = $1`, id.String())
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return items[0], nil
}

func (r *PostgresItemRepository) OpenSecret(ctx context.Context, id domain.ItemID, version int64) (_ domain.SecretFields, err error) {
	defer derrors.Wrap(&err, "vault.PostgresItemRepository.OpenSecret")
	item, err := r.Find(ctx, id)
	if err != nil {
		return domain.SecretFields{}, err
	}
	if item == nil {
		return domain.SecretFields{}, domain.ErrItemNotFound
	}
	var sealed kms.Sealed
	err = r.db.Q(ctx).QueryRow(ctx, `
		SELECT ciphertext, encrypted_key FROM secret_item_versions WHERE item_id = $1 AND version = $2`,
		id.String(), version).Scan(&sealed.Ciphertext, &sealed.EncryptedKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.SecretFields{}, domain.ErrItemNotFound
	}
	if err != nil {
		return domain.SecretFields{}, err
	}
	plaintext, err := r.envelope.Open(ctx, sealed, sealingContext(item, version))
	if err != nil {
		return domain.SecretFields{}, err
	}
	defer clear(plaintext)
	return domain.RestoreSecretFields(plaintext), nil
}

// sealingContext binds a sealed secret to its row (ADR-016 §3). KMS records it with every
// decryption, so CloudTrail shows which item of which group was opened.
func sealingContext(item *domain.Item, version int64) map[string]string {
	return map[string]string{
		"purpose": "secret_item",
		"group":   item.GroupID().String(),
		"item":    item.ID().String(),
		"version": strconv.FormatInt(version, 10),
		"kind":    item.Kind().String(),
	}
}

func scanItem(row pgx.CollectableRow) (*domain.Item, error) {
	var (
		id, group, kind, name, usage, attributes, status string
		tags                                             []string
		version                                          int64
		expiresAt, rotationFailedAt                      *time.Time
		secretSince                                      time.Time
		rotationInterval                                 *int
		created, updated                                 time.Time
		shareGroups                                      []string
		shareExpiries                                    []*time.Time
		shareCreated                                     []time.Time
	)
	if err := row.Scan(&id, &group, &kind, &name, &tags, &usage, &attributes, &status, &version,
		&expiresAt, &secretSince, &rotationInterval, &rotationFailedAt, &created, &updated, &shareGroups, &shareExpiries, &shareCreated); err != nil {
		return nil, err
	}
	shares := make([]domain.Share, len(shareGroups))
	for i, g := range shareGroups {
		shares[i] = domain.RestoreShare(domain.RestoreGroupID(g), shareExpiries[i], shareCreated[i])
	}
	itemKind, err := domain.ParseItemKind(kind)
	if err != nil {
		return nil, err
	}
	itemUsage, err := domain.ParseUsage(usage)
	if err != nil {
		return nil, err
	}
	itemStatus, err := domain.ParseStatus(status)
	if err != nil {
		return nil, err
	}
	itemTags := make([]domain.Tag, len(tags))
	for i, tag := range tags {
		itemTags[i] = domain.RestoreTag(tag)
	}
	return domain.RestoreItem(domain.ItemSnapshot{
		ID: domain.RestoreItemID(id), GroupID: domain.RestoreGroupID(group), Kind: itemKind,
		Name: domain.RestoreItemName(name), Tags: itemTags, Usage: itemUsage,
		Attributes: domain.RestoreAttributes(attributes), Status: itemStatus, Version: version,
		ExpiresAt: expiresAt, SecretSince: secretSince, RotationInterval: domain.RestoreRotationInterval(rotationInterval),
		RotationFailedAt: rotationFailedAt, CreatedAt: created, UpdatedAt: updated, Shares: shares,
	}), nil
}
