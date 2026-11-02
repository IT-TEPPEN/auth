package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

// SignInAttempts は domain.SignInAttempts の実装。
type SignInAttempts struct{ db *database.DB }

var _ domain.SignInAttempts = (*SignInAttempts)(nil)

// NewSignInAttempts は SignInAttempts を作る。
func NewSignInAttempts(db *database.DB) *SignInAttempts { return &SignInAttempts{db: db} }

// Record は domain.SignInAttempts の実装。
func (r *SignInAttempts) Record(ctx context.Context, a domain.SignInAttempt) error {
	_, err := r.db.Q(ctx).Exec(ctx,
		`INSERT INTO sign_in_attempts (email, attempted_at, succeeded, failure_reason, ip_address, user_agent)
		 VALUES ($1, clock_timestamp(), $2, $3, $4, $5)`, a.Email(), a.Succeeded(), a.FailureReason().String(), a.IP(), a.UserAgent())
	return err
}

// RecentResults は domain.SignInAttempts の実装。
func (r *SignInAttempts) RecentResults(ctx context.Context, email string, limit int) ([]bool, error) {
	rows, err := r.db.Q(ctx).Query(ctx,
		`SELECT succeeded FROM sign_in_attempts WHERE email = $1 ORDER BY attempted_at DESC, id DESC LIMIT $2`, email, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[bool])
}

// PasswordTokens は domain.PasswordTokens の実装。値はハッシュにして保存する。
type PasswordTokens struct{ db *database.DB }

var _ domain.PasswordTokens = (*PasswordTokens)(nil)

// NewPasswordTokens は PasswordTokens を作る。
func NewPasswordTokens(db *database.DB) *PasswordTokens { return &PasswordTokens{db: db} }

// Save は domain.PasswordTokens の実装。
func (r *PasswordTokens) Save(ctx context.Context, value domain.TokenSecret, t domain.PasswordToken) error {
	_, err := r.db.Q(ctx).Exec(ctx,
		`INSERT INTO password_tokens (token_hash, user_id, purpose, expires_at) VALUES ($1, $2, $3, $4)`,
		secret.Hash(value.String()), t.AccountID().Int64(), t.Purpose().String(), t.ExpiresAt())
	return err
}

// Find は domain.PasswordTokens の実装。
func (r *PasswordTokens) Find(ctx context.Context, value domain.TokenSecret, purposes ...domain.PasswordTokenPurpose) (*domain.PasswordToken, error) {
	ps := make([]string, len(purposes))
	for i, p := range purposes {
		ps[i] = p.String()
	}
	var (
		id        int64
		purpose   string
		expiresAt time.Time
	)
	err := r.db.Q(ctx).QueryRow(ctx,
		`SELECT user_id, purpose, expires_at FROM password_tokens
		  WHERE token_hash = $1 AND purpose = ANY($2) AND expires_at > now()`,
		secret.Hash(value.String()), ps).Scan(&id, &purpose, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p, err := domain.ParsePasswordTokenPurpose(purpose)
	if err != nil {
		return nil, err
	}
	t := domain.RestorePasswordToken(domain.RestoreID(id), p, expiresAt)
	return &t, nil
}

// Delete は domain.PasswordTokens の実装。
func (r *PasswordTokens) Delete(ctx context.Context, value domain.TokenSecret) error {
	_, err := r.db.Q(ctx).Exec(ctx, "DELETE FROM password_tokens WHERE token_hash = $1", secret.Hash(value.String()))
	return err
}

// VerificationCodes は domain.VerificationCodes の実装。
type VerificationCodes struct{ db *database.DB }

var _ domain.VerificationCodes = (*VerificationCodes)(nil)

// NewVerificationCodes は VerificationCodes を作る。
func NewVerificationCodes(db *database.DB) *VerificationCodes { return &VerificationCodes{db: db} }

// Find は domain.VerificationCodes の実装。
func (r *VerificationCodes) Find(ctx context.Context, id domain.ID) (*domain.VerificationCode, error) {
	var (
		code      string
		failed    int
		expiresAt time.Time
	)
	err := r.db.Q(ctx).QueryRow(ctx,
		`SELECT code, failed_count, expires_at FROM email_verification_codes WHERE user_id = $1`, id.Int64()).
		Scan(&code, &failed, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return domain.RestoreVerificationCode(id, domain.RestoreSixDigitCode(code), failed, expiresAt), nil
}

// Save は domain.VerificationCodes の実装。あれば置き換える。
func (r *VerificationCodes) Save(ctx context.Context, c *domain.VerificationCode) error {
	_, err := r.db.Q(ctx).Exec(ctx,
		`INSERT INTO email_verification_codes (user_id, code, failed_count, expires_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id) DO UPDATE SET code = EXCLUDED.code, failed_count = EXCLUDED.failed_count,
		        expires_at = EXCLUDED.expires_at`,
		c.AccountID().Int64(), c.Code().String(), c.FailedCount(), c.ExpiresAt())
	return err
}
