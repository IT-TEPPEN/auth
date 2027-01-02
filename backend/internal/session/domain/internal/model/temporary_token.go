package model

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

// TemporaryToken is an access token that an app, as one of its system users, hands to someone else, who
// may do with it only what its authorization details say (ADR-015). It never changes.
type TemporaryToken struct {
	accessToken          value.StandardAccessToken
	authorizationDetails value.AuthorizationDetails
}

func NewTemporaryToken(id value.TokenID, app value.ClientID, systemUser value.TokenSubject, details value.AuthorizationDetails,
	lifetime value.AccessTokenLifetime, now time.Time) (*TemporaryToken, error) {
	switch {
	case !systemUser.IsSystemUser():
		return nil, value.ErrInvalidTokenSubject
	case details.IsZero():
		return nil, value.ErrInvalidAuthorizationDetails
	}
	// It has no scopes, so that an API that does not ask what it allows refuses it.
	accessToken, err := value.NewStandardAccessToken(value.StandardAccessTokenClaims{
		Subject: systemUser, Client: app, Audience: details.API(), ID: id, IssuedAt: now, Lifetime: lifetime,
	})
	if err != nil {
		return nil, err
	}
	return &TemporaryToken{accessToken: accessToken, authorizationDetails: details}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreTemporaryToken(accessToken value.StandardAccessToken, details value.AuthorizationDetails) *TemporaryToken {
	return &TemporaryToken{accessToken: accessToken, authorizationDetails: details}
}

func (t *TemporaryToken) ID() value.TokenID { return t.accessToken.JWTID() }

// AccessToken is what the token itself says, which is not what it allows.
func (t *TemporaryToken) AccessToken() value.StandardAccessToken { return t.accessToken }

func (t *TemporaryToken) AuthorizationDetails() value.AuthorizationDetails {
	return t.authorizationDetails
}
