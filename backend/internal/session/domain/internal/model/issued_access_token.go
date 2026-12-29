package model

import (
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

// ErrAPINotGranted: the app did not get the API with the sign-in, or may no longer use it.
var ErrAPINotGranted = errors.New("アプリは、この API を使うことを許されていません")

// IssuedAccessToken is what is kept of an access token an app got for a person. It may be traded for
// tokens of other apps' APIs while the refresh token it came with, or came from, stands (ADR-010 §2.1).
type IssuedAccessToken struct {
	id           value.TokenID
	refreshToken value.RefreshTokenID
	apiScopes    value.APIScopes
	expiresAt    time.Time
}

// NewIssuedAccessToken: grant is what token was made from, whose scopes a refresh may have narrowed.
func NewIssuedAccessToken(token value.StandardAccessToken, refreshToken value.RefreshTokenID, grant value.AuthorizationGrant) (*IssuedAccessToken, error) {
	switch {
	case token.IsZero():
		return nil, value.ErrInvalidStandardAccessToken
	case refreshToken.IsZero():
		return nil, value.ErrInvalidRefreshTokenID
	}
	return &IssuedAccessToken{
		id: token.JWTID(), refreshToken: refreshToken, apiScopes: grant.APIScopes(), expiresAt: token.ExpiresAt(),
	}, nil
}

// Traded is what is kept of token, which an app got for this one. It gives the app no API by itself: the
// app it is sent to has its own (ADR-010 §2.1).
func (t *IssuedAccessToken) Traded(token value.StandardAccessToken) (*IssuedAccessToken, error) {
	if token.IsZero() {
		return nil, value.ErrInvalidStandardAccessToken
	}
	return &IssuedAccessToken{id: token.JWTID(), refreshToken: t.refreshToken, expiresAt: token.ExpiresAt()}, nil
}

type IssuedAccessTokenSnapshot struct {
	ID           value.TokenID
	RefreshToken value.RefreshTokenID
	APIScopes    value.APIScopes
	ExpiresAt    time.Time
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreIssuedAccessToken(s IssuedAccessTokenSnapshot) *IssuedAccessToken {
	return &IssuedAccessToken{id: s.ID, refreshToken: s.RefreshToken, apiScopes: s.APIScopes, expiresAt: s.ExpiresAt}
}

func (t *IssuedAccessToken) ID() value.TokenID                  { return t.id }
func (t *IssuedAccessToken) RefreshToken() value.RefreshTokenID { return t.refreshToken }
func (t *IssuedAccessToken) APIScopes() value.APIScopes         { return t.apiScopes }
func (t *IssuedAccessToken) ExpiresAt() time.Time               { return t.expiresAt }

// ScopesFor are the scopes of a token of api traded for this one: those the person allowed that the
// app may still use (delegated), or the asked ones, which must all be among them.
func (t *IssuedAccessToken) ScopesFor(api value.APIID, asked value.ScopeSet, delegated value.APIScopes) (value.ScopeSet, error) {
	usable := t.apiScopes.Of(api).Intersect(delegated.Of(api))
	switch {
	case usable.IsEmpty():
		return value.ScopeSet{}, ErrAPINotGranted
	case asked.IsEmpty():
		return usable, nil
	case usable.Intersect(asked) != asked:
		return value.ScopeSet{}, value.ErrScopeNotGranted
	}
	return asked, nil
}
