// Package domain is the public entry point of the grant context's domain layer: what a system lets the
// holder of a token do for it (ADR-015).
package domain

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/grant/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/grant/domain/internal/repository"
	"github.com/IT-TEPPEN/auth/internal/grant/domain/internal/value"
)

// Value objects (internal/value)

type (
	TokenGrantID         = value.TokenGrantID
	AppID                = value.AppID
	SystemUserID         = value.SystemUserID
	APIIdentifier        = value.APIIdentifier
	AuthorizationDetails = value.AuthorizationDetails
	Validity             = value.Validity
)

var ErrInvalidAuthorizationDetails = value.ErrInvalidAuthorizationDetails

func NewTokenGrantID(s string) (TokenGrantID, error) { return value.NewTokenGrantID(s) }

func NewAppID(s string) (AppID, error) { return value.NewAppID(s) }

func NewSystemUserID(s string) (SystemUserID, error) { return value.NewSystemUserID(s) }

func NewAPIIdentifier(s string) (APIIdentifier, error) { return value.NewAPIIdentifier(s) }

func NewAuthorizationDetails(api APIIdentifier, raw string) (AuthorizationDetails, error) {
	return value.NewAuthorizationDetails(api, raw)
}

func NewValidity(from, until time.Time) (Validity, error) { return value.NewValidity(from, until) }

// Entities (internal/model)

type TokenGrant = model.TokenGrant

func NewTokenGrant(id TokenGrantID, app AppID, systemUser SystemUserID, details AuthorizationDetails, validity Validity) (*TokenGrant, error) {
	return model.NewTokenGrant(id, app, systemUser, details, validity)
}

// Repositories (internal/repository)

type TokenGrantRepository = repository.TokenGrantRepository
