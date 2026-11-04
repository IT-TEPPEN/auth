package postgres

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// TemporaryTokens stores temporary tokens in temporary_tokens.
type TemporaryTokens struct{ db *database.DB }

var _ domain.TemporaryTokenRepository = (*TemporaryTokens)(nil)

func NewTemporaryTokens(db *database.DB) *TemporaryTokens { return &TemporaryTokens{db: db} }

// temporaryTokenAudience is the Python version's token_for for system users ("system"),
// which the data import copies into the audience column.
const temporaryTokenAudience = "system"

func (r *TemporaryTokens) Save(ctx context.Context, t domain.TemporaryToken) (err error) {
	defer derrors.Wrap(&err, "session.TemporaryTokens.Save")
	_, err = r.db.Q(ctx).Exec(ctx,
		`INSERT INTO temporary_tokens (token_hash, system_user_id, audience, created_at, expires_at) VALUES ($1, $2, $3, $4, $5)`,
		t.ID().String(), t.SystemUser().String(), temporaryTokenAudience, t.CreatedAt(), t.ExpiresAt())
	return err
}

func (r *TemporaryTokens) DeleteExpired(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "session.TemporaryTokens.DeleteExpired")
	_, err = r.db.Q(ctx).Exec(ctx, "DELETE FROM temporary_tokens WHERE expires_at < $1", time.Now())
	return err
}
