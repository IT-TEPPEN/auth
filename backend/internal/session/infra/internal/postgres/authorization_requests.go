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

// PostgresAuthorizationRequestRepository stores the authorization requests in authorization_requests.
type PostgresAuthorizationRequestRepository struct {
	db *database.DB
}

var _ domain.AuthorizationRequestRepository = (*PostgresAuthorizationRequestRepository)(nil)

func NewPostgresAuthorizationRequestRepository(db *database.DB) *PostgresAuthorizationRequestRepository {
	return &PostgresAuthorizationRequestRepository{db: db}
}

func (r *PostgresAuthorizationRequestRepository) Create(ctx context.Context, a *domain.AuthorizationRequest) (err error) {
	defer derrors.Wrap(&err, "session.PostgresAuthorizationRequestRepository.Create")
	signIn, account := codeOwner(a)
	_, err = r.db.Q(ctx).Exec(ctx, `
		INSERT INTO authorization_requests
			(id, client_id, redirect_uri, scopes, state, nonce, code_challenge, signed_in_after, interactive, created_at, expires_at,
			 refused_at, code_hash, sign_in_id, user_id, auth_time, auth_method, code_issued_at, code_used_at, api_scopes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)`,
		a.ID().String(), a.Client().String(), a.RedirectURI().String(), a.Scopes().String(), a.State().String(),
		a.Nonce().String(), a.Challenge().String(), nullTime(a.SignedInAfter()), a.Interactive(), a.CreatedAt(), a.ExpiresAt(),
		nullTime(a.RefusedAt()), nullString(a.CodeHash().String()), signIn, account, nullTime(a.AuthTime()), nullString(a.AuthMethod().String()),
		nullTime(a.CodeIssuedAt()), nullTime(a.CodeUsedAt()), newAPIScopesColumn(a.APIScopes()))
	return err
}

// codeOwner is nil, nil until the code is issued.
func codeOwner(a *domain.AuthorizationRequest) (signIn *string, account *int64) {
	if a.CodeIssuedAt().IsZero() {
		return nil, nil
	}
	s, u := a.SignIn().String(), a.Account().Int64()
	return &s, &u
}

func (r *PostgresAuthorizationRequestRepository) Update(ctx context.Context, id domain.AuthorizationRequestID, change func(context.Context, *domain.AuthorizationRequest) error) (err error) {
	defer derrors.Wrap(&err, "session.PostgresAuthorizationRequestRepository.Update")
	return r.update(ctx, byID(id), change)
}

func (r *PostgresAuthorizationRequestRepository) UpdateByCode(ctx context.Context, code domain.AuthorizationCodeHash, change func(context.Context, *domain.AuthorizationRequest) error) (err error) {
	defer derrors.Wrap(&err, "session.PostgresAuthorizationRequestRepository.UpdateByCode")
	return r.update(ctx, byCode(code), change)
}

func (r *PostgresAuthorizationRequestRepository) update(ctx context.Context, key rowKey, change func(context.Context, *domain.AuthorizationRequest) error) error {
	return r.db.WithinTx(ctx, func(ctx context.Context) error {
		a, err := r.find(ctx, key, ` FOR UPDATE`)
		if err != nil {
			return err
		}
		if err := change(ctx, a); err != nil {
			return err
		}
		signIn, account := codeOwner(a)
		_, err = r.db.Q(ctx).Exec(ctx, `
			UPDATE authorization_requests
			SET refused_at = $2, code_hash = $3, sign_in_id = $4, user_id = $5, auth_time = $6, auth_method = $7,
				code_issued_at = $8, code_used_at = $9
			WHERE id = $1`,
			a.ID().String(), nullTime(a.RefusedAt()), nullString(a.CodeHash().String()), signIn, account, nullTime(a.AuthTime()),
			nullString(a.AuthMethod().String()), nullTime(a.CodeIssuedAt()), nullTime(a.CodeUsedAt()))
		return err
	})
}

// rowKey picks one request by a unique column; notFound is the error when no row has the value.
type rowKey struct {
	column, value string
	notFound      error
}

func byID(id domain.AuthorizationRequestID) rowKey {
	return rowKey{column: "id", value: id.String(), notFound: domain.ErrAuthorizationRequestNotFound}
}

func byCode(code domain.AuthorizationCodeHash) rowKey {
	return rowKey{column: "code_hash", value: code.String(), notFound: domain.ErrAuthorizationCodeInvalid}
}

func (r *PostgresAuthorizationRequestRepository) Find(ctx context.Context, id domain.AuthorizationRequestID) (_ *domain.AuthorizationRequest, err error) {
	defer derrors.Wrap(&err, "session.PostgresAuthorizationRequestRepository.Find")
	return r.find(ctx, byID(id), "")
}

// find reads the request; lock is "" or " FOR UPDATE".
func (r *PostgresAuthorizationRequestRepository) find(ctx context.Context, key rowKey, lock string) (*domain.AuthorizationRequest, error) {
	var (
		rawID, client, redirectURI, scopes, state, nonce, challenge  string
		signedInAfter, refusedAt, authTime, codeIssuedAt, codeUsedAt *time.Time
		interactive                                                  bool
		createdAt                                                    time.Time
		codeHash, signIn, authMethod                                 *string
		account                                                      *int64
		apiScopes                                                    apiScopesColumn
	)
	err := r.db.Q(ctx).QueryRow(ctx, `
		SELECT id, client_id, redirect_uri, scopes, state, nonce, code_challenge, signed_in_after, interactive, created_at,
			refused_at, code_hash, sign_in_id, user_id, auth_time, auth_method, code_issued_at, code_used_at, api_scopes
		FROM authorization_requests WHERE `+key.column+` = $1`+lock, key.value).Scan(
		&rawID, &client, &redirectURI, &scopes, &state, &nonce, &challenge, &signedInAfter, &interactive, &createdAt,
		&refusedAt, &codeHash, &signIn, &account, &authTime, &authMethod, &codeIssuedAt, &codeUsedAt, &apiScopes)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, key.notFound
	}
	if err != nil {
		return nil, err
	}
	s := domain.AuthorizationRequestSnapshot{Interactive: interactive, CreatedAt: createdAt}
	if s.ID, err = domain.NewAuthorizationRequestID(rawID); err != nil {
		return nil, err
	}
	if s.Client, err = domain.NewClientID(client); err != nil {
		return nil, err
	}
	if s.RedirectURI, err = domain.NewRedirectURI(redirectURI); err != nil {
		return nil, err
	}
	if s.Scopes, err = domain.ParseScopeSet(scopes); err != nil {
		return nil, err
	}
	if s.APIScopes, err = apiScopes.scopes(); err != nil {
		return nil, err
	}
	if s.State, err = domain.NewState(state); err != nil {
		return nil, err
	}
	if s.Nonce, err = domain.NewNonce(nonce); err != nil {
		return nil, err
	}
	if challenge != "" { // the app may leave PKCE out (PKCEOptional)
		if s.Challenge, err = domain.NewCodeChallenge(challenge, "S256"); err != nil {
			return nil, err
		}
	}
	if signedInAfter != nil {
		s.SignedInAfter = *signedInAfter
	}
	if refusedAt != nil {
		s.RefusedAt = *refusedAt
	}
	if codeIssuedAt != nil { // with the other columns of the code (checked by the table)
		if s.CodeHash, err = domain.NewAuthorizationCodeHash(*codeHash); err != nil {
			return nil, err
		}
		if s.SignIn, err = domain.NewSignInID(*signIn); err != nil {
			return nil, err
		}
		if s.Account, err = domain.NewAccountID(*account); err != nil {
			return nil, err
		}
		if s.AuthMethod, err = domain.ParseSignInMethod(*authMethod); err != nil {
			return nil, err
		}
		s.AuthTime, s.CodeIssuedAt = *authTime, *codeIssuedAt
	}
	if codeUsedAt != nil {
		s.CodeUsedAt = *codeUsedAt
	}
	return domain.RestoreAuthorizationRequest(s), nil
}

func (r *PostgresAuthorizationRequestRepository) DeleteExpiredBefore(ctx context.Context, t time.Time) (_ int64, err error) {
	defer derrors.Wrap(&err, "session.PostgresAuthorizationRequestRepository.DeleteExpiredBefore")
	tag, err := r.db.Q(ctx).Exec(ctx, `DELETE FROM authorization_requests WHERE expires_at < $1`, t)
	return tag.RowsAffected(), err
}

func nullTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func nullString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
