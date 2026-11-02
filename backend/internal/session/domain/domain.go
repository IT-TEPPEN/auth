// Package domain is the public entry point of the session context's domain layer.
package domain

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/claims"
	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/repository"
	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

// Value objects (internal/value)

type (
	AccountID  = value.AccountID
	SessionKey = value.SessionKey
	Audience   = value.Audience
)

var (
	ErrInvalidAccountID  = value.ErrInvalidAccountID
	ErrInvalidSessionKey = value.ErrInvalidSessionKey
	ErrInvalidAudience   = value.ErrInvalidAudience
)

func NewAccountID(v int64) (AccountID, error) { return value.NewAccountID(v) }

func NewSessionKey(s string) (SessionKey, error) { return value.NewSessionKey(s) }

func NewAudience(s string) (Audience, error) { return value.NewAudience(s) }

func DefaultAudience() Audience { return value.DefaultAudience() }

// Entities (internal/model)

type (
	RefreshSessionID = model.RefreshSessionID
	RefreshSession   = model.RefreshSession
	Subject          = model.Subject
	SubjectProfile   = model.SubjectProfile
	Organization     = model.Organization
)

var (
	ErrTokenMissing  = model.ErrTokenMissing
	ErrTokenInvalid  = model.ErrTokenInvalid
	ErrTokenExpired  = model.ErrTokenExpired
	ErrTokenAudience = model.ErrTokenAudience
)

var ErrInvalidRefreshSessionID = model.ErrInvalidRefreshSessionID

func NewRefreshSessionID(account AccountID, key SessionKey, audience Audience) (RefreshSessionID, error) {
	return model.NewRefreshSessionID(account, key, audience)
}

func NewRefreshSession(id RefreshSessionID, expiresAt time.Time) (RefreshSession, error) {
	return model.NewRefreshSession(id, expiresAt)
}

// Token claims (internal/claims)

func AccessClaims(s Subject, audience Audience) map[string]any {
	return claims.AccessClaims(s, audience)
}

func RefreshClaims(s RefreshSession) map[string]any { return claims.RefreshClaims(s) }

func ParseRefreshClaims(c map[string]any, audience Audience) (RefreshSessionID, bool) {
	return claims.ParseRefreshClaims(c, audience)
}

func Int64Claim(c map[string]any, name string) (int64, bool) { return claims.Int64Claim(c, name) }

// Repositories (internal/repository)

type Repository = repository.Repository
