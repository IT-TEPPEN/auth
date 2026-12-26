package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// PostgresSSOSettingsRepository stores the apps' SSO settings in app_sso_settings.
type PostgresSSOSettingsRepository struct {
	db       *database.DB
	auditLog AuditLogWriter
}

var _ domain.SSOSettingsRepository = (*PostgresSSOSettingsRepository)(nil)

func NewPostgresSSOSettingsRepository(db *database.DB, auditLog AuditLogWriter) *PostgresSSOSettingsRepository {
	return &PostgresSSOSettingsRepository{db: db, auditLog: auditLog}
}

const selectSSOSettings = `
	SELECT app_id, client_type, redirect_uris, post_logout_redirect_uris, version, created_at, updated_at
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
		return record(ctx, r.auditLog, settings.Events())
	})
}

func (r *PostgresSSOSettingsRepository) Update(ctx context.Context, app domain.AppID, change func(*domain.SSOSettings) error) (err error) {
	defer derrors.Wrap(&err, "client.PostgresSSOSettingsRepository.Update")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		settings, err := r.find(ctx, selectSSOSettings+` FOR UPDATE`, app)
		if err != nil {
			return err
		}
		if settings == nil {
			return domain.ErrSSONotFound
		}
		if err := change(settings); err != nil {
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
		return record(ctx, r.auditLog, settings.Events())
	})
}

func (r *PostgresSSOSettingsRepository) find(ctx context.Context, sql string, app domain.AppID) (*domain.SSOSettings, error) {
	var (
		appID, clientType                    string
		redirectURIs, postLogoutRedirectURIs []string
		version                              int64
		created, updated                     time.Time
	)
	err := r.db.Q(ctx).QueryRow(ctx, sql, app.String()).
		Scan(&appID, &clientType, &redirectURIs, &postLogoutRedirectURIs, &version, &created, &updated)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return domain.RestoreSSOSettings(domain.SSOSettingsSnapshot{
		App: domain.RestoreAppID(appID), ClientType: domain.RestoreClientType(clientType),
		RedirectURIs: restoreRedirectURIs(redirectURIs), PostLogoutRedirectURIs: restoreRedirectURIs(postLogoutRedirectURIs),
		Version: version, CreatedAt: created, UpdatedAt: updated,
	}), nil
}

func restoreRedirectURIs(uris []string) []domain.RedirectURI {
	out := make([]domain.RedirectURI, len(uris))
	for i, u := range uris {
		out[i] = domain.RestoreRedirectURI(u)
	}
	return out
}
