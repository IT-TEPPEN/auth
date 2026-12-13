package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

type PostgresSignInAttemptRepository struct{ db *database.DB }

var _ domain.SignInAttemptRepository = (*PostgresSignInAttemptRepository)(nil)

func NewPostgresSignInAttemptRepository(db *database.DB) *PostgresSignInAttemptRepository {
	return &PostgresSignInAttemptRepository{db: db}
}

func (r *PostgresSignInAttemptRepository) Record(ctx context.Context, a domain.SignInAttempt) (err error) {
	defer derrors.Wrap(&err, "account.PostgresSignInAttemptRepository.Record")
	_, err = r.db.Q(ctx).Exec(ctx,
		`INSERT INTO sign_in_attempts (email, attempted_at, succeeded, failure_reason, ip_address, user_agent)
		 VALUES ($1, clock_timestamp(), $2, $3, $4, $5)`, a.Email(), a.Succeeded(), a.FailureReason().String(), a.IP(), a.UserAgent())
	return err
}

func (r *PostgresSignInAttemptRepository) RecentResults(ctx context.Context, email string, limit int) (_ []bool, err error) {
	defer derrors.Wrap(&err, "account.PostgresSignInAttemptRepository.RecentResults")
	rows, err := r.db.Q(ctx).Query(ctx,
		`SELECT succeeded FROM sign_in_attempts WHERE lower(email) = lower($1) ORDER BY attempted_at DESC, id DESC LIMIT $2`, email, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[bool])
}

type PostgresPasswordTokenRepository struct{ db *database.DB }

var _ domain.PasswordTokenRepository = (*PostgresPasswordTokenRepository)(nil)

func NewPostgresPasswordTokenRepository(db *database.DB) *PostgresPasswordTokenRepository {
	return &PostgresPasswordTokenRepository{db: db}
}

func (r *PostgresPasswordTokenRepository) Save(ctx context.Context, account domain.ID, t domain.PasswordToken) (err error) {
	defer derrors.Wrap(&err, "account.PostgresPasswordTokenRepository.Save")
	return insertPasswordToken(ctx, r.db, account, t)
}

func insertPasswordToken(ctx context.Context, db *database.DB, account domain.ID, t domain.PasswordToken) error {
	_, err := db.Q(ctx).Exec(ctx,
		`INSERT INTO password_tokens (token_hash, user_id, purpose, expires_at) VALUES ($1, $2, $3, $4)`,
		t.ID().String(), account.Int64(), t.Purpose().String(), t.ExpiresAt())
	return err
}

func deletePasswordToken(ctx context.Context, db *database.DB, t domain.PasswordToken) error {
	_, err := db.Q(ctx).Exec(ctx, "DELETE FROM password_tokens WHERE token_hash = $1", t.ID().String())
	return err
}

func (r *PostgresPasswordTokenRepository) DeleteAll(ctx context.Context, account domain.ID) (err error) {
	defer derrors.Wrap(&err, "account.PostgresPasswordTokenRepository.DeleteAll")
	_, err = r.db.Q(ctx).Exec(ctx, "DELETE FROM password_tokens WHERE user_id = $1", account.Int64())
	return err
}

type PostgresVerificationCodeRepository struct{ db *database.DB }

var _ domain.VerificationCodeRepository = (*PostgresVerificationCodeRepository)(nil)

func NewPostgresVerificationCodeRepository(db *database.DB) *PostgresVerificationCodeRepository {
	return &PostgresVerificationCodeRepository{db: db}
}

// saveVerificationCode replaces the account's code.
func saveVerificationCode(ctx context.Context, db *database.DB, account domain.ID, c domain.VerificationCode) error {
	_, err := db.Q(ctx).Exec(ctx,
		`INSERT INTO email_verification_codes (user_id, code, failed_count, expires_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id) DO UPDATE SET code = EXCLUDED.code, failed_count = EXCLUDED.failed_count,
		        expires_at = EXCLUDED.expires_at`,
		account.Int64(), c.Code().Reveal(), c.FailedCount(), c.ExpiresAt())
	return err
}

func (r *PostgresVerificationCodeRepository) Delete(ctx context.Context, account domain.ID) (err error) {
	defer derrors.Wrap(&err, "account.PostgresVerificationCodeRepository.Delete")
	_, err = r.db.Q(ctx).Exec(ctx, "DELETE FROM email_verification_codes WHERE user_id = $1", account.Int64())
	return err
}
