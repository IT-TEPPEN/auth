// Package postgres stores token grants in token_grants.
package postgres

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/grant/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type PostgresTokenGrantRepository struct{ db *database.DB }

var _ domain.TokenGrantRepository = (*PostgresTokenGrantRepository)(nil)

func NewPostgresTokenGrantRepository(db *database.DB) *PostgresTokenGrantRepository {
	return &PostgresTokenGrantRepository{db: db}
}

func (r *PostgresTokenGrantRepository) Create(ctx context.Context, grant *domain.TokenGrant) (err error) {
	defer derrors.Wrap(&err, "grant.PostgresTokenGrantRepository.Create")
	_, err = r.db.Q(ctx).Exec(ctx, `
		INSERT INTO token_grants (id, app_id, system_user_id, api_identifier, authorization_details, issued_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		grant.ID().String(), grant.App().String(), grant.SystemUser().String(), grant.Details().API().String(),
		grant.Details().JSON(), grant.Validity().From(), grant.Validity().Until())
	return err
}

func (r *PostgresTokenGrantRepository) DeleteExpiredBefore(ctx context.Context, t time.Time) (err error) {
	defer derrors.Wrap(&err, "grant.PostgresTokenGrantRepository.DeleteExpiredBefore")
	_, err = r.db.Q(ctx).Exec(ctx, `DELETE FROM token_grants WHERE expires_at < $1`, t)
	return err
}
