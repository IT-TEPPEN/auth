package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

// PostgresAppRepository stores apps in apps, their owners in app_owners, their approvals in
// app_approvals and their registrations in app_registrations.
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
	SELECT apps.id, apps.name, apps.description, apps.url, apps.version, apps.created_at, apps.updated_at,
	       COALESCE((SELECT array_agg(o.account_id) FROM app_owners o WHERE o.app_id = apps.id), '{}'),
	       a.public_key, a.key_thumbprint, a.repository_url, a.approved_by, a.approved_at,
	       COALESCE((SELECT json_agg(json_build_object(
	           'user_code', g.user_code, 'device_code_hash', g.device_code_hash, 'public_key', g.public_key,
	           'key_thumbprint', g.key_thumbprint, 'from_ip', g.from_ip, 'status', g.status,
	           'started_at', g.started_at, 'expires_at', g.expires_at, 'polled_at', g.polled_at,
	           'repository_url', g.repository_url, 'requested_by', g.requested_by, 'requested_at', g.requested_at,
	           'decided_by', g.decided_by, 'decided_at', g.decided_at) ORDER BY g.started_at, g.user_code)
	           FROM app_registrations g WHERE g.app_id = apps.id), '[]')
	  FROM apps LEFT JOIN app_approvals a ON a.app_id = apps.id`

func (r *PostgresAppRepository) List(ctx context.Context) (_ []*domain.App, err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.List")
	return r.query(ctx, selectApps+` ORDER BY apps.created_at, apps.id`)
}

func (r *PostgresAppRepository) ListOwnedBy(ctx context.Context, account domain.AccountID) (_ []*domain.App, err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.ListOwnedBy")
	return r.query(ctx, selectApps+`
		WHERE EXISTS (SELECT 1 FROM app_owners o WHERE o.app_id = apps.id AND o.account_id = $1)
		ORDER BY apps.created_at, apps.id`, account.Int64())
}

func (r *PostgresAppRepository) Find(ctx context.Context, id domain.AppID) (_ *domain.App, err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.Find")
	return firstApp(r.query(ctx, selectApps+` WHERE apps.id = $1`, id.String()))
}

func (r *PostgresAppRepository) ListRequestingApproval(ctx context.Context) (_ []*domain.App, err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.ListRequestingApproval")
	return r.query(ctx, selectApps+`
		WHERE EXISTS (SELECT 1 FROM app_registrations q WHERE q.app_id = apps.id AND q.status = $1)
		ORDER BY apps.created_at, apps.id`, domain.RegistrationRequested.String())
}

func (r *PostgresAppRepository) FindByUserCode(ctx context.Context, code domain.UserCode) (_ *domain.App, err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.FindByUserCode")
	return firstApp(r.query(ctx, selectApps+`
		WHERE apps.id = (SELECT app_id FROM app_registrations WHERE user_code = $1)`, code.String()))
}

func (r *PostgresAppRepository) FindByDeviceCode(ctx context.Context, deviceCode domain.DeviceCodeHash) (_ *domain.App, err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.FindByDeviceCode")
	return firstApp(r.query(ctx, selectApps+`
		WHERE apps.id = (SELECT app_id FROM app_registrations WHERE device_code_hash = $1)`, deviceCode.String()))
}

func (r *PostgresAppRepository) Create(ctx context.Context, app *domain.App) (err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.Create")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		_, err := r.db.Q(ctx).Exec(ctx, `
			INSERT INTO apps (id, name, description, url, version, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			app.ID().String(), app.Name().String(), app.Description().String(), app.URL().String(),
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
		app, err := firstApp(r.query(ctx, selectApps+` WHERE apps.id = $1 FOR UPDATE OF apps`, id.String()))
		if err != nil {
			return err
		}
		if app == nil {
			return domain.ErrAppNotFound
		}
		if err := change(app); err != nil {
			return err
		}
		if _, err := r.db.Q(ctx).Exec(ctx, `
			UPDATE apps SET name = $2, description = $3, url = $4, version = $5, updated_at = $6 WHERE id = $1`,
			app.ID().String(), app.Name().String(), app.Description().String(), app.URL().String(),
			app.Version(), app.UpdatedAt()); err != nil {
			return err
		}
		return r.write(ctx, app)
	})
}

// write stores who owns the app, its approval, its registrations and the audit records of the events.
func (r *PostgresAppRepository) write(ctx context.Context, app *domain.App) error {
	querier := r.db.Q(ctx)
	if err := r.writeApproval(ctx, app); err != nil {
		return err
	}
	if _, err := querier.Exec(ctx, `DELETE FROM app_owners WHERE app_id = $1`, app.ID().String()); err != nil {
		return err
	}
	for _, owner := range app.Owners() {
		if _, err := querier.Exec(ctx, `INSERT INTO app_owners (app_id, account_id) VALUES ($1, $2)`,
			app.ID().String(), owner.Int64()); err != nil {
			return err
		}
	}
	return record(ctx, r.auditLog, app.Events())
}

func (r *PostgresAppRepository) writeApproval(ctx context.Context, app *domain.App) error {
	querier := r.db.Q(ctx)
	if _, err := querier.Exec(ctx, `DELETE FROM app_approvals WHERE app_id = $1`, app.ID().String()); err != nil {
		return err
	}
	if approval := app.Approval(); approval != nil {
		if _, err := querier.Exec(ctx, `
			INSERT INTO app_approvals (app_id, public_key, key_thumbprint, repository_url, approved_by, approved_at)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			app.ID().String(), approval.Key.JWK(), approval.Key.Thumbprint(), approval.Repository.String(),
			approval.ApprovedBy.Int64(), approval.ApprovedAt); err != nil {
			return err
		}
	}
	if _, err := querier.Exec(ctx, `DELETE FROM app_registrations WHERE app_id = $1`, app.ID().String()); err != nil {
		return err
	}
	for _, g := range app.Registrations() {
		_, err := querier.Exec(ctx, `
			INSERT INTO app_registrations (user_code, device_code_hash, app_id, public_key, key_thumbprint, from_ip, status,
			                               started_at, expires_at, polled_at, repository_url, requested_by, requested_at,
			                               decided_by, decided_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NULLIF($11, ''), NULLIF($12, 0), $13, NULLIF($14, 0), $15)`,
			g.UserCode.String(), g.DeviceCode.String(), app.ID().String(), g.Key.JWK(), g.Key.Thumbprint(), g.From, g.Status.String(),
			g.StartedAt, g.ExpiresAt, nullTime(g.PolledAt), g.Repository.String(), g.RequestedBy.Int64(), nullTime(g.RequestedAt),
			g.DecidedBy.Int64(), nullTime(g.DecidedAt))
		if constraint, _ := database.UniqueViolation(err); constraint == "app_registrations_pkey" {
			return domain.ErrDuplicateUserCode
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func nullTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

type registrationRow struct {
	UserCode       string     `json:"user_code"`
	DeviceCodeHash string     `json:"device_code_hash"`
	PublicKey      string     `json:"public_key"`
	KeyThumbprint  string     `json:"key_thumbprint"`
	FromIP         string     `json:"from_ip"`
	Status         string     `json:"status"`
	StartedAt      time.Time  `json:"started_at"`
	ExpiresAt      time.Time  `json:"expires_at"`
	PolledAt       *time.Time `json:"polled_at"`
	RepositoryURL  *string    `json:"repository_url"`
	RequestedBy    *int64     `json:"requested_by"`
	RequestedAt    *time.Time `json:"requested_at"`
	DecidedBy      *int64     `json:"decided_by"`
	DecidedAt      *time.Time `json:"decided_at"`
}

func (g registrationRow) registration() domain.Registration {
	r := domain.Registration{
		UserCode: domain.RestoreUserCode(g.UserCode), DeviceCode: domain.RestoreDeviceCodeHash(g.DeviceCodeHash),
		Key: domain.RestorePublicKey(g.PublicKey, g.KeyThumbprint), From: g.FromIP, Status: domain.RestoreRegistrationStatus(g.Status),
		StartedAt: g.StartedAt, ExpiresAt: g.ExpiresAt,
	}
	if g.PolledAt != nil {
		r.PolledAt = *g.PolledAt
	}
	if g.RepositoryURL != nil {
		r.Repository = domain.RestoreRepositoryURL(*g.RepositoryURL)
	}
	if g.RequestedBy != nil {
		r.RequestedBy = domain.RestoreAccountID(*g.RequestedBy)
	}
	if g.RequestedAt != nil {
		r.RequestedAt = *g.RequestedAt
	}
	if g.DecidedBy != nil {
		r.DecidedBy = domain.RestoreAccountID(*g.DecidedBy)
	}
	if g.DecidedAt != nil {
		r.DecidedAt = *g.DecidedAt
	}
	return r
}

func (r *PostgresAppRepository) query(ctx context.Context, sql string, args ...any) ([]*domain.App, error) {
	rows, err := r.db.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*domain.App, error) {
		var (
			id, name, description string
			url                   string
			version               int64
			created, updated      time.Time
			ownerIDs              []int64
			key, thumbprint, repo *string
			approvedBy            *int64
			approvedAt            *time.Time
			registrationsJSON     []byte
		)
		if err := row.Scan(&id, &name, &description, &url, &version, &created, &updated, &ownerIDs,
			&key, &thumbprint, &repo, &approvedBy, &approvedAt, &registrationsJSON); err != nil {
			return nil, err
		}
		var approval *domain.Approval
		if key != nil {
			approval = &domain.Approval{
				Key: domain.RestorePublicKey(*key, *thumbprint), Repository: domain.RestoreRepositoryURL(*repo),
				ApprovedBy: domain.RestoreAccountID(*approvedBy), ApprovedAt: *approvedAt,
			}
		}
		var rows []registrationRow
		if err := json.Unmarshal(registrationsJSON, &rows); err != nil {
			return nil, err
		}
		registrations := make([]domain.Registration, len(rows))
		for i, g := range rows {
			registrations[i] = g.registration()
		}
		owners := make([]domain.AccountID, len(ownerIDs))
		for i, owner := range ownerIDs {
			owners[i] = domain.RestoreAccountID(owner)
		}
		return domain.RestoreApp(domain.AppSnapshot{
			ID: domain.RestoreAppID(id), Name: domain.RestoreAppName(name), Description: domain.RestoreDescription(description),
			URL: domain.RestoreAppURL(url), Owners: owners, Approval: approval, Registrations: registrations, Version: version, CreatedAt: created, UpdatedAt: updated,
		}), nil
	})
}

func firstApp(apps []*domain.App, err error) (*domain.App, error) {
	if err != nil || len(apps) == 0 {
		return nil, err
	}
	return apps[0], nil
}
