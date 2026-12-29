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

// PostgresRefreshTokenRepository stores the refresh tokens in refresh_tokens, and every token they
// had in refresh_token_hashes.
type PostgresRefreshTokenRepository struct {
	db *database.DB
}

var _ domain.RefreshTokenRepository = (*PostgresRefreshTokenRepository)(nil)

func NewPostgresRefreshTokenRepository(db *database.DB) *PostgresRefreshTokenRepository {
	return &PostgresRefreshTokenRepository{db: db}
}

func (r *PostgresRefreshTokenRepository) Create(ctx context.Context, t *domain.RefreshToken) (err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshTokenRepository.Create")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		g := t.Grant()
		_, err := r.db.Q(ctx).Exec(ctx, `
			INSERT INTO refresh_tokens (id, sign_in_id, client_id, user_id, authorization_request_id, scopes, offline, auth_time,
				auth_method, current_hash, previous_hash, rotated_at, created_at, stopped_at, api_scopes)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
			t.ID().String(), g.SignIn().String(), g.Client().String(), g.Account().Int64(), nullString(t.Request().String()),
			g.Scopes().String(), g.Offline(), g.AuthTime(), g.Method().String(), t.Current().String(), nullString(t.Previous().String()),
			nullTime(t.RotatedAt()), t.CreatedAt(), nullTime(t.StoppedAt()), newAPIScopesColumn(g.APIScopes()))
		if err != nil {
			return err
		}
		return r.addHash(ctx, t)
	})
}

func (r *PostgresRefreshTokenRepository) Find(ctx context.Context, id domain.RefreshTokenID) (_ *domain.RefreshToken, err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshTokenRepository.Find")
	t, err := scanRefreshToken(r.db.Q(ctx).QueryRow(ctx, `SELECT `+refreshTokenColumns+` FROM refresh_tokens t WHERE t.id = $1`, id.String()))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return t, err
}

func (r *PostgresRefreshTokenRepository) UpdateByHash(ctx context.Context, token domain.RefreshTokenHash, change func(context.Context, *domain.RefreshToken) error) (err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshTokenRepository.UpdateByHash")
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		t, err := r.findByHash(ctx, token)
		if err != nil {
			return err
		}
		if err := change(ctx, t); err != nil {
			return err
		}
		_, err = r.db.Q(ctx).Exec(ctx, `
			UPDATE refresh_tokens SET current_hash = $2, previous_hash = $3, rotated_at = $4, stopped_at = $5 WHERE id = $1`,
			t.ID().String(), t.Current().String(), nullString(t.Previous().String()), nullTime(t.RotatedAt()), nullTime(t.StoppedAt()))
		if err != nil {
			return err
		}
		return r.addHash(ctx, t)
	})
}

// addHash keeps the current token among the grant's tokens.
func (r *PostgresRefreshTokenRepository) addHash(ctx context.Context, t *domain.RefreshToken) error {
	_, err := r.db.Q(ctx).Exec(ctx, `
		INSERT INTO refresh_token_hashes (hash, refresh_token_id) VALUES ($1, $2) ON CONFLICT (hash) DO NOTHING`,
		t.Current().String(), t.ID().String())
	return err
}

const refreshTokenColumns = `t.id, t.sign_in_id, t.client_id, t.user_id, t.authorization_request_id, t.scopes, t.auth_time, t.auth_method,
	t.current_hash, t.previous_hash, t.rotated_at, t.created_at, t.stopped_at, t.api_scopes`

// findByHash reads, and locks, the grant that had the token.
func (r *PostgresRefreshTokenRepository) findByHash(ctx context.Context, token domain.RefreshTokenHash) (*domain.RefreshToken, error) {
	t, err := scanRefreshToken(r.db.Q(ctx).QueryRow(ctx, `
		SELECT `+refreshTokenColumns+`
		FROM refresh_token_hashes h JOIN refresh_tokens t ON t.id = h.refresh_token_id
		WHERE h.hash = $1 FOR UPDATE OF t`, token.String()))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrRefreshTokenInvalid
	}
	return t, err
}

func (r *PostgresRefreshTokenRepository) ListUnstopped(ctx context.Context, account domain.AccountID) (_ []*domain.RefreshToken, err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshTokenRepository.ListUnstopped")
	rows, err := r.db.Q(ctx).Query(ctx, `
		SELECT `+refreshTokenColumns+` FROM refresh_tokens t WHERE t.user_id = $1 AND t.stopped_at IS NULL`, account.Int64())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*domain.RefreshToken, error) { return scanRefreshToken(row) })
}

// scanRefreshToken reads refreshTokenColumns.
func scanRefreshToken(row pgx.Row) (*domain.RefreshToken, error) {
	var (
		id, signIn, client, scopes, method, current string
		request, previous                           *string
		account                                     int64
		authTime, createdAt                         time.Time
		rotatedAt, stoppedAt                        *time.Time
		rawAPIScopes                                apiScopesColumn
	)
	err := row.Scan(&id, &signIn, &client, &account, &request, &scopes, &authTime, &method, &current, &previous, &rotatedAt, &createdAt, &stoppedAt, &rawAPIScopes)
	if err != nil {
		return nil, err
	}
	var s domain.RefreshTokenSnapshot
	signInID, errSignIn := domain.NewSignInID(signIn)
	clientID, errClient := domain.NewClientID(client)
	accountID, errAccount := domain.NewAccountID(account)
	scopeSet, errScopes := domain.ParseScopeSet(scopes)
	apiScopes, errAPIScopes := rawAPIScopes.scopes()
	m, errMethod := domain.ParseSignInMethod(method)
	var errID, errCurrent error
	s.ID, errID = domain.NewRefreshTokenID(id)
	s.Current, errCurrent = domain.NewRefreshTokenHash(current)
	if err := errors.Join(errSignIn, errClient, errAccount, errScopes, errAPIScopes, errMethod, errID, errCurrent); err != nil {
		return nil, err
	}
	if s.Grant, err = domain.NewAuthorizationGrant(domain.AuthorizationGrantValues{
		Client: clientID, Account: accountID, SignIn: signInID, Scopes: scopeSet, APIScopes: apiScopes, AuthTime: authTime, Method: m,
	}); err != nil {
		return nil, err
	}
	if request != nil {
		if s.Request, err = domain.NewAuthorizationRequestID(*request); err != nil {
			return nil, err
		}
	}
	if previous != nil { // with rotated_at (checked by the table)
		if s.Previous, err = domain.NewRefreshTokenHash(*previous); err != nil {
			return nil, err
		}
		s.RotatedAt = *rotatedAt
	}
	if stoppedAt != nil {
		s.StoppedAt = *stoppedAt
	}
	s.CreatedAt = createdAt
	return domain.RestoreRefreshToken(s), nil
}

func (r *PostgresRefreshTokenRepository) StopAllForApp(ctx context.Context, client domain.ClientID, account domain.AccountID, now time.Time) (_ int64, err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshTokenRepository.StopAllForApp")
	tag, err := r.db.Q(ctx).Exec(ctx, `UPDATE refresh_tokens SET stopped_at = $3 WHERE client_id = $1 AND user_id = $2 AND stopped_at IS NULL`,
		client.String(), account.Int64(), now.Truncate(time.Microsecond))
	return tag.RowsAffected(), err
}

func (r *PostgresRefreshTokenRepository) StopAllOfClient(ctx context.Context, client domain.ClientID, now time.Time) (err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshTokenRepository.StopAllOfClient")
	_, err = r.db.Q(ctx).Exec(ctx, `UPDATE refresh_tokens SET stopped_at = $2 WHERE client_id = $1 AND stopped_at IS NULL`,
		client.String(), now.Truncate(time.Microsecond))
	return err
}

func (r *PostgresRefreshTokenRepository) StopAllOf(ctx context.Context, signIn domain.SignInID, now time.Time) (err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshTokenRepository.StopAllOf")
	_, err = r.db.Q(ctx).Exec(ctx, `UPDATE refresh_tokens SET stopped_at = $2 WHERE sign_in_id = $1 AND stopped_at IS NULL`,
		signIn.String(), now.Truncate(time.Microsecond))
	return err
}

func (r *PostgresRefreshTokenRepository) StopIssuedFor(ctx context.Context, request domain.AuthorizationRequestID, now time.Time) (err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshTokenRepository.StopIssuedFor")
	_, err = r.db.Q(ctx).Exec(ctx, `UPDATE refresh_tokens SET stopped_at = $2 WHERE authorization_request_id = $1 AND stopped_at IS NULL`,
		request.String(), now.Truncate(time.Microsecond))
	return err
}

func (r *PostgresRefreshTokenRepository) DeleteOfSignInsBefore(ctx context.Context, t time.Time) (_ int64, err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshTokenRepository.DeleteOfSignInsBefore")
	tag, err := r.db.Q(ctx).Exec(ctx, `
		DELETE FROM refresh_tokens t USING sign_ins s WHERE s.id = t.sign_in_id AND NOT t.offline AND s.signed_in_at < $1`, t)
	return tag.RowsAffected(), err
}

func (r *PostgresRefreshTokenRepository) DeleteOfflineUnusedSince(ctx context.Context, t time.Time) (_ int64, err error) {
	defer derrors.Wrap(&err, "session.PostgresRefreshTokenRepository.DeleteOfflineUnusedSince")
	tag, err := r.db.Q(ctx).Exec(ctx, `
		DELETE FROM refresh_tokens WHERE offline AND coalesce(rotated_at, created_at) < $1`, t)
	return tag.RowsAffected(), err
}
