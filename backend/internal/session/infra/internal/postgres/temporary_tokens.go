package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

type PostgresTemporaryTokenRepository struct {
	db *database.DB
}

var _ domain.TemporaryTokenRepository = (*PostgresTemporaryTokenRepository)(nil)

func NewPostgresTemporaryTokenRepository(db *database.DB) *PostgresTemporaryTokenRepository {
	return &PostgresTemporaryTokenRepository{db: db}
}

func (r *PostgresTemporaryTokenRepository) Create(ctx context.Context, t *domain.TemporaryToken) (err error) {
	defer derrors.Wrap(&err, "session.PostgresTemporaryTokenRepository.Create")
	token := t.AccessToken()
	_, err = r.db.Q(ctx).Exec(ctx, `
		INSERT INTO issued_temporary_tokens (id, app_id, system_user_id, api_identifier, authorization_details, issued_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		t.ID().String(), token.Client().String(), token.Subject().String(), token.Audience().String(),
		t.AuthorizationDetails(), token.IssuedAt(), token.ExpiresAt())
	return err
}

func (r *PostgresTemporaryTokenRepository) Find(ctx context.Context, id domain.TokenID) (_ *domain.TemporaryToken, err error) {
	defer derrors.Wrap(&err, "session.PostgresTemporaryTokenRepository.Find")
	var (
		app, systemUser, api, rawDetails string
		issuedAt, expiresAt              time.Time
	)
	err = r.db.Q(ctx).QueryRow(ctx, `
		SELECT app_id, system_user_id, api_identifier, authorization_details, issued_at, expires_at
		FROM issued_temporary_tokens WHERE id = $1`, id.String()).
		Scan(&app, &systemUser, &api, &rawDetails, &issuedAt, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	claims := domain.StandardAccessTokenClaims{ID: id, IssuedAt: issuedAt}
	if claims.Client, err = domain.NewClientID(app); err != nil {
		return nil, err
	}
	if claims.Subject, err = domain.SystemUserSubject(systemUser); err != nil {
		return nil, err
	}
	if claims.Audience, err = domain.NewResourceAudience(api); err != nil {
		return nil, err
	}
	if claims.Lifetime, err = domain.NewAccessTokenLifetime(expiresAt.Sub(issuedAt)); err != nil {
		return nil, err
	}
	accessToken, err := domain.NewStandardAccessToken(claims)
	if err != nil {
		return nil, err
	}
	details, err := domain.ParseAuthorizationDetails(claims.Audience, rawDetails)
	if err != nil {
		return nil, err
	}
	return domain.RestoreTemporaryToken(accessToken, details), nil
}

func (r *PostgresTemporaryTokenRepository) DeleteExpiredBefore(ctx context.Context, t time.Time) (err error) {
	defer derrors.Wrap(&err, "session.PostgresTemporaryTokenRepository.DeleteExpiredBefore")
	_, err = r.db.Q(ctx).Exec(ctx, `DELETE FROM issued_temporary_tokens WHERE expires_at < $1`, t)
	return err
}
