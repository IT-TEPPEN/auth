// Package postgres は、session のリポジトリ（refresh_sessions）を PostgreSQL で実装する。
package postgres

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// Sessions は domain.Repository の実装（refresh_sessions）。
type Sessions struct{ db *database.DB }

var _ domain.Repository = (*Sessions)(nil)

// NewSessions は Sessions を作る。
func NewSessions(db *database.DB) *Sessions { return &Sessions{db: db} }

// Save は domain.Repository の実装。
func (r *Sessions) Save(ctx context.Context, s domain.RefreshSession) error {
	_, err := r.db.Q(ctx).Exec(ctx,
		`INSERT INTO refresh_sessions (user_id, session_key, audience, expires_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, session_key, audience) DO UPDATE SET expires_at = EXCLUDED.expires_at, updated_at = now()`,
		s.ID().AccountID().Int64(), s.ID().Key().String(), s.ID().Audience().String(), s.ExpiresAt())
	return err
}

// Exists は domain.Repository の実装。
func (r *Sessions) Exists(ctx context.Context, id domain.RefreshSessionID) (bool, error) {
	var ok bool
	err := r.db.Q(ctx).QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM refresh_sessions WHERE user_id = $1 AND session_key = $2 AND audience = $3)`,
		id.AccountID().Int64(), id.Key().String(), id.Audience().String()).Scan(&ok)
	return ok, err
}

// Delete は domain.Repository の実装。
func (r *Sessions) Delete(ctx context.Context, id domain.RefreshSessionID) error {
	_, err := r.db.Q(ctx).Exec(ctx,
		`DELETE FROM refresh_sessions WHERE user_id = $1 AND session_key = $2 AND audience = $3`,
		id.AccountID().Int64(), id.Key().String(), id.Audience().String())
	return err
}

// DeleteExpired は、期限切れのリフレッシュセッションを消す（起動時の掃除）。
func (r *Sessions) DeleteExpired(ctx context.Context) error {
	_, err := r.db.Q(ctx).Exec(ctx, "DELETE FROM refresh_sessions WHERE expires_at < $1", time.Now())
	return err
}
