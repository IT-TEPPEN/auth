package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/accountstatus"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

// PostgresAppRepository stores apps in apps, their owners in app_owners, their approvals in
// app_approvals and their requests for the approval in app_approval_requests.
type PostgresAppRepository struct {
	db       *database.DB
	recorder audit.Recorder[domain.Event]
}

var _ domain.AppRepository = (*PostgresAppRepository)(nil)

func NewPostgresAppRepository(db *database.DB, auditLog audit.Log) *PostgresAppRepository {
	return &PostgresAppRepository{db: db, recorder: audit.NewRecorder(auditLog, app.AuditEventOf)}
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

// NextApprovalRequestID makes a random ID. A collision fails the insert (unique).
func (r *PostgresAppRepository) NextApprovalRequestID(_ context.Context) (_ domain.ApprovalRequestID, err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.NextApprovalRequestID")
	random, err := secret.RandomString(domain.ApprovalRequestIDRandomLength)
	if err != nil {
		return domain.ApprovalRequestID{}, err
	}
	return domain.NewApprovalRequestID(domain.ApprovalRequestIDPrefix + random)
}

const selectApps = `
	SELECT apps.id, apps.name, apps.description, apps.url, apps.version, apps.created_at, apps.updated_at,
	       COALESCE((SELECT array_agg(o.account_id) FROM app_owners o WHERE o.app_id = apps.id), '{}'),
	       a.public_key, a.key_thumbprint, a.app_url, a.repository_url, a.approved_by, a.approved_at,
	       r.id, r.public_key, r.key_thumbprint, r.app_url, r.repository_url, r.requested_by, r.requested_at, r.expires_at,
	       r.rejected_by, r.rejected_at, apps.stopped_by, apps.stopped_at
	  FROM apps LEFT JOIN app_approvals a ON a.app_id = apps.id
	       LEFT JOIN app_approval_requests r ON r.app_id = apps.id`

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
		WHERE r.id IS NOT NULL ORDER BY apps.created_at, apps.id`)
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

func (r *PostgresAppRepository) Update(ctx context.Context, id domain.AppID, change func(context.Context, *domain.App) error) (err error) {
	defer derrors.Wrap(&err, "client.PostgresAppRepository.Update")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		if err := accountstatus.Hold(ctx, r.db); err != nil {
			return err
		}
		app, err := firstApp(r.query(ctx, selectApps+` WHERE apps.id = $1 FOR UPDATE OF apps`, id.String()))
		if err != nil {
			return err
		}
		if app == nil {
			return domain.ErrAppNotFound
		}
		if err := change(ctx, app); err != nil {
			return err
		}
		var stoppedBy *int64
		var stoppedAt *time.Time
		if stop := app.Stopped(); stop != nil {
			by := stop.By.Int64()
			stoppedBy, stoppedAt = &by, &stop.At
		}
		if _, err := r.db.Q(ctx).Exec(ctx, `
			UPDATE apps SET name = $2, description = $3, url = $4, version = $5, updated_at = $6,
			                stopped_by = $7, stopped_at = $8 WHERE id = $1`,
			app.ID().String(), app.Name().String(), app.Description().String(), app.URL().String(),
			app.Version(), app.UpdatedAt(), stoppedBy, stoppedAt); err != nil {
			return err
		}
		return r.write(ctx, app)
	})
}

// write stores who owns the app, its approval, its request for it and the audit records of the events.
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
	return r.recorder.Record(ctx, app.Events()...)
}

func (r *PostgresAppRepository) writeApproval(ctx context.Context, app *domain.App) error {
	querier := r.db.Q(ctx)
	if _, err := querier.Exec(ctx, `DELETE FROM app_approvals WHERE app_id = $1`, app.ID().String()); err != nil {
		return err
	}
	if approval := app.Approval(); approval != nil {
		if _, err := querier.Exec(ctx, `
			INSERT INTO app_approvals (app_id, public_key, key_thumbprint, app_url, repository_url, approved_by, approved_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			app.ID().String(), approval.Key.JWK(), approval.Key.Thumbprint(), approval.URL.String(), approval.Repository.String(),
			approval.ApprovedBy.Int64(), approval.ApprovedAt); err != nil {
			return err
		}
	}
	if _, err := querier.Exec(ctx, `DELETE FROM app_approval_requests WHERE app_id = $1`, app.ID().String()); err != nil {
		return err
	}
	request := app.ApprovalRequest()
	if request == nil {
		return nil
	}
	_, err := querier.Exec(ctx, `
		INSERT INTO app_approval_requests (app_id, id, public_key, key_thumbprint, app_url, repository_url, requested_by,
		                                   requested_at, expires_at, rejected_by, rejected_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, 0), $11)`,
		app.ID().String(), request.ID.String(), request.Key.JWK(), request.Key.Thumbprint(), request.URL.String(),
		request.Repository.String(), request.RequestedBy.Int64(), request.RequestedAt, request.ExpiresAt,
		request.RejectedBy.Int64(), nullTime(request.RejectedAt))
	if constraint, _ := database.UniqueViolation(err); constraint == "app_approval_requests_id_key" {
		return domain.ErrDuplicateApprovalRequestID
	}
	return err
}

func nullTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// approvalRow and requestRow are of LEFT JOINs: all NULL if the app has none.
type approvalRow struct {
	key, thumbprint, url, repository *string
	approvedBy                       *int64
	approvedAt                       *time.Time
}

func (a approvalRow) approval() *domain.Approval {
	if a.key == nil {
		return nil
	}
	return &domain.Approval{
		Key: domain.RestorePublicKey(*a.key, *a.thumbprint), URL: domain.RestoreAppURL(*a.url),
		Repository: domain.RestoreRepositoryURL(*a.repository),
		ApprovedBy: domain.RestoreAccountID(*a.approvedBy), ApprovedAt: *a.approvedAt,
	}
}

type requestRow struct {
	id, key, thumbprint, url, repository *string
	requestedBy, rejectedBy              *int64
	requestedAt, expiresAt, rejectedAt   *time.Time
}

func (r requestRow) request() *domain.ApprovalRequest {
	if r.id == nil {
		return nil
	}
	request := &domain.ApprovalRequest{
		ID: domain.RestoreApprovalRequestID(*r.id), Key: domain.RestorePublicKey(*r.key, *r.thumbprint),
		URL: domain.RestoreAppURL(*r.url), Repository: domain.RestoreRepositoryURL(*r.repository),
		RequestedBy: domain.RestoreAccountID(*r.requestedBy), RequestedAt: *r.requestedAt, ExpiresAt: *r.expiresAt,
	}
	if r.rejectedBy != nil {
		request.RejectedBy, request.RejectedAt = domain.RestoreAccountID(*r.rejectedBy), *r.rejectedAt
	}
	return request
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
			a                     approvalRow
			q                     requestRow
			stoppedBy             *int64
			stoppedAt             *time.Time
		)
		if err := row.Scan(&id, &name, &description, &url, &version, &created, &updated, &ownerIDs,
			&a.key, &a.thumbprint, &a.url, &a.repository, &a.approvedBy, &a.approvedAt,
			&q.id, &q.key, &q.thumbprint, &q.url, &q.repository, &q.requestedBy, &q.requestedAt, &q.expiresAt,
			&q.rejectedBy, &q.rejectedAt, &stoppedBy, &stoppedAt); err != nil {
			return nil, err
		}
		owners := make([]domain.AccountID, len(ownerIDs))
		for i, owner := range ownerIDs {
			owners[i] = domain.RestoreAccountID(owner)
		}
		var stop *domain.AppStop
		if stoppedBy != nil {
			stop = &domain.AppStop{By: domain.RestoreAccountID(*stoppedBy), At: *stoppedAt}
		}
		return domain.RestoreApp(domain.AppSnapshot{
			ID: domain.RestoreAppID(id), Name: domain.RestoreAppName(name), Description: domain.RestoreDescription(description),
			URL: domain.RestoreAppURL(url), Owners: owners, Approval: a.approval(), ApprovalRequest: q.request(), Stop: stop, Version: version, CreatedAt: created, UpdatedAt: updated,
		}), nil
	})
}

func firstApp(apps []*domain.App, err error) (*domain.App, error) {
	if err != nil || len(apps) == 0 {
		return nil, err
	}
	return apps[0], nil
}
