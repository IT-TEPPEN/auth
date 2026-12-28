package value

import (
	"errors"
	"time"
)

// ErrAccountDeactivated: a deactivated person gets no tokens (ADR-013).
var ErrAccountDeactivated = errors.New("無効になったユーザーです")

// UserTokens are what an app gets for a person it signed in: an access token and an ID token, made
// from the same grant at the same time.
type UserTokens struct {
	access StandardAccessToken
	id     IDToken
}

// UserTokenSettings are the server's: the access token is for the auth app's own API (ADR-026 §6),
// and both tokens live as long as an access token.
type UserTokenSettings struct {
	Audience ResourceAudience
	Lifetime AccessTokenLifetime
}

// NewUserTokens makes the tokens of grant for person, whose current attributes go into the ID token.
// It is ErrAccountDeactivated for a deactivated person, and ErrInvalidIDToken if person is not the
// grant's.
func NewUserTokens(grant AuthorizationGrant, person Subject, settings UserTokenSettings, id TokenID, now time.Time) (UserTokens, error) {
	switch {
	case grant.client.IsZero():
		return UserTokens{}, ErrInvalidAuthorizationGrant
	case person.AccountID != grant.account:
		return UserTokens{}, ErrInvalidIDToken
	case person.Deactivated:
		return UserTokens{}, ErrAccountDeactivated
	}
	subject, err := UserSubject(grant.account)
	if err != nil {
		return UserTokens{}, err
	}
	access, err := NewStandardAccessToken(StandardAccessTokenClaims{
		Subject: subject, Client: grant.client, Audience: settings.Audience, Scopes: grant.scopes,
		ID: id, IssuedAt: now, Lifetime: settings.Lifetime,
	})
	if err != nil {
		return UserTokens{}, err
	}
	return UserTokens{access: access, id: IDToken{
		grant: grant, person: person, issuedAt: access.IssuedAt(), expiresAt: access.ExpiresAt(),
	}}, nil
}

func (t UserTokens) Access() StandardAccessToken { return t.access }
func (t UserTokens) IDToken() IDToken            { return t.id }
