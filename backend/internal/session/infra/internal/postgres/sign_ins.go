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

func (r *PostgresSignInRepository) UpdateByKey(ctx context.Context, key domain.SignInKeyHash, change func(context.Context, *domain.SignIn) error) (err error) {
	defer derrors.Wrap(&err, "session.PostgresSignInRepository.UpdateByKey")
	return r.update(ctx, "key_hash", key.String(), change)
}

func (r *PostgresSignInRepository) Update(ctx context.Context, id domain.SignInID, change func(context.Context, *domain.SignIn) error) (err error) {
	defer derrors.Wrap(&err, "session.PostgresSignInRepository.Update")
	return r.update(ctx, "id", id.String(), change)
}

func (r *PostgresSignInRepository) update(ctx context.Context, column, value string, change func(context.Context, *domain.SignIn) error) error {
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		signIn, err := r.find(ctx, column, value, " FOR UPDATE")
		if err != nil {
			return err
		}
		if signIn == nil {
			return domain.ErrSignInNotFound
		}
		if err := change(ctx, signIn); err != nil {
			return err
		}
		_, err = r.db.Q(ctx).Exec(ctx, `UPDATE sign_ins SET last_used_at = $2, ended = $3 WHERE id = $1`,
			signIn.ID().String(), signIn.LastUsedAt(), signIn.IsEnded())
		return err
	})
}

func (r *PostgresSignInRepository) Find(ctx context.Context, id domain.SignInID) (_ *domain.SignIn, err error) {
	defer derrors.Wrap(&err, "session.PostgresSignInRepository.Find")
	return r.find(ctx, "id", id.String(), "")
}

// find reads the sign-in whose unique column has the value, or nil; lock is "" or " FOR UPDATE".
func (r *PostgresSignInRepository) find(ctx context.Context, column, value, lock string) (*domain.SignIn, error) {
	var (
		id, keyHash, method string
		account             int64
		signedIn, lastUsed  time.Time
		ended, revoked      bool
	)
	err := r.db.Q(ctx).QueryRow(ctx, `
		SELECT id, key_hash, user_id, method, signed_in_at, last_used_at, ended, revoked FROM sign_ins WHERE `+column+` = $1`+lock,
		value).Scan(&id, &keyHash, &account, &method, &signedIn, &lastUsed, &ended, &revoked)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	signInID, errID := domain.NewSignInID(id)
	key, errKey := domain.NewSignInKeyHash(keyHash)
	accountID, errAccount := domain.NewAccountID(account)
	m, errMethod := domain.ParseSignInMethod(method)
	if err := errors.Join(errID, errKey, errAccount, errMethod); err != nil {
		return nil, err
	}
	return domain.RestoreSignIn(domain.SignInSnapshot{
		ID: signInID, Account: accountID, KeyHash: key, Method: m,
		SignedInAt: signedIn, LastUsedAt: lastUsed, Ended: ended, Revoked: revoked,
	}), nil
}

func (r *PostgresSignInRepository) EndAll(ctx context.Context, account domain.AccountID) (err error) {
	defer derrors.Wrap(&err, "session.PostgresSignInRepository.EndAll")
	_, err = r.db.Q(ctx).Exec(ctx, `UPDATE sign_ins SET ended = true WHERE user_id = $1 AND NOT ended`, account.Int64())
	return err
}

func (r *PostgresSignInRepository) RevokeAll(ctx context.Context, account domain.AccountID) (err error) {
	defer derrors.Wrap(&err, "session.PostgresSignInRepository.RevokeAll")
	_, err = r.db.Q(ctx).Exec(ctx, `UPDATE sign_ins SET ended = true, revoked = true WHERE user_id = $1 AND NOT revoked`, account.Int64())
	return err
}
