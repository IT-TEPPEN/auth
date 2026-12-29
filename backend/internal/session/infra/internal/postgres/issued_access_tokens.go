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

type PostgresIssuedAccessTokenRepository struct {
	db *database.DB
}

var _ domain.IssuedAccessTokenRepository = (*PostgresIssuedAccessTokenRepository)(nil)

func NewPostgresIssuedAccessTokenRepository(db *database.DB) *PostgresIssuedAccessTokenRepository {
	return &PostgresIssuedAccessTokenRepository{db: db}
}

func (r *PostgresIssuedAccessTokenRepository) Create(ctx context.Context, t *domain.IssuedAccessToken) (err error) {
	defer derrors.Wrap(&err, "session.PostgresIssuedAccessTokenRepository.Create")
	_, err = r.db.Q(ctx).Exec(ctx, `
		INSERT INTO issued_access_tokens (id, refresh_token_id, api_scopes, expires_at) VALUES ($1, $2, $3, $4)`,
		t.ID().String(), t.RefreshToken().String(), newAPIScopesColumn(t.APIScopes()), t.ExpiresAt())
	return err
}

func (r *PostgresIssuedAccessTokenRepository) Find(ctx context.Context, id domain.TokenID) (_ *domain.IssuedAccessToken, err error) {
	defer derrors.Wrap(&err, "session.PostgresIssuedAccessTokenRepository.Find")
	var (
		refreshToken string
		apiScopes    apiScopesColumn
		s            = domain.IssuedAccessTokenSnapshot{ID: id}
	)
	err = r.db.Q(ctx).QueryRow(ctx, `SELECT refresh_token_id, api_scopes, expires_at FROM issued_access_tokens WHERE id = $1`, id.String()).
		Scan(&refreshToken, &apiScopes, &s.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if s.RefreshToken, err = domain.NewRefreshTokenID(refreshToken); err != nil {
		return nil, err
	}
	if s.APIScopes, err = apiScopes.scopes(); err != nil {
		return nil, err
	}
	return domain.RestoreIssuedAccessToken(s), nil
}

func (r *PostgresIssuedAccessTokenRepository) DeleteExpiredBefore(ctx context.Context, t time.Time) (_ int64, err error) {
	defer derrors.Wrap(&err, "session.PostgresIssuedAccessTokenRepository.DeleteExpiredBefore")
	tag, err := r.db.Q(ctx).Exec(ctx, `DELETE FROM issued_access_tokens WHERE expires_at < $1`, t)
	return tag.RowsAffected(), err
}
