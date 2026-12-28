// Package postgres stores system users in app_system_users, their managers in
// app_system_user_managers and their scopes in app_system_user_scopes.
package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/accountstatus"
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

// NextID makes a random ID. A collision fails the insert (primary key).
func (r *PostgresSystemUserRepository) NextID(_ context.Context) (_ domain.ID, err error) {
	defer derrors.Wrap(&err, "systemuser.PostgresSystemUserRepository.NextID")
	random, err := secret.RandomString(domain.IDRandomLength)
	if err != nil {
		return domain.ID{}, err
	}
	return domain.NewID(domain.IDPrefix + random)
}

const selectUsers = `SELECT id, app_id, name, owner_id, is_active, version, created_at, updated_at, deleted_at FROM app_system_users`

func (r *PostgresSystemUserRepository) Find(ctx context.Context, id domain.ID) (_ *domain.SystemUser, err error) {
	defer derrors.Wrap(&err, "systemuser.PostgresSystemUserRepository.Find")
	return r.first(r.query(ctx, selectUsers+` WHERE id = $1`, id.String()))
}

func (r *PostgresSystemUserRepository) List(ctx context.Context, filter domain.Filter) (_ []*domain.SystemUser, err error) {
	defer derrors.Wrap(&err, "systemuser.PostgresSystemUserRepository.List")
	var app *string
	if filter.App != nil {
		v := filter.App.String()
		app = &v
	}
	// $2 and $3 are 'true', 'false' or 'all'.
	return r.query(ctx, selectUsers+`
		WHERE ($1::text IS NULL OR app_id = $1)
		  AND ($2 = 'all' OR is_active = ($2 = 'true'))
		  AND ($3 = 'all' OR (deleted_at IS NOT NULL) = ($3 = 'true'))
		  AND ($4::bigint IS NULL OR id IN (SELECT system_user_id FROM app_system_user_managers WHERE account_id = $4))
		ORDER BY created_at, id`, app, filter.Active.String(), filter.Deleted.String(), accountID(filter.Manager))
}

func (r *PostgresSystemUserRepository) Create(ctx context.Context, systemUser *domain.SystemUser) (err error) {
	defer derrors.Wrap(&err, "systemuser.PostgresSystemUserRepository.Create")
	return r.db.WithinTx(ctx, func(ctx context.Context) error { return r.write(ctx, systemUser) })
}

func (r *PostgresSystemUserRepository) Update(ctx context.Context, id domain.ID, change func(context.Context, *domain.SystemUser) error) (err error) {
	defer derrors.Wrap(&err, "systemuser.PostgresSystemUserRepository.Update")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		if err := accountstatus.Hold(ctx, r.db); err != nil {
			return err
		}
		systemUser, err := r.first(r.query(ctx, selectUsers+` WHERE id = $1 FOR UPDATE`, id.String()))
		if err != nil {
			return err
		}
		if systemUser == nil {
			return domain.ErrNotFound
		}
		if err := change(ctx, systemUser); err != nil {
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
	querier := r.db.Q(ctx)
	_, err := querier.Exec(ctx, `
		INSERT INTO app_system_users (id, app_id, name, owner_id, is_active, version, created_at, updated_at, deleted_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, is_active = EXCLUDED.is_active,
			version = EXCLUDED.version, updated_at = EXCLUDED.updated_at, deleted_at = EXCLUDED.deleted_at`,
		systemUser.ID().String(), systemUser.App().String(), systemUser.Name().String(), systemUser.Owner().Int64(),
		systemUser.IsActive(), systemUser.Version(), systemUser.CreatedAt(), systemUser.UpdatedAt(), systemUser.DeletedAt())
	if constraint, ok := database.UniqueViolation(err); ok && constraint == "app_system_users_name" {
		return domain.ErrDuplicateName
	}
	if err != nil {
		return err
	}

	managers := make([]int64, 0)
	for _, manager := range systemUser.Managers() {
		managers = append(managers, manager.Int64())
	}
	if _, err := querier.Exec(ctx, `
		INSERT INTO app_system_user_managers (system_user_id, account_id) SELECT $1, unnest($2::bigint[])
		ON CONFLICT DO NOTHING`, systemUser.ID().String(), managers); err != nil {
		return err
	}
	if _, err := querier.Exec(ctx, `DELETE FROM app_system_user_managers WHERE system_user_id = $1 AND NOT (account_id = ANY($2))`,
		systemUser.ID().String(), managers); err != nil {
		return err
	}

	apis, names := make([]string, 0), make([]string, 0)
	for _, scope := range systemUser.Scopes() {
		apis, names = append(apis, scope.API()), append(names, scope.Name())
	}
	if _, err := querier.Exec(ctx, `DELETE FROM app_system_user_scopes WHERE system_user_id = $1`, systemUser.ID().String()); err != nil {
		return err
	}
	_, err = querier.Exec(ctx, `
		INSERT INTO app_system_user_scopes (system_user_id, api_id, scope) SELECT $1, unnest($2::text[]), unnest($3::text[])`,
		systemUser.ID().String(), apis, names)
	return err
}

func (r *PostgresSystemUserRepository) first(users []*domain.SystemUser, err error) (*domain.SystemUser, error) {
	if err != nil || len(users) == 0 {
		return nil, err
	}
	return users[0], nil
}

// query reads system users and then all their managers and scopes.
func (r *PostgresSystemUserRepository) query(ctx context.Context, sql string, args ...any) ([]*domain.SystemUser, error) {
	rows, err := r.db.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	snapshots, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.SystemUserSnapshot, error) {
		var (
			id, appID, name string
			owner, version  int64
			active          bool
			created         time.Time
			updated         time.Time
			deletedAt       *time.Time
		)
		if err := row.Scan(&id, &appID, &name, &owner, &active, &version, &created, &updated, &deletedAt); err != nil {
			return domain.SystemUserSnapshot{}, err
		}
		return domain.SystemUserSnapshot{
			ID: domain.RestoreID(id), App: domain.RestoreAppID(appID), Name: domain.RestoreName(name),
			Owner: domain.RestoreAccountID(owner), Active: active, Version: version,
			CreatedAt: created, UpdatedAt: updated, DeletedAt: deletedAt,
		}, nil
	})
	if err != nil || len(snapshots) == 0 {
		return nil, err
	}

	ids := make([]string, 0, len(snapshots))
	for _, snapshot := range snapshots {
		ids = append(ids, snapshot.ID.String())
	}
	managers, err := r.managers(ctx, ids)
	if err != nil {
		return nil, err
	}
	scopes, err := r.scopes(ctx, ids)
	if err != nil {
		return nil, err
	}
	users := make([]*domain.SystemUser, 0, len(snapshots))
	for _, snapshot := range snapshots {
		snapshot.Managers = managers[snapshot.ID.String()]
		snapshot.Scopes = scopes[snapshot.ID.String()]
		users = append(users, domain.RestoreSystemUser(snapshot))
	}
	return users, nil
}

func (r *PostgresSystemUserRepository) managers(ctx context.Context, userIDs []string) (map[string][]domain.AccountID, error) {
	rows, err := r.db.Q(ctx).Query(ctx, `
		SELECT system_user_id, account_id FROM app_system_user_managers WHERE system_user_id = ANY($1) ORDER BY account_id`, userIDs)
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

func (r *PostgresSystemUserRepository) scopes(ctx context.Context, userIDs []string) (map[string][]domain.Scope, error) {
	rows, err := r.db.Q(ctx).Query(ctx, `
		SELECT system_user_id, api_id, scope FROM app_system_user_scopes WHERE system_user_id = ANY($1)`, userIDs)
	if err != nil {
		return nil, err
	}
	scopesByUser := map[string][]domain.Scope{}
	_, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (struct{}, error) {
		var userID, api, scope string
		if err := row.Scan(&userID, &api, &scope); err != nil {
			return struct{}{}, err
		}
		scopesByUser[userID] = append(scopesByUser[userID], domain.RestoreScope(api, scope))
		return struct{}{}, nil
	})
	return scopesByUser, err
}

func accountID(account *domain.AccountID) *int64 {
	if account == nil {
		return nil
	}
	value := account.Int64()
	return &value
}
