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
	AccountID        = value.AccountID
	SessionKey       = value.SessionKey
	Audience         = value.Audience
	RefreshSessionID = value.RefreshSessionID
	Subject          = value.Subject
	SubjectProfile   = value.SubjectProfile
	Organization     = value.Organization
)

var (
	ErrInvalidAccountID           = value.ErrInvalidAccountID
	ErrInvalidSessionKey          = value.ErrInvalidSessionKey
	ErrInvalidAudience            = value.ErrInvalidAudience
	ErrInvalidRefreshSessionID    = value.ErrInvalidRefreshSessionID
	ErrInvalidApplicationAudience = value.ErrInvalidApplicationAudience
)

func NewAccountID(v int64) (AccountID, error) { return value.NewAccountID(v) }

func NewSessionKey(s string) (SessionKey, error) { return value.NewSessionKey(s) }

func NewAudience(s string) (Audience, error) { return value.NewAudience(s) }

func DefaultAudience() Audience { return value.DefaultAudience() }

func NewApplicationAudience(s string) (Audience, error) { return value.NewApplicationAudience(s) }

func NewRefreshSessionID(account AccountID, key SessionKey, audience Audience) (RefreshSessionID, error) {
	return value.NewRefreshSessionID(account, key, audience)
}

// Entities (internal/model)

type RefreshSession = model.RefreshSession

const HandoffLifetime = model.HandoffLifetime

var ErrHandoffForDefaultAudience = model.ErrHandoffForDefaultAudience

func NewRefreshSession(id RefreshSessionID, expiresAt time.Time) (RefreshSession, error) {
	return model.NewRefreshSession(id, expiresAt)
}

func NewHandoffSession(id RefreshSessionID, now time.Time) (RefreshSession, error) {
	return model.NewHandoffSession(id, now)
}

// Token claims and verification errors (internal/claims)

var (
	ErrTokenMissing  = claims.ErrTokenMissing
	ErrTokenInvalid  = claims.ErrTokenInvalid
	ErrTokenExpired  = claims.ErrTokenExpired
	ErrTokenAudience = claims.ErrTokenAudience
)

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
