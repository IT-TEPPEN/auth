// Package domain is the public entry point of the session context's domain layer.
package domain

import (
	"crypto/rsa"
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

	Event                 = model.Event
	SignedOut             = model.SignedOut
	RefreshSessionRemoved = model.RefreshSessionRemoved
	SigningKeyCreated     = model.SigningKeyCreated
	SigningKeyRevoked     = model.SigningKeyRevoked
	SigningKeysRotated    = model.SigningKeysRotated
)

const TemporaryTokenLifetime = model.TemporaryTokenLifetime

func NewTemporaryToken(secret TemporaryTokenSecret, systemUser SystemUserID, now time.Time) (TemporaryToken, error) {
	return model.NewTemporaryToken(secret, systemUser, now)
}

const HandoffLifetime = model.HandoffLifetime

var (
	ErrHandoffForDefaultAudience = model.ErrHandoffForDefaultAudience
	ErrRefreshSessionNotFound    = model.ErrRefreshSessionNotFound
)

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

// SupportedScopes and SupportedClaims are what the OIDC routes release (ADR-028).
func SupportedScopes() []string { return claims.SupportedScopes() }

func SupportedClaims() []string { return claims.SupportedClaims() }

func RefreshClaims(s RefreshSession) map[string]any { return claims.RefreshClaims(s) }

func ParseRefreshClaims(c map[string]any, audience Audience) (RefreshSessionID, bool) {
	return claims.ParseRefreshClaims(c, audience)
}

var (
	ErrSystemUserUnavailable = claims.ErrSystemUserUnavailable
	ErrNoApplication         = claims.ErrNoApplication
)

func SystemUserAvailable(s SystemSubject) error { return claims.SystemUserAvailable(s) }

func SystemAccessClaims(s SystemSubject) (map[string]any, error) { return claims.SystemAccessClaims(s) }

func SystemRefreshClaims(s SystemSubject) (map[string]any, error) {
	return claims.SystemRefreshClaims(s)
}

func ParseSystemRefreshClaims(c map[string]any) (SystemUserID, bool) {
	return claims.ParseSystemRefreshClaims(c)
}

func Int64Claim(c map[string]any, name string) (int64, bool) { return claims.Int64Claim(c, name) }

// Standard-format access tokens (ADR-020 §3, internal/value)

type (
	ClientID                 = value.ClientID
	ResourceAudience         = value.ResourceAudience
	Scope                    = value.Scope
	ScopeSet                 = value.ScopeSet
	TokenSubject             = value.TokenSubject
	TokenID                  = value.TokenID
	AccessTokenLifetime      = value.AccessTokenLifetime
	StandardAccessToken      = value.StandardAccessToken
	StandardAccessTokenInput = value.StandardAccessTokenInput
)

const MaxAccessTokenLifetime = value.MaxAccessTokenLifetime

var (
	ErrInvalidClientID            = value.ErrInvalidClientID
	ErrInvalidResourceAudience    = value.ErrInvalidResourceAudience
	ErrInvalidScope               = value.ErrInvalidScope
	ErrInvalidTokenID             = value.ErrInvalidTokenID
	ErrInvalidTokenSubject        = value.ErrInvalidTokenSubject
	ErrInvalidAccessTokenLifetime = value.ErrInvalidAccessTokenLifetime
	ErrInvalidStandardAccessToken = value.ErrInvalidStandardAccessToken
)

func NewClientID(s string) (ClientID, error) { return value.NewClientID(s) }

func NewResourceAudience(s string) (ResourceAudience, error) { return value.NewResourceAudience(s) }

func NewScope(s string) (Scope, error) { return value.NewScope(s) }

func NewScopeSet(scopes ...Scope) (ScopeSet, error) { return value.NewScopeSet(scopes...) }

func ParseScopeSet(claim string) (ScopeSet, error) { return value.ParseScopeSet(claim) }

func UserSubject(id AccountID) (TokenSubject, error) { return value.UserSubject(id) }

func ClientSubject(id ClientID) (TokenSubject, error) { return value.ClientSubject(id) }

func ParseTokenSubject(sub string, client ClientID) (TokenSubject, error) {
	return value.ParseTokenSubject(sub, client)
}

func NewTokenID(s string) (TokenID, error) { return value.NewTokenID(s) }

func NewAccessTokenLifetime(d time.Duration) (AccessTokenLifetime, error) {
	return value.NewAccessTokenLifetime(d)
}

func NewStandardAccessToken(in StandardAccessTokenInput) (StandardAccessToken, error) {
	return value.NewStandardAccessToken(in)
}

// Standard-format signing keys (ADR-021 §3, internal/value and internal/model)

type (
	KeyPurpose       = value.KeyPurpose
	KeyID            = value.KeyID
	SigningPublicKey = value.SigningPublicKey
	KeyState         = value.KeyState
	SigningKey       = model.SigningKey
	KeyRing          = model.KeyRing
)

const (
	KeyPublishLead   = value.KeyPublishLead
	KeySigningPeriod = value.KeySigningPeriod
	ClockSkew        = value.ClockSkew
)

var (
	StandardAccessTokenKeys = value.StandardAccessTokenKeys

	KeyNext       = value.KeyNext
	KeySigning    = value.KeySigning
	KeyVerifyOnly = value.KeyVerifyOnly
	KeyRetired    = value.KeyRetired
	KeyRevoked    = value.KeyRevoked

	ErrInvalidKeyPurpose = value.ErrInvalidKeyPurpose
	ErrInvalidKeyID      = value.ErrInvalidKeyID
	ErrInvalidPublicKey  = value.ErrInvalidPublicKey
	ErrInvalidSigningKey = model.ErrInvalidSigningKey
	ErrInvalidKeyRing    = model.ErrInvalidKeyRing
	ErrUnknownSigningKey = model.ErrUnknownSigningKey
	ErrKeyNotRevocable   = model.ErrKeyNotRevocable
	ErrNoNextKey         = model.ErrNoNextKey
	ErrKeyRingFull       = model.ErrKeyRingFull
)

func ParseKeyPurpose(s string) (KeyPurpose, error) { return value.ParseKeyPurpose(s) }

func NewKeyID(s string) (KeyID, error) { return value.NewKeyID(s) }

func NewRS256PublicKey(key *rsa.PublicKey) (SigningPublicKey, error) {
	return value.NewRS256PublicKey(key)
}

// RestoreSigningKey and RestoreKeyRing rebuild stored keys; only infra may call them (ADR-007).
func RestoreSigningKey(id KeyID, purpose KeyPurpose, public SigningPublicKey,
	publishedAt, signingFrom, signingUntil, revokedAt time.Time) (SigningKey, error) {
	return model.RestoreSigningKey(id, purpose, public, publishedAt, signingFrom, signingUntil, revokedAt)
}

func RestoreKeyRing(purpose KeyPurpose, keys []SigningKey) (KeyRing, error) {
	return model.RestoreKeyRing(purpose, keys)
}

// Repositories (internal/repository)

type (
	RefreshSessionRepository = repository.RefreshSessionRepository
	TemporaryTokenRepository = repository.TemporaryTokenRepository
	SigningKeyRepository     = repository.SigningKeyRepository
	NewKeyPair               = repository.NewKeyPair
)
