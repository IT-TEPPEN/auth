package postgres

import (
	"context"
	"time"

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

func (r *PostgresTemporaryTokenRepository) DeleteExpiredBefore(ctx context.Context, t time.Time) (err error) {
	defer derrors.Wrap(&err, "session.PostgresTemporaryTokenRepository.DeleteExpiredBefore")
	_, err = r.db.Q(ctx).Exec(ctx, `DELETE FROM issued_temporary_tokens WHERE expires_at < $1`, t)
	return err
}
