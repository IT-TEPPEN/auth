package model

import (
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

// ErrSignInNotFound: no sign-in has the key, or it has ended or expired.
var ErrSignInNotFound = errors.New("有効なサインインがありません")

// MaxSignInLifetime: a sign-in ends 30 days after the password was entered, however often it is
// used (ADR-027 §2).
const MaxSignInLifetime = 30 * 24 * time.Hour

// SignIn is one sign-in to this application (ADR-027 §1). It decides whether the user is still
// signed in: it ends when it has not been used for the idle limit (REFRESH_TOKEN_LIMIT), at
// MaxSignInLifetime, or when it is ended. One that is revoked has ended too, and no longer allows even
// its offline grants.
type SignIn struct {
	id         value.SignInID
	account    value.AccountID
	keyHash    value.SignInKeyHash
	method     value.SignInMethod
	signedInAt time.Time
	lastUsedAt time.Time
	ended      bool
	revoked    bool
}

func NewSignIn(id value.SignInID, account value.AccountID, keyHash value.SignInKeyHash, method value.SignInMethod, now time.Time) (*SignIn, error) {
	switch {
	case id.IsZero():
		return nil, value.ErrInvalidSignInID
	case account.IsZero():
		return nil, value.ErrInvalidAccountID
	case keyHash.String() == "":
		return nil, value.ErrInvalidSignInKeyHash
	case method.String() == "":
		return nil, value.ErrUnknownSignInMethod
	}
	now = now.Truncate(time.Microsecond) // what the database keeps
	return &SignIn{id: id, account: account, keyHash: keyHash, method: method, signedInAt: now, lastUsedAt: now}, nil
}

type SignInSnapshot struct {
	ID         value.SignInID
	Account    value.AccountID
	KeyHash    value.SignInKeyHash
	Method     value.SignInMethod
	SignedInAt time.Time
	LastUsedAt time.Time
	Ended      bool
	Revoked    bool
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreSignIn(s SignInSnapshot) *SignIn {
	return &SignIn{
		id: s.ID, account: s.Account, keyHash: s.KeyHash, method: s.Method,
		signedInAt: s.SignedInAt, lastUsedAt: s.LastUsedAt, ended: s.Ended, revoked: s.Revoked,
	}
}

func (s *SignIn) ID() value.SignInID { return s.id }

func (s *SignIn) Account() value.AccountID { return s.account }

func (s *SignIn) KeyHash() value.SignInKeyHash { return s.keyHash }

func (s *SignIn) Method() value.SignInMethod { return s.method }

// AuthTime is when the user entered the password: the ID token's auth_time, and what max_age is
// measured from.
func (s *SignIn) AuthTime() time.Time { return s.signedInAt }

func (s *SignIn) LastUsedAt() time.Time { return s.lastUsedAt }

func (s *SignIn) IsEnded() bool { return s.ended }

// IsValid: not ended, used within idle, and younger than MaxSignInLifetime.
func (s *SignIn) IsValid(now time.Time, idle time.Duration) bool {
	return !s.ended && now.Before(s.lastUsedAt.Add(idle)) && now.Before(s.signedInAt.Add(MaxSignInLifetime))
}

// Allows: tokens of grant may be issued now. The grant must come from this sign-in, which must be
// valid, or, if the grant is offline, only not revoked (ADR-027 §5).
func (s *SignIn) Allows(grant value.AuthorizationGrant, now time.Time, idle time.Duration) bool {
	return grant.SignIn() == s.id && grant.Account() == s.account && !s.revoked && (grant.Offline() || s.IsValid(now, idle))
}

// Refresh: a refresh token of grant is used. It keeps the sign-in going for another idle period,
// unless the grant is offline: the person is away. A grant the sign-in does not allow is
// ErrSignInNotFound.
func (s *SignIn) Refresh(grant value.AuthorizationGrant, now time.Time, idle time.Duration) error {
	switch {
	case !s.Allows(grant, now, idle):
		return ErrSignInNotFound
	case grant.Offline():
		return nil
	}
	return s.Use(now, idle)
}

// Use keeps a valid sign-in going for another idle period; one that is no longer valid is
// ErrSignInNotFound, and the user signs in again.
func (s *SignIn) Use(now time.Time, idle time.Duration) error {
	if !s.IsValid(now, idle) {
		return ErrSignInNotFound
	}
	s.lastUsedAt = now.Truncate(time.Microsecond)
	return nil
}

// End stops the sign-in: signing out of this application's screen, or of an application.
func (s *SignIn) End() { s.ended = true }
