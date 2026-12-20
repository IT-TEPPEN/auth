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

// PostgresGrantRepository stores grants in grants.
type PostgresGrantRepository struct {
	db       *database.DB
	auditLog AuditLogWriter
}

var _ domain.GrantRepository = (*PostgresGrantRepository)(nil)

func NewPostgresGrantRepository(db *database.DB, auditLog AuditLogWriter) *PostgresGrantRepository {
	return &PostgresGrantRepository{db: db, auditLog: auditLog}
}

// NextID makes a random ID. A collision fails the insert (primary key).
func (r *PostgresGrantRepository) NextID(_ context.Context) (_ domain.GrantID, err error) {
	defer derrors.Wrap(&err, "client.PostgresGrantRepository.NextID")
	random, err := secret.RandomString(domain.GrantIDRandomLength)
	if err != nil {
		return domain.GrantID{}, err
	}
	return domain.NewGrantID(domain.GrantIDPrefix + random)
}

const selectGrants = `
	SELECT id, app_id, api_id, scope, mode, status, requested_by, requested_at,
	       COALESCE(decided_by, 0), COALESCE(decided_at, 'epoch'::timestamptz), decided_at IS NOT NULL,
	       COALESCE(approved_by_policy, '')
	  FROM grants`

func (r *PostgresGrantRepository) Find(ctx context.Context, id domain.GrantID) (_ *domain.Grant, err error) {
	defer derrors.Wrap(&err, "client.PostgresGrantRepository.Find")
	return firstGrant(r.query(ctx, selectGrants+` WHERE id = $1`, id.String()))
}

func (r *PostgresGrantRepository) FindFor(ctx context.Context, app domain.AppID, api domain.APIID, scope domain.ScopeName, mode domain.GrantMode) (_ *domain.Grant, err error) {
	defer derrors.Wrap(&err, "client.PostgresGrantRepository.FindFor")
	return firstGrant(r.query(ctx, selectGrants+` WHERE app_id = $1 AND api_id = $2 AND scope = $3 AND mode = $4`,
		app.String(), api.String(), scope.String(), mode.String()))
}

func (r *PostgresGrantRepository) ListByApp(ctx context.Context, app domain.AppID) (_ []*domain.Grant, err error) {
	defer derrors.Wrap(&err, "client.PostgresGrantRepository.ListByApp")
	return r.query(ctx, selectGrants+` WHERE app_id = $1 ORDER BY requested_at, id`, app.String())
}

func (r *PostgresGrantRepository) ListByAPI(ctx context.Context, api domain.APIID) (_ []*domain.Grant, err error) {
	defer derrors.Wrap(&err, "client.PostgresGrantRepository.ListByAPI")
	return r.query(ctx, selectGrants+` WHERE api_id = $1 ORDER BY requested_at, id`, api.String())
}

func (r *PostgresGrantRepository) Create(ctx context.Context, grant *domain.Grant) (err error) {
	defer derrors.Wrap(&err, "client.PostgresGrantRepository.Create")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		_, err := r.db.Q(ctx).Exec(ctx, `
			INSERT INTO grants (id, app_id, api_id, scope, mode, status, requested_by, requested_at, decided_by, decided_at, approved_by_policy)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, 0), $10, NULLIF($11, ''))`,
			grant.ID().String(), grant.App().String(), grant.API().String(), grant.Scope().String(), grant.Mode().String(),
			grant.Status().String(), grant.RequestedBy().Int64(), grant.RequestedAt(), grant.DecidedBy().Int64(), decidedAt(grant),
			grant.ApprovedBy().String())
		switch constraint, _ := database.UniqueViolation(err); constraint {
		case "grants_pkey":
			return domain.ErrDuplicateGrantID
		case "grants_app_id_api_id_scope_mode_key":
			return domain.ErrDuplicateGrant
		}
		switch constraint, _ := database.ForeignKeyViolation(err); constraint {
		case "grants_api_id_scope_fkey":
			return domain.ErrNoSuchScope
		case "grants_app_id_fkey":
			return domain.ErrAppNotFound
		}
		if err != nil {
			return err
		}
		return r.writeEvents(ctx, grant)
	})
}

func (r *PostgresGrantRepository) Update(ctx context.Context, id domain.GrantID, change func(*domain.Grant) error) (err error) {
	defer derrors.Wrap(&err, "client.PostgresGrantRepository.Update")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		grant, err := firstGrant(r.query(ctx, selectGrants+` WHERE id = $1 FOR UPDATE`, id.String()))
		if err != nil {
			return err
		}
		if grant == nil {
			return domain.ErrGrantNotFound
		}
		if err := change(grant); err != nil {
			return err
		}
		if len(grant.Events()) == 0 {
			return nil
		}
		if grant.Revoked() {
			_, err = r.db.Q(ctx).Exec(ctx, `DELETE FROM grants WHERE id = $1`, id.String())
		} else {
			_, err = r.db.Q(ctx).Exec(ctx, `
				UPDATE grants SET status = $2, requested_by = $3, requested_at = $4, decided_by = NULLIF($5, 0), decided_at = $6,
				       approved_by_policy = NULLIF($7, '')
				 WHERE id = $1`,
				id.String(), grant.Status().String(), grant.RequestedBy().Int64(), grant.RequestedAt(),
				grant.DecidedBy().Int64(), decidedAt(grant), grant.ApprovedBy().String())
		}
		if err != nil {
			return err
		}
		return r.writeEvents(ctx, grant)
	})
}

// decidedAt is NULL while the grant is requested.
func decidedAt(grant *domain.Grant) *time.Time {
	if grant.DecidedAt().IsZero() {
		return nil
	}
	at := grant.DecidedAt()
	return &at
}

func (r *PostgresGrantRepository) writeEvents(ctx context.Context, grant *domain.Grant) error {
	for _, event := range grant.Events() {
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

func (r *PostgresGrantRepository) query(ctx context.Context, sql string, args ...any) ([]*domain.Grant, error) {
	rows, err := r.db.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*domain.Grant, error) {
		var (
			id, app, api, scope, mode, status string
			approvedBy                        string
			requestedBy, decidedBy            int64
			requestedAt, decidedAt            time.Time
			decided                           bool
		)
		if err := row.Scan(&id, &app, &api, &scope, &mode, &status, &requestedBy, &requestedAt, &decidedBy, &decidedAt, &decided, &approvedBy); err != nil {
			return nil, err
		}
		s := domain.GrantSnapshot{
			ID: domain.RestoreGrantID(id), App: domain.RestoreAppID(app), API: domain.RestoreAPIID(api),
			Scope: domain.RestoreScopeName(scope), Mode: domain.RestoreGrantMode(mode), Status: domain.RestoreGrantStatus(status),
			RequestedBy: domain.RestoreAccountID(requestedBy), RequestedAt: requestedAt, ApprovedBy: domain.RestoreGrantPolicy(approvedBy),
		}
		if decided {
			s.DecidedBy, s.DecidedAt = domain.RestoreAccountID(decidedBy), decidedAt
		}
		return domain.RestoreGrant(s), nil
	})
}

func firstGrant(grants []*domain.Grant, err error) (*domain.Grant, error) {
	if err != nil || len(grants) == 0 {
		return nil, err
	}
	return grants[0], nil
}
