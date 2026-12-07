// Package postgres stores system users in system_users, their managers in system_user_managers and
// their keys in system_user_access_keys.
package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

type SystemUsers struct{ db *database.DB }

var _ domain.Repository = (*SystemUsers)(nil)

func NewSystemUsers(db *database.DB) *SystemUsers { return &SystemUsers{db: db} }

// NextID makes a random ID like the Python version's. A collision fails the insert (primary key).
func (r *SystemUsers) NextID(_ context.Context) (_ domain.ID, err error) {
	defer derrors.Wrap(&err, "systemuser.SystemUsers.NextID")
	random, err := secret.RandomString(domain.IDRandomLength)
	if err != nil {
		return domain.ID{}, err
	}
	return domain.NewID(domain.IDPrefix + random)
}

func (r *SystemUsers) NextAccessKeyID(ctx context.Context) (_ domain.AccessKeyID, err error) {
	defer derrors.Wrap(&err, "systemuser.SystemUsers.NextAccessKeyID")
	var id string
	if err := r.db.Q(ctx).QueryRow(ctx, "SELECT gen_random_uuid()::text").Scan(&id); err != nil {
		return domain.AccessKeyID{}, err
	}
	return domain.NewAccessKeyID(id)
}

const selectUsers = `SELECT id, name, owner_id, is_active, application_urls, created_at, updated_at, deleted_at FROM system_users`

// Find locks the row (FOR UPDATE) so that changes inside a transaction run one after another.
func (r *SystemUsers) Find(ctx context.Context, id domain.ID) (_ *domain.SystemUser, err error) {
	defer derrors.Wrap(&err, "systemuser.SystemUsers.Find")
	return r.first(r.query(ctx, selectUsers+` WHERE id = $1 FOR UPDATE`, id.String()))
}

func (r *SystemUsers) FindByAccessKey(ctx context.Context, hash domain.AccessKeyHash) (_ *domain.SystemUser, err error) {
	defer derrors.Wrap(&err, "systemuser.SystemUsers.FindByAccessKey")
	return r.first(r.query(ctx, selectUsers+
		` WHERE id = (SELECT system_user_id FROM system_user_access_keys WHERE key_hash = $1)`, hash.String()))
}

func (r *SystemUsers) List(ctx context.Context, f domain.Filter) (_ []*domain.SystemUser, err error) {
	defer derrors.Wrap(&err, "systemuser.SystemUsers.List")
	// $2 and $3 are 'true', 'false' or 'all'.
	return r.query(ctx, selectUsers+`
		WHERE ($1::bigint IS NULL OR owner_id = $1)
		  AND ($2 = 'all' OR is_active = ($2 = 'true'))
		  AND ($3 = 'all' OR (deleted_at IS NOT NULL) = ($3 = 'true'))
		  AND ($4::bigint IS NULL OR id IN (SELECT system_user_id FROM system_user_managers WHERE account_id = $4))
		ORDER BY id`, accountID(f.Owner), f.Active.String(), f.Deleted.String(), accountID(f.Manager))
}

func (r *SystemUsers) NameTaken(ctx context.Context, name domain.Name, except domain.ID) (_ bool, err error) {
	defer derrors.Wrap(&err, "systemuser.SystemUsers.NameTaken")
	var taken bool
	err = r.db.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM system_users WHERE name = $1 AND id <> $2)`,
		name.String(), except.String()).Scan(&taken)
	return taken, err
}

func (r *SystemUsers) Save(ctx context.Context, u *domain.SystemUser) (err error) {
	defer derrors.Wrap(&err, "systemuser.SystemUsers.Save")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		urls := make([]string, 0)
		for _, url := range u.ApplicationURLs() {
			urls = append(urls, url.String())
		}
		q := r.db.Q(ctx)
		_, err := q.Exec(ctx, `
			INSERT INTO system_users (id, name, owner_id, is_active, application_urls, created_at, updated_at, deleted_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, is_active = EXCLUDED.is_active,
				application_urls = EXCLUDED.application_urls, updated_at = EXCLUDED.updated_at, deleted_at = EXCLUDED.deleted_at`,
			u.ID().String(), u.Name().String(), u.Owner().Int64(), u.IsActive(), urls, u.CreatedAt(), u.UpdatedAt(), u.DeletedAt())
		if constraint, ok := database.UniqueViolation(err); ok && constraint == "system_users_name_key" {
			return domain.ErrDuplicateName
		}
		if err != nil {
			return err
		}

		keys := u.AllAccessKeys()
		ids := make([]string, 0, len(keys))
		for _, k := range keys {
			ids = append(ids, k.ID().String())
			// Only is_active can change after a key is issued.
			if _, err := q.Exec(ctx, `
				INSERT INTO system_user_access_keys (id, system_user_id, name, description, key_hash, is_active, created_by, created_at, expires_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
				ON CONFLICT (id) DO UPDATE SET is_active = EXCLUDED.is_active`,
				k.ID().String(), u.ID().String(), k.Name().String(), k.Description().Ptr(), k.Hash().String(),
				k.IsActive(), k.CreatedBy().Int64(), k.CreatedAt(), k.ExpiresAt()); err != nil {
				return err
			}
		}
		if _, err = q.Exec(ctx, `DELETE FROM system_user_access_keys WHERE system_user_id = $1 AND NOT (id::text = ANY($2))`,
			u.ID().String(), ids); err != nil {
			return err
		}

		managers := make([]int64, 0)
		for _, m := range u.Managers() {
			managers = append(managers, m.Int64())
		}
		if _, err := q.Exec(ctx, `
			INSERT INTO system_user_managers (system_user_id, account_id) SELECT $1, unnest($2::bigint[])
			ON CONFLICT DO NOTHING`, u.ID().String(), managers); err != nil {
			return err
		}
		_, err = q.Exec(ctx, `DELETE FROM system_user_managers WHERE system_user_id = $1 AND NOT (account_id = ANY($2))`,
			u.ID().String(), managers)
		return err
	})
}

func (r *SystemUsers) first(users []*domain.SystemUser, err error) (*domain.SystemUser, error) {
	if err != nil || len(users) == 0 {
		return nil, err
	}
	return users[0], nil
}

// query reads system users and then all their keys.
func (r *SystemUsers) query(ctx context.Context, sql string, args ...any) ([]*domain.SystemUser, error) {
	rows, err := r.db.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	snaps, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.SystemUserSnapshot, error) {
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
		s := domain.SystemUserSnapshot{
			ID: domain.RestoreID(id), Name: domain.RestoreName(name), Owner: domain.RestoreAccountID(owner),
			Active: active, CreatedAt: created, UpdatedAt: updated, DeletedAt: deletedAt,
		}
		for _, url := range urls {
			s.ApplicationURLs = append(s.ApplicationURLs, domain.RestoreApplicationURL(url))
		}
		return s, nil
	})
	if err != nil || len(snaps) == 0 {
		return nil, err
	}

	ids := make([]string, 0, len(snaps))
	for _, s := range snaps {
		ids = append(ids, s.ID.String())
	}
	keys, err := r.keys(ctx, ids)
	if err != nil {
		return nil, err
	}
	managers, err := r.managers(ctx, ids)
	if err != nil {
		return nil, err
	}
	users := make([]*domain.SystemUser, 0, len(snaps))
	for _, s := range snaps {
		s.AccessKeys = keys[s.ID.String()]
		s.Managers = managers[s.ID.String()]
		users = append(users, domain.RestoreSystemUser(s))
	}
	return users, nil
}

func (r *SystemUsers) keys(ctx context.Context, userIDs []string) (map[string][]domain.AccessKeySnapshot, error) {
	rows, err := r.db.Q(ctx).Query(ctx, `
		SELECT system_user_id, id::text, name, description, key_hash, is_active, created_by, created_at, expires_at
		  FROM system_user_access_keys WHERE system_user_id = ANY($1) ORDER BY id`, userIDs)
	if err != nil {
		return nil, err
	}
	out := map[string][]domain.AccessKeySnapshot{}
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
		out[userID] = append(out[userID], domain.AccessKeySnapshot{
			ID: domain.RestoreAccessKeyID(id), Name: domain.RestoreAccessKeyName(name),
			Description: domain.RestoreDescription(description), Hash: domain.RestoreAccessKeyHash(hash),
			Active: active, CreatedBy: domain.RestoreAccountID(createdBy), CreatedAt: createdAt, ExpiresAt: expiresAt,
		})
		return struct{}{}, nil
	})
	return out, err
}

func (r *SystemUsers) managers(ctx context.Context, userIDs []string) (map[string][]domain.AccountID, error) {
	rows, err := r.db.Q(ctx).Query(ctx, `
		SELECT system_user_id, account_id FROM system_user_managers WHERE system_user_id = ANY($1) ORDER BY account_id`, userIDs)
	if err != nil {
		return nil, err
	}
	out := map[string][]domain.AccountID{}
	_, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (struct{}, error) {
		var (
			userID  string
			account int64
		)
		if err := row.Scan(&userID, &account); err != nil {
			return struct{}{}, err
		}
		out[userID] = append(out[userID], domain.RestoreAccountID(account))
		return struct{}{}, nil
	})
	return out, err
}

func accountID(a *domain.AccountID) *int64 {
	if a == nil {
		return nil
	}
	v := a.Int64()
	return &v
}
