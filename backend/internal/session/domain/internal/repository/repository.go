// Package repository defines the session repository (implemented in session/infra). It may import only value and model.
package repository

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

// RefreshSessionRepository: Delete and DeleteByKey store the sessions' events with the deletion, in
// the audit log. If change fails, nothing is deleted.
type RefreshSessionRepository interface {
	Save(ctx context.Context, s *model.RefreshSession) error
	// Exists reports whether the session exists and has not expired.
	Exists(ctx context.Context, id value.RefreshSessionID) (bool, error)
	// Delete returns model.ErrRefreshSessionNotFound without calling change if there is no such session.
	Delete(ctx context.Context, id value.RefreshSessionID, change func(context.Context, *model.RefreshSession) error) error
	// DeleteByKey deletes the account's sessions with the key, whatever their audience, calling
	// change for each of them.
	DeleteByKey(ctx context.Context, account value.AccountID, key value.SessionKey, change func(context.Context, *model.RefreshSession) error) error
	// DeleteAll deletes every session of the account, whatever its audience, and returns how many it deleted.
	DeleteAll(ctx context.Context, account value.AccountID) (int64, error)
}

// SignInRepository stores the sign-ins (ADR-027 §1). Their changes are not in the audit log:
// signing in and out are recorded by the account and session use cases (auth:sign_in, auth:sign_out).
type SignInRepository interface {
	Create(ctx context.Context, s *model.SignIn) error
	// UpdateByKey calls change with the sign-in of the key, letting no other request change it in
	// between, and stores it. No sign-in with the key is model.ErrSignInNotFound, without calling
	// change. If change fails, nothing is stored.
	UpdateByKey(ctx context.Context, key value.SignInKeyHash, change func(context.Context, *model.SignIn) error) error
	// Update is UpdateByKey for the sign-in with the ID.
	Update(ctx context.Context, id value.SignInID, change func(context.Context, *model.SignIn) error) error
	// Find returns nil if there is no such sign-in.
	Find(ctx context.Context, id value.SignInID) (*model.SignIn, error)
	// EndAll ends every sign-in of the account and returns how many it ended.
	EndAll(ctx context.Context, account value.AccountID) (int64, error)
}

// AuthorizationRequestRepository stores the authorization requests and their codes (ADR-010 §2). Their
// changes are not in the audit log: the token endpoint records the tokens a code is traded for.
type AuthorizationRequestRepository interface {
	Create(ctx context.Context, r *model.AuthorizationRequest) error
	// Find: no such request is model.ErrAuthorizationRequestNotFound.
	Find(ctx context.Context, id value.AuthorizationRequestID) (*model.AuthorizationRequest, error)
	// Update calls change with the request, letting no other request change it in between, and
	// stores it. No such request is model.ErrAuthorizationRequestNotFound, without calling change.
	// If change fails, nothing is stored.
	Update(ctx context.Context, id value.AuthorizationRequestID, change func(context.Context, *model.AuthorizationRequest) error) error
	// UpdateByCode is Update for the request that issued the code. No such code is
	// model.ErrAuthorizationCodeInvalid, without calling change.
	UpdateByCode(ctx context.Context, code value.AuthorizationCodeHash, change func(context.Context, *model.AuthorizationRequest) error) error
	// DeleteExpiredBefore deletes the requests that expired before t and returns how many it deleted.
	DeleteExpiredBefore(ctx context.Context, t time.Time) (int64, error)
}

// RefreshTokenRepository stores the refresh tokens (ADR-027 §7): each grant with every token it ever
// had, so that an old one is recognised when it comes back. Their changes are not in the audit log:
// the token endpoint records what it issues and refuses.
type RefreshTokenRepository interface {
	Create(ctx context.Context, t *model.RefreshToken) error
	// Find returns nil if there is no such refresh token.
	Find(ctx context.Context, id value.RefreshTokenID) (*model.RefreshToken, error)
	// UpdateByHash calls change with the grant that had the token, letting no other request change it
	// in between, and stores it. A token never issued is model.ErrRefreshTokenInvalid, without calling
	// change. If change fails, nothing is stored.
	UpdateByHash(ctx context.Context, token value.RefreshTokenHash, change func(context.Context, *model.RefreshToken) error) error
	// StopAllOf stops every refresh token of the sign-in.
	StopAllOf(ctx context.Context, signIn value.SignInID, now time.Time) error
	// ListUnstopped returns the person's refresh tokens that were not stopped; their sign-in may have
	// ended since, or the token gone unused too long (RefreshToken.IsUsable).
	ListUnstopped(ctx context.Context, account value.AccountID) ([]*model.RefreshToken, error)
	// StopAllForApp stops every refresh token the app has of the person, and returns how many.
	StopAllForApp(ctx context.Context, client value.ClientID, account value.AccountID, now time.Time) (int64, error)
	// StopAllOfClient stops every refresh token the app has, whoever it is of.
	StopAllOfClient(ctx context.Context, client value.ClientID, now time.Time) error
	// StopIssuedFor stops the refresh token issued for the request's code.
	StopIssuedFor(ctx context.Context, request value.AuthorizationRequestID, now time.Time) error
	// DeleteOfSignInsBefore deletes the refresh tokens, but offline ones, of the sign-ins made before
	// t, and every token they had.
	DeleteOfSignInsBefore(ctx context.Context, t time.Time) (int64, error)
	// DeleteOfflineUnusedSince deletes the offline refresh tokens last used before t, and every token
	// they had.
	DeleteOfflineUnusedSince(ctx context.Context, t time.Time) (int64, error)
}

// IssuedAccessTokenRepository: the token endpoint records in the audit log what it issues.
type IssuedAccessTokenRepository interface {
	Create(ctx context.Context, t *model.IssuedAccessToken) error
	// Find returns nil for a token not issued with a refresh token, or deleted since.
	Find(ctx context.Context, id value.TokenID) (*model.IssuedAccessToken, error)
	// DeleteExpiredBefore deletes the tokens that expired before t and returns how many it deleted.
	DeleteExpiredBefore(ctx context.Context, t time.Time) (int64, error)
}

// TemporaryTokenRepository keeps what the temporary tokens allow (ADR-015), which the tokens do not say.
type TemporaryTokenRepository interface {
	Create(ctx context.Context, t *model.TemporaryToken) error
	// Find returns nil for a token that is not a temporary one, or was deleted since.
	Find(ctx context.Context, id value.TokenID) (*model.TemporaryToken, error)
	DeleteExpiredBefore(ctx context.Context, t time.Time) error
}

// NewKeyPair makes a key pair for the ring being changed. The private half never leaves infra.
type NewKeyPair func() (value.KeyID, value.SigningPublicKey, error)

// SigningKeyRepository stores the keys of standard-format tokens: the public halves and schedules,
// and, in infra alone, the private halves.
type SigningKeyRepository interface {
	// LoadKeyRing returns every key of purpose; an empty ring if there is none.
	LoadKeyRing(ctx context.Context, purpose value.KeyPurpose) (*model.KeyRing, error)
	// Update calls change with the latest ring of purpose, letting no other server change it in
	// between, and stores the ring and its events (in the audit log). A key pair made with
	// newKeyPair must be added to the ring. Then it discards the private halves that the keys no
	// longer need at now. If change fails, nothing is stored.
	Update(ctx context.Context, purpose value.KeyPurpose, now time.Time, change func(ctx context.Context, ring *model.KeyRing, newKeyPair NewKeyPair) error) error
}
