// Package model holds the token grant aggregate. It may import only value.
package model

import "github.com/IT-TEPPEN/auth/internal/grant/domain/internal/value"

// TokenGrant is what an app, as one of its system users, lets the holder of one token do at an API
// (ADR-015 §2). It never changes.
type TokenGrant struct {
	id         value.TokenGrantID
	app        value.AppID
	systemUser value.SystemUserID
	details    value.AuthorizationDetails
	validity   value.Validity
}

func NewTokenGrant(id value.TokenGrantID, app value.AppID, systemUser value.SystemUserID, details value.AuthorizationDetails, validity value.Validity) (*TokenGrant, error) {
	switch {
	case id.IsZero():
		return nil, value.ErrInvalidTokenGrantID
	case app.IsZero():
		return nil, value.ErrInvalidAppID
	case systemUser.IsZero():
		return nil, value.ErrInvalidSystemUserID
	case details.IsZero():
		return nil, value.ErrInvalidAuthorizationDetails
	case validity.IsZero():
		return nil, value.ErrInvalidValidity
	}
	return &TokenGrant{id: id, app: app, systemUser: systemUser, details: details, validity: validity}, nil
}

func (g *TokenGrant) ID() value.TokenGrantID              { return g.id }
func (g *TokenGrant) App() value.AppID                    { return g.app }
func (g *TokenGrant) SystemUser() value.SystemUserID      { return g.systemUser }
func (g *TokenGrant) Details() value.AuthorizationDetails { return g.details }
func (g *TokenGrant) Validity() value.Validity            { return g.validity }
