// Package postgres stores the client context: APIs (apis, api_scopes), apps (apps, app_owners),
// grants (grants) and SSO settings (app_sso_settings).
package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

type PostgresAPIRepository struct {
	db       *database.DB
	recorder audit.Recorder[domain.Event]
}

var _ domain.APIRepository = (*PostgresAPIRepository)(nil)

func NewPostgresAPIRepository(db *database.DB, auditLog audit.Log) *PostgresAPIRepository {
	return &PostgresAPIRepository{db: db, recorder: audit.NewRecorder(auditLog, app.AuditEventOf)}
}

// NextID makes a random ID. A collision fails the insert (primary key).
func (r *PostgresAPIRepository) NextID(_ context.Context) (_ domain.APIID, err error) {
	defer derrors.Wrap(&err, "client.PostgresAPIRepository.NextID")
	random, err := secret.RandomString(domain.APIIDRandomLength)
	if err != nil {
		return domain.APIID{}, err
	}
	return domain.NewAPIID(domain.APIIDPrefix + random)
}

const selectAPIs = `
	SELECT id, COALESCE(app_id, ''), name, description, version, created_at, updated_at,
	       token_grant_types, token_grant_approved_by, token_grant_approved_at,
	       COALESCE((SELECT json_agg(json_build_object('name', s.name, 'description', s.description, 'grant_policy', s.grant_policy) ORDER BY s.position)
	                   FROM api_scopes s WHERE s.api_id = apis.id), '[]')
	  FROM apis`

func (r *PostgresAPIRepository) List(ctx context.Context) (_ []*domain.API, err error) {
	defer derrors.Wrap(&err, "client.PostgresAPIRepository.List")
	return r.query(ctx, selectAPIs+` ORDER BY created_at, id`)
}

func (r *PostgresAPIRepository) Find(ctx context.Context, id domain.APIID) (_ *domain.API, err error) {
	defer derrors.Wrap(&err, "client.PostgresAPIRepository.Find")
	return first(r.query(ctx, selectAPIs+` WHERE id = $1`, id.String()))
}

func (r *PostgresAPIRepository) FindByApp(ctx context.Context, app domain.AppID) (_ *domain.API, err error) {
	defer derrors.Wrap(&err, "client.PostgresAPIRepository.FindByApp")
	return first(r.query(ctx, selectAPIs+` WHERE app_id = $1`, app.String()))
}

func (r *PostgresAPIRepository) Create(ctx context.Context, api *domain.API) (err error) {
	defer derrors.Wrap(&err, "client.PostgresAPIRepository.Create")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		_, err := r.db.Q(ctx).Exec(ctx, `
			INSERT INTO apis (id, app_id, name, description, version, created_at, updated_at)
			VALUES ($1, NULLIF($2, ''), $3, $4, $5, $6, $7)`,
			api.ID().String(), api.App().String(), api.Name().String(), api.Description().String(),
			api.Version(), api.CreatedAt(), api.UpdatedAt())
		if err := duplicate(err); err != nil {
			return err
		}
		return r.write(ctx, api)
	})
}

func (r *PostgresAPIRepository) Update(ctx context.Context, id domain.APIID, change func(context.Context, *domain.API) error) (err error) {
	defer derrors.Wrap(&err, "client.PostgresAPIRepository.Update")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		api, err := first(r.query(ctx, selectAPIs+` WHERE id = $1 FOR UPDATE`, id.String()))
		if err != nil {
			return err
		}
		if api == nil {
			return domain.ErrAPINotFound
		}
		if err := change(ctx, api); err != nil {
			return err
		}
		if len(api.Events()) == 0 {
			return nil
		}
		var types []string // NULL unless approved
		var approvedBy *int64
		var approvedAt *time.Time
		if receiver := api.TokenGrantReceiver(); receiver != nil {
			by := receiver.ApprovedBy.Int64()
			types, approvedBy, approvedAt = domain.AuthorizationDetailsTypeStrings(receiver.Types), &by, &receiver.ApprovedAt
		}
		_, err = r.db.Q(ctx).Exec(ctx, `
			UPDATE apis SET name = $2, description = $3, version = $4, updated_at = $5,
			                token_grant_types = $6, token_grant_approved_by = $7, token_grant_approved_at = $8 WHERE id = $1`,
			api.ID().String(), api.Name().String(), api.Description().String(), api.Version(), api.UpdatedAt(),
			types, approvedBy, approvedAt)
		if err != nil {
			return err
		}
		return r.write(ctx, api)
	})
}

// duplicate turns a unique violation into the domain's error.
func duplicate(err error) error {
	switch constraint, _ := database.UniqueViolation(err); constraint {
	case "apis_pkey":
		return domain.ErrDuplicateAPIID
	case "apis_app_id_key":
		return domain.ErrAppHasAPI
	}
	return err
}

// write stores the scopes and the audit records of the events. Scopes keep their rows while they
// are registered, so that what refers to them stays; a scope with grants is not removed.
func (r *PostgresAPIRepository) write(ctx context.Context, api *domain.API) error {
	querier := r.db.Q(ctx)
	scopes := api.Scopes()
	for position, scope := range scopes {
		if _, err := querier.Exec(ctx, `
			INSERT INTO api_scopes (api_id, name, description, grant_policy, position) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (api_id, name) DO UPDATE
			SET description = EXCLUDED.description, grant_policy = EXCLUDED.grant_policy, position = EXCLUDED.position`,
			api.ID().String(), scope.Name().String(), scope.Description().String(), scope.GrantPolicy().String(), position); err != nil {
			return err
		}
	}
	_, err := querier.Exec(ctx, `DELETE FROM api_scopes WHERE api_id = $1 AND NOT (name = ANY($2))`,
		api.ID().String(), domain.ScopeNames(scopes))
	if constraint, ok := database.ForeignKeyViolation(err); ok && constraint == "grants_api_id_scope_fkey" {
		return domain.ErrScopeInUse
	}
	if err != nil {
		return err
	}
	return r.recorder.Record(ctx, api.Events()...)
}

type scopeRow struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	GrantPolicy string `json:"grant_policy"`
}

func (r *PostgresAPIRepository) query(ctx context.Context, sql string, args ...any) ([]*domain.API, error) {
	rows, err := r.db.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*domain.API, error) {
		var (
			id, app, name, description string
			version                    int64
			created, updated           time.Time
			types                      []string
			approvedBy                 *int64
			approvedAt                 *time.Time
			scopeRows                  []scopeRow
		)
		if err := row.Scan(&id, &app, &name, &description, &version, &created, &updated, &types, &approvedBy, &approvedAt, &scopeRows); err != nil {
			return nil, err
		}
		scopes := make([]domain.Scope, len(scopeRows))
		for i, scope := range scopeRows {
			scopes[i] = domain.NewScope(domain.RestoreScopeName(scope.Name), domain.RestoreDescription(scope.Description), domain.RestoreGrantPolicy(scope.GrantPolicy))
		}
		var receiver *domain.TokenGrantReceiver
		if approvedBy != nil {
			receiver = &domain.TokenGrantReceiver{ApprovedBy: domain.RestoreAccountID(*approvedBy), ApprovedAt: *approvedAt}
			for _, t := range types {
				receiver.Types = append(receiver.Types, domain.RestoreAuthorizationDetailsType(t))
			}
		}
		return domain.RestoreAPI(domain.APISnapshot{
			ID: domain.RestoreAPIID(id), App: domain.RestoreAppID(app), Name: domain.RestoreAPIName(name),
			Description: domain.RestoreDescription(description), Scopes: scopes, Version: version,
			CreatedAt: created, UpdatedAt: updated, TokenGrantReceiver: receiver,
		}), nil
	})
}

func first(apis []*domain.API, err error) (*domain.API, error) {
	if err != nil || len(apis) == 0 {
		return nil, err
	}
	return apis[0], nil
}
