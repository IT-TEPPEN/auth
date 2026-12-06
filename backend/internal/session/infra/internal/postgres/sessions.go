package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

type Sessions struct{ db *database.DB }

var (
	_ domain.Repository  = (*Sessions)(nil)
	_ app.SessionListing = (*Sessions)(nil)
)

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
		`SELECT EXISTS (SELECT 1 FROM refresh_sessions
		  WHERE user_id = $1 AND session_key = $2 AND audience = $3 AND expires_at > now())`,
		id.AccountID().Int64(), id.Key().String(), id.Audience().String()).Scan(&ok)
	return ok, err
}

func (r *Sessions) Delete(ctx context.Context, id domain.RefreshSessionID) (_ bool, err error) {
	defer derrors.Wrap(&err, "session.Sessions.Delete")
	tag, err := r.db.Q(ctx).Exec(ctx,
		`DELETE FROM refresh_sessions WHERE user_id = $1 AND session_key = $2 AND audience = $3`,
		id.AccountID().Int64(), id.Key().String(), id.Audience().String())
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Sessions) DeleteByKey(ctx context.Context, account domain.AccountID, key domain.SessionKey) (_ int64, err error) {
	defer derrors.Wrap(&err, "session.Sessions.DeleteByKey")
	tag, err := r.db.Q(ctx).Exec(ctx, `DELETE FROM refresh_sessions WHERE user_id = $1 AND session_key = $2`,
		account.Int64(), key.String())
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (r *Sessions) DeleteAll(ctx context.Context, account domain.AccountID) (_ int64, err error) {
	defer derrors.Wrap(&err, "session.Sessions.DeleteAll")
	tag, err := r.db.Q(ctx).Exec(ctx, `DELETE FROM refresh_sessions WHERE user_id = $1`, account.Int64())
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (r *Sessions) ApplicationSessions(ctx context.Context, account *domain.AccountID) (_ []app.SessionRow, err error) {
	defer derrors.Wrap(&err, "session.Sessions.ApplicationSessions")
	sql := `SELECT id, user_id, session_key, audience, expires_at, updated_at FROM refresh_sessions WHERE audience <> $1`
	args := []any{domain.DefaultAudience().String()}
	if account != nil {
		sql += ` AND user_id = $2`
		args = append(args, account.Int64())
	}
	rows, err := r.db.Q(ctx).Query(ctx, sql+` ORDER BY user_id, audience, id`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.SessionRow, error) {
		var (
			s      app.SessionRow
			userID int64
		)
		if err := row.Scan(&s.ID, &userID, &s.Key, &s.Audience, &s.ExpiresAt, &s.UpdatedAt); err != nil {
			return s, err
		}
		s.AccountID, err = domain.NewAccountID(userID)
		return s, err
	})
}

func (r *Sessions) DeleteExpired(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "session.Sessions.DeleteExpired")
	_, err = r.db.Q(ctx).Exec(ctx, "DELETE FROM refresh_sessions WHERE expires_at < $1", time.Now())
	return err
}
