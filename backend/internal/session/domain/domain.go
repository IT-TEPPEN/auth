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

	ApplicationAllowlist = value.ApplicationAllowlist

	SystemUserID         = value.SystemUserID
	SystemSubject        = value.SystemSubject
	TemporaryTokenSecret = value.TemporaryTokenSecret
	TemporaryTokenHash   = value.TemporaryTokenHash
)

const TemporaryTokenSecretRandomLength = value.TemporaryTokenSecretRandomLength

var (
	ErrInvalidAccountID           = value.ErrInvalidAccountID
	ErrInvalidSessionKey          = value.ErrInvalidSessionKey
	ErrInvalidAudience            = value.ErrInvalidAudience
	ErrInvalidRefreshSessionID    = value.ErrInvalidRefreshSessionID
	ErrInvalidApplicationAudience = value.ErrInvalidApplicationAudience

	ErrInvalidSystemUserID         = value.ErrInvalidSystemUserID
	ErrInvalidTemporaryTokenSecret = value.ErrInvalidTemporaryTokenSecret
)

func NewApplicationAllowlist(hosts []string) ApplicationAllowlist {
	return value.NewApplicationAllowlist(hosts)
}

func NewSystemUserID(s string) (SystemUserID, error) { return value.NewSystemUserID(s) }

func NewTemporaryTokenSecret(random string) (TemporaryTokenSecret, error) {
	return value.NewTemporaryTokenSecret(random)
}

func NewAccountID(v int64) (AccountID, error) { return value.NewAccountID(v) }

func NewSessionKey(s string) (SessionKey, error) { return value.NewSessionKey(s) }

func NewAudience(s string) (Audience, error) { return value.NewAudience(s) }

func DefaultAudience() Audience { return value.DefaultAudience() }

func NewApplicationAudience(s string) (Audience, error) { return value.NewApplicationAudience(s) }

func NewRefreshSessionID(account AccountID, key SessionKey, audience Audience) (RefreshSessionID, error) {
	return value.NewRefreshSessionID(account, key, audience)
}

// Entities (internal/model)

type (
	RefreshSession = model.RefreshSession
	TemporaryToken = model.TemporaryToken
)

const TemporaryTokenLifetime = model.TemporaryTokenLifetime

func NewTemporaryToken(secret TemporaryTokenSecret, systemUser SystemUserID, now time.Time) (TemporaryToken, error) {
	return model.NewTemporaryToken(secret, systemUser, now)
}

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

func IsUserAccessClaims(c map[string]any) bool { return claims.IsUserAccess(c) }

func RefreshClaims(s RefreshSession) map[string]any { return claims.RefreshClaims(s) }

func ParseRefreshClaims(c map[string]any, audience Audience) (RefreshSessionID, bool) {
	return claims.ParseRefreshClaims(c, audience)
}

var (
	ErrSystemUserUnavailable = claims.ErrSystemUserUnavailable
	ErrNoApplication         = claims.ErrNoApplication
)

func SystemAccessClaims(s SystemSubject) (map[string]any, error) { return claims.SystemAccessClaims(s) }

func SystemRefreshClaims(s SystemSubject) (map[string]any, error) {
	return claims.SystemRefreshClaims(s)
}

func ParseSystemRefreshClaims(c map[string]any) (SystemUserID, bool) {
	return claims.ParseSystemRefreshClaims(c)
}

func Int64Claim(c map[string]any, name string) (int64, bool) { return claims.Int64Claim(c, name) }

// Standard-format access tokens (ADR-020 §3)

type (
	StandardAccessInput = claims.StandardAccessInput
	StandardAccess      = claims.StandardAccess
)

var ErrInvalidStandardAccess = claims.ErrInvalidStandardAccess

func StandardAccessClaims(in StandardAccessInput) (map[string]any, error) {
	return claims.StandardAccessClaims(in)
}

func ParseStandardAccessClaims(c map[string]any) (StandardAccess, bool) {
	return claims.ParseStandardAccessClaims(c)
}

// Repositories (internal/repository)

type (
	Repository               = repository.Repository
	TemporaryTokenRepository = repository.TemporaryTokenRepository
)
