package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

// PostgresSSOSettingsRepository stores the apps' SSO settings in app_sso_settings, and their
// client_secrets in app_sso_client_secrets.
type PostgresSSOSettingsRepository struct {
	db       *database.DB
	recorder audit.Recorder[domain.Event]
}

var _ domain.SSOSettingsRepository = (*PostgresSSOSettingsRepository)(nil)

func NewPostgresSSOSettingsRepository(db *database.DB, auditLog audit.Log) *PostgresSSOSettingsRepository {
	return &PostgresSSOSettingsRepository{db: db, recorder: audit.NewRecorder(auditLog, app.AuditEventOf)}
}

// NextClientSecretID makes a random ID. A collision fails the insert (primary key).
func (r *PostgresSSOSettingsRepository) NextClientSecretID(_ context.Context) (_ domain.ClientSecretID, err error) {
	defer derrors.Wrap(&err, "client.PostgresSSOSettingsRepository.NextClientSecretID")
	random, err := secret.RandomString(domain.ClientSecretIDRandomLength)
	if err != nil {
		return domain.ClientSecretID{}, err
	}
	return domain.NewClientSecretID(domain.ClientSecretIDPrefix + random)
}

const selectSSOSettings = `
	SELECT app_id, client_type, redirect_uris, post_logout_redirect_uris, version, created_at, updated_at,
	       COALESCE((SELECT json_agg(json_build_object(
	           'id', c.id, 'name', c.name, 'hash', c.hash, 'active', c.active, 'created_by', c.created_by,
	           'created_at', c.created_at, 'expires_at', c.expires_at) ORDER BY c.created_at, c.id)
	           FROM app_sso_client_secrets c WHERE c.app_id = app_sso_settings.app_id), '[]')
	  FROM app_sso_settings WHERE app_id = $1`

func (r *PostgresSSOSettingsRepository) Find(ctx context.Context, app domain.AppID) (_ *domain.SSOSettings, err error) {
	defer derrors.Wrap(&err, "client.PostgresSSOSettingsRepository.Find")
	return r.find(ctx, selectSSOSettings, app)
}

func (r *PostgresSSOSettingsRepository) Create(ctx context.Context, settings *domain.SSOSettings) (err error) {
	defer derrors.Wrap(&err, "client.PostgresSSOSettingsRepository.Create")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		_, err := r.db.Q(ctx).Exec(ctx, `
			INSERT INTO app_sso_settings (app_id, client_type, redirect_uris, post_logout_redirect_uris, version, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			settings.ID().String(), settings.ClientType().String(),
			domain.RedirectURIStrings(settings.RedirectURIs()), domain.RedirectURIStrings(settings.PostLogoutRedirectURIs()),
			settings.Version(), settings.CreatedAt(), settings.UpdatedAt())
		if constraint, ok := database.UniqueViolation(err); ok && constraint == "app_sso_settings_pkey" {
			return domain.ErrAppHasSSO
		}
		if err != nil {
			return err
		}
		return r.write(ctx, settings)
	})
}

func (r *PostgresSSOSettingsRepository) Update(ctx context.Context, app domain.AppID, change func(context.Context, *domain.SSOSettings) error) (err error) {
	defer derrors.Wrap(&err, "client.PostgresSSOSettingsRepository.Update")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		settings, err := r.find(ctx, selectSSOSettings+` FOR UPDATE`, app)
		if err != nil {
			return err
		}
		if settings == nil {
			return domain.ErrSSONotFound
		}
		if err := change(ctx, settings); err != nil {
			return err
		}
		if len(settings.Events()) == 0 {
			return nil
		}
		_, err = r.db.Q(ctx).Exec(ctx, `
			UPDATE app_sso_settings
			   SET client_type = $2, redirect_uris = $3, post_logout_redirect_uris = $4, version = $5, updated_at = $6
			 WHERE app_id = $1`,
			settings.ID().String(), settings.ClientType().String(),
			domain.RedirectURIStrings(settings.RedirectURIs()), domain.RedirectURIStrings(settings.PostLogoutRedirectURIs()),
			settings.Version(), settings.UpdatedAt())
		if err != nil {
			return err
		}
		return r.write(ctx, settings)
	})
}

// write stores the client_secrets and the audit records of the events. Only active changes once a
// client_secret is issued.
func (r *PostgresSSOSettingsRepository) write(ctx context.Context, settings *domain.SSOSettings) error {
	querier := r.db.Q(ctx)
	secrets := settings.ClientSecrets()
	ids := make([]string, len(secrets))
	for i, c := range secrets {
		ids[i] = c.ID().String()
		if _, err := querier.Exec(ctx, `
			INSERT INTO app_sso_client_secrets (id, app_id, name, hash, active, created_by, created_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (id) DO UPDATE SET active = EXCLUDED.active`,
			c.ID().String(), settings.ID().String(), c.Name().String(), c.Hash().String(), c.IsActive(),
			c.CreatedBy().Int64(), c.CreatedAt(), c.ExpiresAt()); err != nil {
			return err
		}
	}
	if _, err := querier.Exec(ctx, `DELETE FROM app_sso_client_secrets WHERE app_id = $1 AND NOT (id = ANY($2))`,
		settings.ID().String(), ids); err != nil {
		return err
	}
	return r.recorder.Record(ctx, settings.Events()...)
}

func (r *PostgresSSOSettingsRepository) find(ctx context.Context, sql string, app domain.AppID) (*domain.SSOSettings, error) {
	var (
		appID, clientType                    string
		redirectURIs, postLogoutRedirectURIs []string
		version                              int64
		created, updated                     time.Time
		secretRows                           []clientSecretRow
	)
	err := r.db.Q(ctx).QueryRow(ctx, sql, app.String()).
		Scan(&appID, &clientType, &redirectURIs, &postLogoutRedirectURIs, &version, &created, &updated, &secretRows)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return domain.RestoreSSOSettings(domain.SSOSettingsSnapshot{
		App: domain.RestoreAppID(appID), ClientType: domain.RestoreClientType(clientType),
		RedirectURIs: restoreRedirectURIs(redirectURIs), PostLogoutRedirectURIs: restoreRedirectURIs(postLogoutRedirectURIs),
		ClientSecrets: restoreClientSecrets(secretRows),
		Version:       version, CreatedAt: created, UpdatedAt: updated,
	}), nil
}

type clientSecretRow struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Hash      string    `json:"hash"`
	Active    bool      `json:"active"`
	CreatedBy int64     `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

func restoreClientSecrets(rows []clientSecretRow) []domain.ClientSecretSnapshot {
	out := make([]domain.ClientSecretSnapshot, len(rows))
	for i, row := range rows {
		out[i] = domain.ClientSecretSnapshot{
			ID: domain.RestoreClientSecretID(row.ID), Name: domain.RestoreClientSecretName(row.Name),
			Hash: domain.RestoreClientSecretHash(row.Hash), Active: row.Active,
			CreatedBy: domain.RestoreAccountID(row.CreatedBy), CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt,
		}
	}
	return out
}

func restoreRedirectURIs(uris []string) []domain.RedirectURI {
	out := make([]domain.RedirectURI, len(uris))
	for i, u := range uris {
		out[i] = domain.RestoreRedirectURI(u)
	}
	return out
}
