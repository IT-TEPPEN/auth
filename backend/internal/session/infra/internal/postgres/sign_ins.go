package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// PostgresSignInRepository stores the sign-ins in sign_ins.
type PostgresSignInRepository struct {
	db *database.DB
}

var _ domain.SignInRepository = (*PostgresSignInRepository)(nil)

func NewPostgresSignInRepository(db *database.DB) *PostgresSignInRepository {
	return &PostgresSignInRepository{db: db}
}

func (r *PostgresSignInRepository) Create(ctx context.Context, s *domain.SignIn) (err error) {
	defer derrors.Wrap(&err, "session.PostgresSignInRepository.Create")
	_, err = r.db.Q(ctx).Exec(ctx, `
		INSERT INTO sign_ins (id, user_id, key_hash, method, signed_in_at, last_used_at, ended)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		s.ID().String(), s.Account().Int64(), s.KeyHash().String(), s.Method().String(), s.AuthTime(), s.LastUsedAt(), s.IsEnded())
	return err
}

func (r *PostgresSignInRepository) UpdateByKey(ctx context.Context, key domain.SignInKeyHash, change func(*domain.SignIn) error) (err error) {
	defer derrors.Wrap(&err, "session.PostgresSignInRepository.UpdateByKey")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		var (
			id, method         string
			account            int64
			signedIn, lastUsed time.Time
			ended              bool
		)
		err := r.db.Q(ctx).QueryRow(ctx, `
			SELECT id, user_id, method, signed_in_at, last_used_at, ended FROM sign_ins WHERE key_hash = $1 FOR UPDATE`,
			key.String()).Scan(&id, &account, &method, &signedIn, &lastUsed, &ended)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrSignInNotFound
		}
		if err != nil {
			return err
		}
		signInID, err := domain.NewSignInID(id)
		if err != nil {
			return err
		}
		accountID, err := domain.NewAccountID(account)
		if err != nil {
			return err
		}
		m, err := domain.ParseSignInMethod(method)
		if err != nil {
			return err
		}
		signIn := domain.RestoreSignIn(domain.SignInSnapshot{
			ID: signInID, Account: accountID, KeyHash: key, Method: m,
			SignedInAt: signedIn, LastUsedAt: lastUsed, Ended: ended,
		})
		if err := change(signIn); err != nil {
			return err
		}
		_, err = r.db.Q(ctx).Exec(ctx, `UPDATE sign_ins SET last_used_at = $2, ended = $3 WHERE id = $1`,
			id, signIn.LastUsedAt(), signIn.IsEnded())
		return err
	})
}

func (r *PostgresSignInRepository) EndAll(ctx context.Context, account domain.AccountID) (_ int64, err error) {
	defer derrors.Wrap(&err, "session.PostgresSignInRepository.EndAll")
	tag, err := r.db.Q(ctx).Exec(ctx, `UPDATE sign_ins SET ended = true WHERE user_id = $1 AND NOT ended`, account.Int64())
	return tag.RowsAffected(), err
}
