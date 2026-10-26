package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/domain/account"
	"github.com/IT-TEPPEN/auth/internal/domain/session"
)

// HashSecret は、トークンの値（秘密）を保存するときのハッシュ（SHA-256 の 16 進）。値そのものは保存しない。
func HashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// SignInAttempts は account.SignInAttempts の実装。
type SignInAttempts struct{ db *DB }

// NewSignInAttempts は SignInAttempts を作る。
func NewSignInAttempts(db *DB) *SignInAttempts { return &SignInAttempts{db: db} }

// Record は account.SignInAttempts の実装。
func (r *SignInAttempts) Record(ctx context.Context, a account.SignInAttempt) error {
	_, err := r.db.q(ctx).Exec(ctx,
		`INSERT INTO sign_in_attempts (email, attempted_at, succeeded, failure_reason, ip_address, user_agent)
		 VALUES ($1, clock_timestamp(), $2, $3, $4, $5)`, a.Email, a.Succeeded, a.FailureReason, a.IP, a.UserAgent)
	return err
}

// RecentResults は account.SignInAttempts の実装。
func (r *SignInAttempts) RecentResults(ctx context.Context, email string, limit int) ([]bool, error) {
	rows, err := r.db.q(ctx).Query(ctx,
		`SELECT succeeded FROM sign_in_attempts WHERE email = $1 ORDER BY attempted_at DESC, id DESC LIMIT $2`, email, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[bool])
}

// PasswordTokens は account.PasswordTokens の実装。値はハッシュにして保存する。
type PasswordTokens struct{ db *DB }

// NewPasswordTokens は PasswordTokens を作る。
func NewPasswordTokens(db *DB) *PasswordTokens { return &PasswordTokens{db: db} }

// Save は account.PasswordTokens の実装。
func (r *PasswordTokens) Save(ctx context.Context, secret string, t account.PasswordToken) error {
	_, err := r.db.q(ctx).Exec(ctx,
		`INSERT INTO password_tokens (token_hash, user_id, purpose, expires_at) VALUES ($1, $2, $3, $4)`,
		HashSecret(secret), int64(t.AccountID), string(t.Purpose), t.ExpiresAt)
	return err
}

// Find は account.PasswordTokens の実装。
func (r *PasswordTokens) Find(ctx context.Context, secret string, purposes ...account.PasswordTokenPurpose) (*account.PasswordToken, error) {
	ps := make([]string, len(purposes))
	for i, p := range purposes {
		ps[i] = string(p)
	}
	var (
		t       account.PasswordToken
		id      int64
		purpose string
	)
	err := r.db.q(ctx).QueryRow(ctx,
		`SELECT user_id, purpose, expires_at FROM password_tokens
		  WHERE token_hash = $1 AND purpose = ANY($2) AND expires_at > now()`,
		HashSecret(secret), ps).Scan(&id, &purpose, &t.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t.AccountID, t.Purpose = account.ID(id), account.PasswordTokenPurpose(purpose)
	return &t, nil
}

// Delete は account.PasswordTokens の実装。
func (r *PasswordTokens) Delete(ctx context.Context, secret string) error {
	_, err := r.db.q(ctx).Exec(ctx, "DELETE FROM password_tokens WHERE token_hash = $1", HashSecret(secret))
	return err
}

// VerificationCodes は account.VerificationCodes の実装。
type VerificationCodes struct{ db *DB }

// NewVerificationCodes は VerificationCodes を作る。
func NewVerificationCodes(db *DB) *VerificationCodes { return &VerificationCodes{db: db} }

// Find は account.VerificationCodes の実装。
func (r *VerificationCodes) Find(ctx context.Context, id account.ID) (*account.VerificationCode, error) {
	c := account.VerificationCode{AccountID: id}
	err := r.db.q(ctx).QueryRow(ctx,
		`SELECT code, failed_count, expires_at FROM email_verification_codes WHERE user_id = $1`, int64(id)).
		Scan(&c.Code, &c.FailedCount, &c.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// Save は account.VerificationCodes の実装。あれば置き換える。
func (r *VerificationCodes) Save(ctx context.Context, c *account.VerificationCode) error {
	_, err := r.db.q(ctx).Exec(ctx,
		`INSERT INTO email_verification_codes (user_id, code, failed_count, expires_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id) DO UPDATE SET code = EXCLUDED.code, failed_count = EXCLUDED.failed_count,
		        expires_at = EXCLUDED.expires_at`,
		int64(c.AccountID), c.Code, c.FailedCount, c.ExpiresAt)
	return err
}

// Sessions は session.Repository の実装。
type Sessions struct{ db *DB }

// NewSessions は Sessions を作る。
func NewSessions(db *DB) *Sessions { return &Sessions{db: db} }

// Save は session.Repository の実装。
func (r *Sessions) Save(ctx context.Context, s session.RefreshSession) error {
	_, err := r.db.q(ctx).Exec(ctx,
		`INSERT INTO refresh_sessions (user_id, session_key, audience, expires_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, session_key, audience) DO UPDATE SET expires_at = EXCLUDED.expires_at, updated_at = now()`,
		int64(s.AccountID), s.Key, s.Audience, s.ExpiresAt)
	return err
}

// Exists は session.Repository の実装。
func (r *Sessions) Exists(ctx context.Context, id account.ID, key, audience string) (bool, error) {
	var ok bool
	err := r.db.q(ctx).QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM refresh_sessions WHERE user_id = $1 AND session_key = $2 AND audience = $3)`,
		int64(id), key, audience).Scan(&ok)
	return ok, err
}

// Delete は session.Repository の実装。
func (r *Sessions) Delete(ctx context.Context, id account.ID, key, audience string) error {
	_, err := r.db.q(ctx).Exec(ctx,
		`DELETE FROM refresh_sessions WHERE user_id = $1 AND session_key = $2 AND audience = $3`, int64(id), key, audience)
	return err
}

// DeleteExpired は、期限切れのリフレッシュセッションと一時トークンを消す（起動時の掃除）。
func (r *Sessions) DeleteExpired(ctx context.Context) error {
	if _, err := r.db.q(ctx).Exec(ctx, "DELETE FROM refresh_sessions WHERE expires_at < $1", time.Now()); err != nil {
		return err
	}
	_, err := r.db.q(ctx).Exec(ctx, "DELETE FROM temporary_tokens WHERE expires_at < $1", time.Now())
	return err
}
