package model

import (
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

var (
	// ErrRefreshTokenInvalid: the token is unknown, stopped, or not the app's.
	ErrRefreshTokenInvalid = errors.New("リフレッシュトークンが正しくないか、止められています")
	// ErrRefreshTokenReused: a token replaced more than RefreshTokenGrace ago came back. It may have
	// been stolen (ADR-027 §7).
	ErrRefreshTokenReused = errors.New("入れ替えたリフレッシュトークンが、もう一度使われました")
)

// OfflineRefreshTokenIdle: an offline refresh token unused this long is taken no more (ADR-027 §6).
// Other refresh tokens last as long as their sign-in.
const OfflineRefreshTokenIdle = 90 * 24 * time.Hour

// RefreshTokenGrace: the token just replaced is still taken this long, so that requests refreshing at
// nearly the same time are not stopped (ADR-027 §7).
const RefreshTokenGrace = 30 * time.Second

// RefreshToken is the refresh token of one grant, replaced at each use (ADR-027 §7). It hangs on the
// sign-in of the grant, which decides how long it lasts.
type RefreshToken struct {
	id        value.RefreshTokenID
	grant     value.AuthorizationGrant
	request   value.AuthorizationRequestID
	current   value.RefreshTokenHash
	previous  value.RefreshTokenHash
	rotatedAt time.Time
	createdAt time.Time
	stoppedAt time.Time
}

// NewRefreshToken is the first token of grant, issued when request's code is traded.
func NewRefreshToken(id value.RefreshTokenID, grant value.AuthorizationGrant, request value.AuthorizationRequestID, token value.RefreshTokenHash, now time.Time) (*RefreshToken, error) {
	switch {
	case id.IsZero():
		return nil, value.ErrInvalidRefreshTokenID
	case grant.Client().IsZero():
		return nil, value.ErrInvalidAuthorizationGrant
	case request.IsZero():
		return nil, value.ErrInvalidAuthorizationRequestID
	case token.IsZero():
		return nil, value.ErrInvalidRefreshTokenHash
	}
	return &RefreshToken{
		id: id, grant: grant.Refreshed(), request: request, current: token, createdAt: now.Truncate(time.Microsecond),
	}, nil
}

type RefreshTokenSnapshot struct {
	ID        value.RefreshTokenID
	Grant     value.AuthorizationGrant
	Request   value.AuthorizationRequestID // zero once the request is deleted
	Current   value.RefreshTokenHash
	Previous  value.RefreshTokenHash
	RotatedAt time.Time
	CreatedAt time.Time
	StoppedAt time.Time
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreRefreshToken(s RefreshTokenSnapshot) *RefreshToken {
	return &RefreshToken{
		id: s.ID, grant: s.Grant, request: s.Request, current: s.Current, previous: s.Previous,
		rotatedAt: s.RotatedAt, createdAt: s.CreatedAt, stoppedAt: s.StoppedAt,
	}
}

func (t *RefreshToken) ID() value.RefreshTokenID              { return t.id }
func (t *RefreshToken) Grant() value.AuthorizationGrant       { return t.grant }
func (t *RefreshToken) Request() value.AuthorizationRequestID { return t.request }
func (t *RefreshToken) Current() value.RefreshTokenHash       { return t.current }
func (t *RefreshToken) Previous() value.RefreshTokenHash      { return t.previous }
func (t *RefreshToken) RotatedAt() time.Time                  { return t.rotatedAt }
func (t *RefreshToken) CreatedAt() time.Time                  { return t.createdAt }
func (t *RefreshToken) StoppedAt() time.Time                  { return t.stoppedAt }

// LastUsedAt is when the token was last replaced, or issued.
func (t *RefreshToken) LastUsedAt() time.Time {
	if t.rotatedAt.IsZero() {
		return t.createdAt
	}
	return t.rotatedAt
}

func (t *RefreshToken) IsStopped() bool { return !t.stoppedAt.IsZero() }

// expired: an offline token went unused too long. The others expire with their sign-in.
func (t *RefreshToken) expired(now time.Time) bool {
	return t.grant.Offline() && !now.Before(t.LastUsedAt().Add(OfflineRefreshTokenIdle))
}

// IsUsable: the app could refresh with the token now, as far as the token and its sign-in go. idle is
// the sign-in's (SignIn.IsValid).
func (t *RefreshToken) IsUsable(signIn *SignIn, now time.Time, idle time.Duration) bool {
	return !t.IsStopped() && !t.expired(now) && signIn.Allows(t.grant, now, idle)
}

// Rotate replaces presented, one of this grant's tokens, with next and returns the grant. The current
// token is taken, and the one it replaced within RefreshTokenGrace. Any older token is
// ErrRefreshTokenReused, and nothing changes: what stops then is the sign-in's (ADR-027 §5).
func (t *RefreshToken) Rotate(client value.ClientID, presented, next value.RefreshTokenHash, now time.Time) (value.AuthorizationGrant, error) {
	switch {
	case t.IsStopped(), client != t.grant.Client(), next.IsZero(), t.expired(now):
		return value.AuthorizationGrant{}, ErrRefreshTokenInvalid
	case presented == t.current,
		presented == t.previous && now.Before(t.rotatedAt.Add(RefreshTokenGrace)):
	default:
		return value.AuthorizationGrant{}, ErrRefreshTokenReused
	}
	t.previous, t.current, t.rotatedAt = t.current, next, now.Truncate(time.Microsecond)
	return t.grant, nil
}
