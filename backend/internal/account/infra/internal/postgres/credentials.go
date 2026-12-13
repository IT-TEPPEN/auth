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

// saveVerificationCode replaces the account's code.
func saveVerificationCode(ctx context.Context, db *database.DB, account domain.ID, c domain.VerificationCode) error {
	_, err := db.Q(ctx).Exec(ctx,
		`INSERT INTO email_verification_codes (user_id, code, failed_count, expires_at) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id) DO UPDATE SET code = EXCLUDED.code, failed_count = EXCLUDED.failed_count,
		        expires_at = EXCLUDED.expires_at`,
		account.Int64(), c.Code().Reveal(), c.FailedCount(), c.ExpiresAt())
	return err
}

// deleteLinksAndCode removes what a deleted account no longer holds.
func deleteLinksAndCode(ctx context.Context, db *database.DB, account domain.ID) error {
	if _, err := db.Q(ctx).Exec(ctx, "DELETE FROM password_tokens WHERE user_id = $1", account.Int64()); err != nil {
		return err
	}
	_, err := db.Q(ctx).Exec(ctx, "DELETE FROM email_verification_codes WHERE user_id = $1", account.Int64())
	return err
}
