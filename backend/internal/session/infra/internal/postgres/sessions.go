package postgres

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

type Sessions struct{ db *database.DB }

var _ domain.Repository = (*Sessions)(nil)

func NewSessions(db *database.DB) *Sessions { return &Sessions{db: db} }

func (r *Sessions) Save(ctx context.Context, s domain.RefreshSession) (err error) {
	defer derrors.Wrap(&err, "session.Sessions.Save")
	_, err = r.db.Q(ctx).Exec(ctx,
		`INSERT INTO refresh_sessions (user_id, session_key, audience, expires_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, session_key, audience) DO UPDATE SET expires_at = EXCLUDED.expires_at, updated_at = now()`,
		s.ID().AccountID().Int64(), s.ID().Key().String(), s.ID().Audience().String(), s.ExpiresAt())
	return err
}

func (r *Sessions) Exists(ctx context.Context, id domain.RefreshSessionID) (_ bool, err error) {
	defer derrors.Wrap(&err, "session.Sessions.Exists")
	var ok bool
	err = r.db.Q(ctx).QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM refresh_sessions WHERE user_id = $1 AND session_key = $2 AND audience = $3)`,
		id.AccountID().Int64(), id.Key().String(), id.Audience().String()).Scan(&ok)
	return ok, err
}

func (r *Sessions) Delete(ctx context.Context, id domain.RefreshSessionID) (err error) {
	defer derrors.Wrap(&err, "session.Sessions.Delete")
	_, err = r.db.Q(ctx).Exec(ctx,
		`DELETE FROM refresh_sessions WHERE user_id = $1 AND session_key = $2 AND audience = $3`,
		id.AccountID().Int64(), id.Key().String(), id.Audience().String())
	return err
}

func (r *Sessions) DeleteExpired(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "session.Sessions.DeleteExpired")
	_, err = r.db.Q(ctx).Exec(ctx, "DELETE FROM refresh_sessions WHERE expires_at < $1", time.Now())
	return err
}
