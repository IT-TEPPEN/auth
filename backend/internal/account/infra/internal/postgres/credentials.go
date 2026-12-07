package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
)

type SignInAttempts struct{ db *database.DB }

var _ domain.SignInAttempts = (*SignInAttempts)(nil)

func NewSignInAttempts(db *database.DB) *SignInAttempts { return &SignInAttempts{db: db} }

func (r *SignInAttempts) Record(ctx context.Context, a domain.SignInAttempt) (err error) {
	defer derrors.Wrap(&err, "account.SignInAttempts.Record")
	_, err = r.db.Q(ctx).Exec(ctx,
		`INSERT INTO sign_in_attempts (email, attempted_at, succeeded, failure_reason, ip_address, user_agent)
		 VALUES ($1, clock_timestamp(), $2, $3, $4, $5)`, a.Email(), a.Succeeded(), a.FailureReason().String(), a.IP(), a.UserAgent())
	return err
}

func (r *SignInAttempts) RecentResults(ctx context.Context, email string, limit int) (_ []bool, err error) {
	defer derrors.Wrap(&err, "account.SignInAttempts.RecentResults")
	rows, err := r.db.Q(ctx).Query(ctx,
		`SELECT succeeded FROM sign_in_attempts WHERE lower(email) = lower($1) ORDER BY attempted_at DESC, id DESC LIMIT $2`, email, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[bool])
}

// Only the hash of the secret is stored.
type PasswordTokens struct{ db *database.DB }

var _ domain.PasswordTokens = (*PasswordTokens)(nil)

func NewPasswordTokens(db *database.DB) *PasswordTokens { return &PasswordTokens{db: db} }

func (r *PasswordTokens) Save(ctx context.Context, t domain.PasswordToken) (err error) {
	defer derrors.Wrap(&err, "account.PasswordTokens.Save")
	_, err = r.db.Q(ctx).Exec(ctx,
		`INSERT INTO password_tokens (token_hash, user_id, purpose, expires_at) VALUES ($1, $2, $3, $4)`,
		secret.Hash(t.ID().Reveal()), t.AccountID().Int64(), t.Purpose().String(), t.ExpiresAt())
	return err
}

func (r *PasswordTokens) Find(ctx context.Context, value domain.TokenSecret, purposes ...domain.PasswordTokenPurpose) (_ *domain.PasswordToken, err error) {
	defer derrors.Wrap(&err, "account.PasswordTokens.Find")
	ps := make([]string, len(purposes))
	for i, p := range purposes {
		ps[i] = p.String()
	}
	var (
		id        int64
		purpose   string
		expiresAt time.Time
	)
	err = r.db.Q(ctx).QueryRow(ctx,
		`SELECT user_id, purpose, expires_at FROM password_tokens
		  WHERE token_hash = $1 AND purpose = ANY($2) AND expires_at > now()`,
		secret.Hash(value.Reveal()), ps).Scan(&id, &purpose, &expiresAt)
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
	t := domain.RestorePasswordToken(value, domain.RestoreID(id), p, expiresAt)
	return &t, nil
}

func (r *PasswordTokens) Delete(ctx context.Context, value domain.TokenSecret) (err error) {
	defer derrors.Wrap(&err, "account.PasswordTokens.Delete")
	_, err = r.db.Q(ctx).Exec(ctx, "DELETE FROM password_tokens WHERE token_hash = $1", secret.Hash(value.Reveal()))
	return err
}

func (r *PasswordTokens) DeleteAll(ctx context.Context, account domain.ID) (err error) {
	defer derrors.Wrap(&err, "account.PasswordTokens.DeleteAll")
	_, err = r.db.Q(ctx).Exec(ctx, "DELETE FROM password_tokens WHERE user_id = $1", account.Int64())
	return err
}

type VerificationCodes struct{ db *database.DB }

var _ domain.VerificationCodes = (*VerificationCodes)(nil)

func NewVerificationCodes(db *database.DB) *VerificationCodes { return &VerificationCodes{db: db} }

func (r *VerificationCodes) Find(ctx context.Context, id domain.ID) (_ *domain.VerificationCode, err error) {
	defer derrors.Wrap(&err, "account.VerificationCodes.Find")
	var (
		code      string
		failed    int
		expiresAt time.Time
	)
	err = r.db.Q(ctx).QueryRow(ctx,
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

// Save replaces the existing code.
func (r *VerificationCodes) Save(ctx context.Context, c *domain.VerificationCode) (err error) {
	defer derrors.Wrap(&err, "account.VerificationCodes.Save")
	_, err = r.db.Q(ctx).Exec(ctx,
		`INSERT INTO email_verification_codes (user_id, code, failed_count, expires_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id) DO UPDATE SET code = EXCLUDED.code, failed_count = EXCLUDED.failed_count,
		        expires_at = EXCLUDED.expires_at`,
		c.ID().Int64(), c.Code().Reveal(), c.FailedCount(), c.ExpiresAt())
	return err
}

func (r *VerificationCodes) Delete(ctx context.Context, account domain.ID) (err error) {
	defer derrors.Wrap(&err, "account.VerificationCodes.Delete")
	_, err = r.db.Q(ctx).Exec(ctx, "DELETE FROM email_verification_codes WHERE user_id = $1", account.Int64())
	return err
}
