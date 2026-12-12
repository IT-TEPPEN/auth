// Package postgres stores system users in system_users, their managers in system_user_managers and
// their keys in system_user_access_keys.
package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

type PostgresSystemUserRepository struct {
	db       *database.DB
	auditLog AuditLogWriter
}

type AuditLogWriter interface {
	Record(ctx context.Context, event audit.Event) error
}

var _ domain.SystemUserRepository = (*PostgresSystemUserRepository)(nil)

func NewPostgresSystemUserRepository(db *database.DB, auditLog AuditLogWriter) *PostgresSystemUserRepository {
	return &PostgresSystemUserRepository{db: db, auditLog: auditLog}
}

// NextID makes a random ID like the Python version's. A collision fails the insert (primary key).
func (r *PostgresSystemUserRepository) NextID(_ context.Context) (_ domain.ID, err error) {
	defer derrors.Wrap(&err, "systemuser.PostgresSystemUserRepository.NextID")
	random, err := secret.RandomString(domain.IDRandomLength)
	if err != nil {
		return domain.ID{}, err
	}
	return domain.NewID(domain.IDPrefix + random)
}

func (r *PostgresSystemUserRepository) NextAccessKeyID(ctx context.Context) (_ domain.AccessKeyID, err error) {
	defer derrors.Wrap(&err, "systemuser.PostgresSystemUserRepository.NextAccessKeyID")
	var id string
	if err := r.db.Q(ctx).QueryRow(ctx, "SELECT gen_random_uuid()::text").Scan(&id); err != nil {
		return domain.AccessKeyID{}, err
	}
	return domain.NewAccessKeyID(id)
}

const selectUsers = `SELECT id, name, owner_id, is_active, application_urls, created_at, updated_at, deleted_at FROM system_users`

func (r *PostgresSystemUserRepository) Find(ctx context.Context, id domain.ID) (_ *domain.SystemUser, err error) {
	defer derrors.Wrap(&err, "systemuser.PostgresSystemUserRepository.Find")
	return r.first(r.query(ctx, selectUsers+` WHERE id = $1`, id.String()))
}

func (r *PostgresSystemUserRepository) FindByAccessKey(ctx context.Context, hash domain.AccessKeyHash) (_ *domain.SystemUser, err error) {
	defer derrors.Wrap(&err, "systemuser.PostgresSystemUserRepository.FindByAccessKey")
	return r.first(r.query(ctx, selectUsers+
		` WHERE id = (SELECT system_user_id FROM system_user_access_keys WHERE key_hash = $1)`, hash.String()))
}

func (r *PostgresSystemUserRepository) List(ctx context.Context, filter domain.Filter) (_ []*domain.SystemUser, err error) {
	defer derrors.Wrap(&err, "systemuser.PostgresSystemUserRepository.List")
	// $2 and $3 are 'true', 'false' or 'all'.
	return r.query(ctx, selectUsers+`
		WHERE ($1::bigint IS NULL OR owner_id = $1)
		  AND ($2 = 'all' OR is_active = ($2 = 'true'))
		  AND ($3 = 'all' OR (deleted_at IS NOT NULL) = ($3 = 'true'))
		  AND ($4::bigint IS NULL OR id IN (SELECT system_user_id FROM system_user_managers WHERE account_id = $4))
		ORDER BY id`, accountID(filter.Owner), filter.Active.String(), filter.Deleted.String(), accountID(filter.Manager))
}

func (r *PostgresSystemUserRepository) Create(ctx context.Context, systemUser *domain.SystemUser) (err error) {
	defer derrors.Wrap(&err, "systemuser.PostgresSystemUserRepository.Create")
	return r.db.WithinTx(ctx, func(ctx context.Context) error { return r.write(ctx, systemUser) })
}

func (r *PostgresSystemUserRepository) Update(ctx context.Context, id domain.ID, change func(*domain.SystemUser) error) (err error) {
	defer derrors.Wrap(&err, "systemuser.PostgresSystemUserRepository.Update")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		systemUser, err := r.first(r.query(ctx, selectUsers+` WHERE id = $1 FOR UPDATE`, id.String()))
		if err != nil {
			return err
		}
		if systemUser == nil {
			return domain.ErrNotFound
		}
		if err := change(systemUser); err != nil {
			return err
		}
		return r.write(ctx, systemUser)
	})
}

func (r *PostgresSystemUserRepository) write(ctx context.Context, systemUser *domain.SystemUser) error {
	if err := r.writeRows(ctx, systemUser); err != nil {
		return err
	}
	for _, event := range systemUser.Events() {
		auditEvent, err := app.AuditEventOf(event)
		if err != nil {
			return err
		}
		if err := r.auditLog.Record(ctx, auditEvent); err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresSystemUserRepository) writeRows(ctx context.Context, systemUser *domain.SystemUser) error {
	urls := make([]string, 0)
	for _, url := range systemUser.ApplicationURLs() {
		urls = append(urls, url.String())
	}
	querier := r.db.Q(ctx)
	_, err := querier.Exec(ctx, `
		INSERT INTO system_users (id, name, owner_id, is_active, application_urls, created_at, updated_at, deleted_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, is_active = EXCLUDED.is_active,
			application_urls = EXCLUDED.application_urls, updated_at = EXCLUDED.updated_at, deleted_at = EXCLUDED.deleted_at`,
		systemUser.ID().String(), systemUser.Name().String(), systemUser.Owner().Int64(), systemUser.IsActive(), urls, systemUser.CreatedAt(), systemUser.UpdatedAt(), systemUser.DeletedAt())
	if constraint, ok := database.UniqueViolation(err); ok && constraint == "system_users_name_key" {
		return domain.ErrDuplicateName
	}
	if err != nil {
		return err
	}

	keys := systemUser.AllAccessKeys()
	ids := make([]string, 0, len(keys))
	for _, accessKey := range keys {
		ids = append(ids, accessKey.ID().String())
		// Only is_active can change after a key is issued.
		if _, err := querier.Exec(ctx, `
			INSERT INTO system_user_access_keys (id, system_user_id, name, description, key_hash, is_active, created_by, created_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (id) DO UPDATE SET is_active = EXCLUDED.is_active`,
			accessKey.ID().String(), systemUser.ID().String(), accessKey.Name().String(), accessKey.Description().Ptr(), accessKey.Hash().String(),
			accessKey.IsActive(), accessKey.CreatedBy().Int64(), accessKey.CreatedAt(), accessKey.ExpiresAt()); err != nil {
			return err
		}
	}
	if _, err = querier.Exec(ctx, `DELETE FROM system_user_access_keys WHERE system_user_id = $1 AND NOT (id::text = ANY($2))`,
		systemUser.ID().String(), ids); err != nil {
		return err
	}

	managers := make([]int64, 0)
	for _, manager := range systemUser.Managers() {
		managers = append(managers, manager.Int64())
	}
	if _, err := querier.Exec(ctx, `
		INSERT INTO system_user_managers (system_user_id, account_id) SELECT $1, unnest($2::bigint[])
		ON CONFLICT DO NOTHING`, systemUser.ID().String(), managers); err != nil {
		return err
	}
	_, err = querier.Exec(ctx, `DELETE FROM system_user_managers WHERE system_user_id = $1 AND NOT (account_id = ANY($2))`,
		systemUser.ID().String(), managers)
	return err
}

func (r *PostgresSystemUserRepository) first(users []*domain.SystemUser, err error) (*domain.SystemUser, error) {
	if err != nil || len(users) == 0 {
		return nil, err
	}
	return users[0], nil
}

// query reads system users and then all their keys.
func (r *PostgresSystemUserRepository) query(ctx context.Context, sql string, args ...any) ([]*domain.SystemUser, error) {
	rows, err := r.db.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	snapshots, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.SystemUserSnapshot, error) {
		var (
			id, name  string
			owner     int64
			active    bool
			urls      []string
			created   time.Time
			updated   time.Time
			deletedAt *time.Time
		)
		if err := row.Scan(&id, &name, &owner, &active, &urls, &created, &updated, &deletedAt); err != nil {
			return domain.SystemUserSnapshot{}, err
		}
		snapshot := domain.SystemUserSnapshot{
			ID: domain.RestoreID(id), Name: domain.RestoreName(name), Owner: domain.RestoreAccountID(owner),
			Active: active, CreatedAt: created, UpdatedAt: updated, DeletedAt: deletedAt,
		}
		for _, url := range urls {
			snapshot.ApplicationURLs = append(snapshot.ApplicationURLs, domain.RestoreApplicationURL(url))
		}
		return snapshot, nil
	})
	if err != nil || len(snapshots) == 0 {
		return nil, err
	}

	ids := make([]string, 0, len(snapshots))
	for _, snapshot := range snapshots {
		ids = append(ids, snapshot.ID.String())
	}
	keys, err := r.keys(ctx, ids)
	if err != nil {
		return nil, err
	}
	managers, err := r.managers(ctx, ids)
	if err != nil {
		return nil, err
	}
	users := make([]*domain.SystemUser, 0, len(snapshots))
	for _, snapshot := range snapshots {
		snapshot.AccessKeys = keys[snapshot.ID.String()]
		snapshot.Managers = managers[snapshot.ID.String()]
		users = append(users, domain.RestoreSystemUser(snapshot))
	}
	return users, nil
}

func (r *PostgresSystemUserRepository) keys(ctx context.Context, userIDs []string) (map[string][]domain.AccessKeySnapshot, error) {
	rows, err := r.db.Q(ctx).Query(ctx, `
		SELECT system_user_id, id::text, name, description, key_hash, is_active, created_by, created_at, expires_at
		  FROM system_user_access_keys WHERE system_user_id = ANY($1) ORDER BY id`, userIDs)
	if err != nil {
		return nil, err
	}
	keysByUser := map[string][]domain.AccessKeySnapshot{}
	_, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (struct{}, error) {
		var (
			userID, id, name, hash string
			description            *string
			active                 bool
			createdBy              int64
			createdAt              time.Time
			expiresAt              *time.Time
		)
		if err := row.Scan(&userID, &id, &name, &description, &hash, &active, &createdBy, &createdAt, &expiresAt); err != nil {
			return struct{}{}, err
		}
		keysByUser[userID] = append(keysByUser[userID], domain.AccessKeySnapshot{
			ID: domain.RestoreAccessKeyID(id), Name: domain.RestoreAccessKeyName(name),
			Description: domain.RestoreDescription(description), Hash: domain.RestoreAccessKeyHash(hash),
			Active: active, CreatedBy: domain.RestoreAccountID(createdBy), CreatedAt: createdAt, ExpiresAt: expiresAt,
		})
		return struct{}{}, nil
	})
	return keysByUser, err
}

func (r *PostgresSystemUserRepository) managers(ctx context.Context, userIDs []string) (map[string][]domain.AccountID, error) {
	rows, err := r.db.Q(ctx).Query(ctx, `
		SELECT system_user_id, account_id FROM system_user_managers WHERE system_user_id = ANY($1) ORDER BY account_id`, userIDs)
	if err != nil {
		return nil, err
	}
	managersByUser := map[string][]domain.AccountID{}
	_, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (struct{}, error) {
		var (
			userID  string
			account int64
		)
		if err := row.Scan(&userID, &account); err != nil {
			return struct{}{}, err
		}
		managersByUser[userID] = append(managersByUser[userID], domain.RestoreAccountID(account))
		return struct{}{}, nil
	})
	return managersByUser, err
}

func accountID(account *domain.AccountID) *int64 {
	if account == nil {
		return nil
	}
	value := account.Int64()
	return &value
}
