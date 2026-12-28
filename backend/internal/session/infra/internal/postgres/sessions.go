package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

type PostgresRefreshSessionRepository struct {
	db       *database.DB
	auditLog AuditLogWriter
}

type AuditLogWriter interface {
	Record(ctx context.Context, event audit.Event) error
}

var (
	_ domain.RefreshSessionRepository = (*PostgresRefreshSessionRepository)(nil)
	_ app.SessionListingPort          = (*PostgresRefreshSessionRepository)(nil)
)

func NewPostgresRefreshSessionRepository(db *database.DB, auditLog AuditLogWriter) *PostgresRefreshSessionRepository {
	return &PostgresRefreshSessionRepository{db: db, auditLog: auditLog}
}

func (r *PostgresRefreshSessionRepository) Save(ctx context.Context, s domain.RefreshSession) (err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshSessionRepository.Save")
	_, err = r.db.Q(ctx).Exec(ctx,
		`INSERT INTO refresh_sessions (user_id, session_key, audience, expires_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, session_key, audience) DO UPDATE SET expires_at = EXCLUDED.expires_at, updated_at = now()`,
		s.ID().AccountID().Int64(), s.ID().Key().String(), s.ID().Audience().String(), s.ExpiresAt())
	return err
}

func (r *PostgresRefreshSessionRepository) Exists(ctx context.Context, id domain.RefreshSessionID) (_ bool, err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshSessionRepository.Exists")
	var ok bool
	err = r.db.Q(ctx).QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM refresh_sessions
		  WHERE user_id = $1 AND session_key = $2 AND audience = $3 AND expires_at > now())`,
		id.AccountID().Int64(), id.Key().String(), id.Audience().String()).Scan(&ok)
	return ok, err
}

func (r *PostgresRefreshSessionRepository) Delete(ctx context.Context, id domain.RefreshSessionID,
	change func(context.Context, *domain.RefreshSession) error) (err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshSessionRepository.Delete")
	audience := id.Audience()
	return r.delete(ctx, id.AccountID(), id.Key(), &audience, change)
}

func (r *PostgresRefreshSessionRepository) DeleteByKey(ctx context.Context, account domain.AccountID, key domain.SessionKey,
	change func(context.Context, *domain.RefreshSession) error) (err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshSessionRepository.DeleteByKey")
	err = r.delete(ctx, account, key, nil, change)
	if errors.Is(err, domain.ErrRefreshSessionNotFound) {
		return nil
	}
	return err
}

// delete deletes the account's sessions with the key (and the audience, if not nil) and records the
// events change makes on each of them. No session deleted is domain.ErrRefreshSessionNotFound.
func (r *PostgresRefreshSessionRepository) delete(ctx context.Context, account domain.AccountID, key domain.SessionKey,
	audience *domain.Audience, change func(context.Context, *domain.RefreshSession) error) error {
	sql := `DELETE FROM refresh_sessions WHERE user_id = $1 AND session_key = $2`
	args := []any{account.Int64(), key.String()}
	if audience != nil {
		sql += ` AND audience = $3`
		args = append(args, audience.String())
	}
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		rows, err := r.db.Q(ctx).Query(ctx, sql+` RETURNING audience, expires_at`, args...)
		if err != nil {
			return err
		}
		sessions, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.RefreshSession, error) {
			var (
				audience  string
				expiresAt time.Time
			)
			if err := row.Scan(&audience, &expiresAt); err != nil {
				return domain.RefreshSession{}, err
			}
			aud, err := domain.NewAudience(audience)
			if err != nil {
				return domain.RefreshSession{}, err
			}
			id, err := domain.NewRefreshSessionID(account, key, aud)
			if err != nil {
				return domain.RefreshSession{}, err
			}
			return domain.NewRefreshSession(id, expiresAt)
		})
		if err != nil {
			return err
		}
		if len(sessions) == 0 {
			return domain.ErrRefreshSessionNotFound
		}
		for _, session := range sessions {
			if err := change(ctx, &session); err != nil {
				return err
			}
			for _, event := range session.Events() {
				auditEvent, err := app.AuditEventOf(event)
				if err != nil {
					return err
				}
				if err := r.auditLog.Record(ctx, auditEvent); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *PostgresRefreshSessionRepository) DeleteAll(ctx context.Context, account domain.AccountID) (_ int64, err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshSessionRepository.DeleteAll")
	tag, err := r.db.Q(ctx).Exec(ctx, `DELETE FROM refresh_sessions WHERE user_id = $1`, account.Int64())
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (r *PostgresRefreshSessionRepository) ApplicationSessions(ctx context.Context, account *domain.AccountID) (_ []app.SessionRow, err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshSessionRepository.ApplicationSessions")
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

func (r *PostgresRefreshSessionRepository) DeleteExpired(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshSessionRepository.DeleteExpired")
	_, err = r.db.Q(ctx).Exec(ctx, "DELETE FROM refresh_sessions WHERE expires_at < $1", time.Now())
	return err
}
