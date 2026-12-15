package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

// PostgresAppRepository stores apps in apps and their owners in app_owners.
type PostgresAppRepository struct {
	db       *database.DB
	auditLog AuditLogWriter
}

var _ domain.AppRepository = (*PostgresAppRepository)(nil)

func NewPostgresAppRepository(db *database.DB, auditLog AuditLogWriter) *PostgresAppRepository {
	return &PostgresAppRepository{db: db, auditLog: auditLog}
}

// NextID makes a random ID. A collision fails the insert (primary key).
func (r *PostgresAppRepository) NextID(_ context.Context) (_ domain.AppID, err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.NextID")
	random, err := secret.RandomString(domain.AppIDRandomLength)
	if err != nil {
		return domain.AppID{}, err
	}
	return domain.NewAppID(domain.AppIDPrefix + random)
}

const selectApps = `
	SELECT id, name, description, version, created_at, updated_at,
	       COALESCE((SELECT array_agg(o.account_id) FROM app_owners o WHERE o.app_id = apps.id), '{}')
	  FROM apps`

func (r *PostgresAppRepository) List(ctx context.Context) (_ []*domain.App, err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.List")
	return r.query(ctx, selectApps+` ORDER BY created_at, id`)
}

func (r *PostgresAppRepository) ListOwnedBy(ctx context.Context, account domain.AccountID) (_ []*domain.App, err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.ListOwnedBy")
	return r.query(ctx, selectApps+`
		WHERE EXISTS (SELECT 1 FROM app_owners o WHERE o.app_id = apps.id AND o.account_id = $1)
		ORDER BY created_at, id`, account.Int64())
}

func (r *PostgresAppRepository) Find(ctx context.Context, id domain.AppID) (_ *domain.App, err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.Find")
	return firstApp(r.query(ctx, selectApps+` WHERE id = $1`, id.String()))
}

func (r *PostgresAppRepository) Create(ctx context.Context, app *domain.App) (err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.Create")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		_, err := r.db.Q(ctx).Exec(ctx, `
			INSERT INTO apps (id, name, description, version, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			app.ID().String(), app.Name().String(), app.Description().String(),
			app.Version(), app.CreatedAt(), app.UpdatedAt())
		if constraint, _ := database.UniqueViolation(err); constraint == "apps_pkey" {
			return domain.ErrDuplicateAppID
		}
		if err != nil {
			return err
		}
		return r.write(ctx, app)
	})
}

func (r *PostgresAppRepository) Update(ctx context.Context, id domain.AppID, change func(*domain.App) error) (err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.Update")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		app, err := firstApp(r.query(ctx, selectApps+` WHERE id = $1 FOR UPDATE`, id.String()))
		if err != nil {
			return err
		}
		if app == nil {
			return domain.ErrAppNotFound
		}
		if err := change(app); err != nil {
			return err
		}
		if len(app.Events()) == 0 {
			return nil
		}
		if _, err := r.db.Q(ctx).Exec(ctx, `
			UPDATE apps SET name = $2, description = $3, version = $4, updated_at = $5 WHERE id = $1`,
			app.ID().String(), app.Name().String(), app.Description().String(), app.Version(), app.UpdatedAt()); err != nil {
			return err
		}
		return r.write(ctx, app)
	})
}

// write stores who owns the app and the audit records of the events.
func (r *PostgresAppRepository) write(ctx context.Context, app *domain.App) error {
	querier := r.db.Q(ctx)
	if _, err := querier.Exec(ctx, `DELETE FROM app_owners WHERE app_id = $1`, app.ID().String()); err != nil {
		return err
	}
	for _, owner := range app.Owners() {
		if _, err := querier.Exec(ctx, `INSERT INTO app_owners (app_id, account_id) VALUES ($1, $2)`,
			app.ID().String(), owner.Int64()); err != nil {
			return err
		}
	}
	for _, event := range app.Events() {
		auditEvent, err := clientapp.AuditEventOf(event)
		if err != nil {
			return err
		}
		if err := r.auditLog.Record(ctx, auditEvent); err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresAppRepository) query(ctx context.Context, sql string, args ...any) ([]*domain.App, error) {
	rows, err := r.db.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*domain.App, error) {
		var (
			id, name, description string
			version               int64
			created, updated      time.Time
			ownerIDs              []int64
		)
		if err := row.Scan(&id, &name, &description, &version, &created, &updated, &ownerIDs); err != nil {
			return nil, err
		}
		owners := make([]domain.AccountID, len(ownerIDs))
		for i, owner := range ownerIDs {
			owners[i] = domain.RestoreAccountID(owner)
		}
		return domain.RestoreApp(domain.AppSnapshot{
			ID: domain.RestoreAppID(id), Name: domain.RestoreAppName(name), Description: domain.RestoreDescription(description),
			Owners: owners, Version: version, CreatedAt: created, UpdatedAt: updated,
		}), nil
	})
}

func firstApp(apps []*domain.App, err error) (*domain.App, error) {
	if err != nil || len(apps) == 0 {
		return nil, err
	}
	return apps[0], nil
}
