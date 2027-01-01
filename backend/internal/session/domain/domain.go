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

	SignInID      = value.SignInID
	SignInKeyHash = value.SignInKeyHash
	SignInMethod  = value.SignInMethod

	AuthorizationRequestID = value.AuthorizationRequestID
	AuthorizationCodeHash  = value.AuthorizationCodeHash
	RedirectURI            = value.RedirectURI
	State                  = value.State
	Nonce                  = value.Nonce
	CodeChallenge          = value.CodeChallenge
	CodeVerifier           = value.CodeVerifier
)

var (
	ErrInvalidApplicationAudience = value.ErrInvalidApplicationAudience
	PasswordSignIn                = value.PasswordSignIn

	ErrInvalidRedirectURI = value.ErrInvalidRedirectURI
	ErrInvalidState       = value.ErrInvalidState
	ErrInvalidNonce       = value.ErrInvalidNonce
	ErrPKCERequired       = value.ErrPKCERequired
)

func NewApplicationAllowlist(hosts []string) ApplicationAllowlist {
	return value.NewApplicationAllowlist(hosts)
}

func NewAccountID(v int64) (AccountID, error) { return value.NewAccountID(v) }

func NewSessionKey(s string) (SessionKey, error) { return value.NewSessionKey(s) }

func NewAudience(s string) (Audience, error) { return value.NewAudience(s) }

func DefaultAudience() Audience { return value.DefaultAudience() }

func NewApplicationAudience(s string) (Audience, error) { return value.NewApplicationAudience(s) }

func NewSignInID(s string) (SignInID, error) { return value.NewSignInID(s) }

// NewSignInKeyHash takes the SHA-256 hex of a sign-in cookie's value.
func NewSignInKeyHash(s string) (SignInKeyHash, error) { return value.NewSignInKeyHash(s) }

func ParseSignInMethod(s string) (SignInMethod, error) { return value.ParseSignInMethod(s) }

func NewAuthorizationRequestID(s string) (AuthorizationRequestID, error) {
	return value.NewAuthorizationRequestID(s)
}

// NewAuthorizationCodeHash takes the SHA-256 hex of an authorization code.
func NewAuthorizationCodeHash(s string) (AuthorizationCodeHash, error) {
	return value.NewAuthorizationCodeHash(s)
}

func NewRedirectURI(s string) (RedirectURI, error) { return value.NewRedirectURI(s) }

func NewState(s string) (State, error) { return value.NewState(s) }

func NewNonce(s string) (Nonce, error) { return value.NewNonce(s) }

func NewCodeChallenge(challenge, method string) (CodeChallenge, error) {
	return value.NewCodeChallenge(challenge, method)
}

func NewRefreshSessionID(account AccountID, key SessionKey, audience Audience) (RefreshSessionID, error) {
	return value.NewRefreshSessionID(account, key, audience)
}

// Entities (internal/model)

type (
	RefreshSession = model.RefreshSession
	SignIn         = model.SignIn
	SignInSnapshot = model.SignInSnapshot

	AuthorizationRequest         = model.AuthorizationRequest
	AuthorizationRequestValues   = model.AuthorizationRequestValues
	AuthorizationRequestSnapshot = model.AuthorizationRequestSnapshot

	RefreshToken              = model.RefreshToken
	RefreshTokenSnapshot      = model.RefreshTokenSnapshot
	IssuedAccessToken         = model.IssuedAccessToken
	IssuedAccessTokenSnapshot = model.IssuedAccessTokenSnapshot
	TemporaryToken            = model.TemporaryToken

	Event                 = model.Event
	SignedOut             = model.SignedOut
	RefreshSessionRemoved = model.RefreshSessionRemoved
	SigningKeyCreated     = model.SigningKeyCreated
	SigningKeyRevoked     = model.SigningKeyRevoked
	SigningKeysRotated    = model.SigningKeysRotated
)

const (
	MaxSignInLifetime = model.MaxSignInLifetime

	OfflineRefreshTokenIdle = model.OfflineRefreshTokenIdle
)

var (
	ErrRefreshSessionNotFound = model.ErrRefreshSessionNotFound
	ErrSignInNotFound         = model.ErrSignInNotFound

	ErrAuthorizationRequestNotFound = model.ErrAuthorizationRequestNotFound
	ErrOpenIDScopeRequired          = model.ErrOpenIDScopeRequired
	ErrAuthorizationCodeInvalid     = model.ErrAuthorizationCodeInvalid
	ErrAuthorizationCodeReused      = model.ErrAuthorizationCodeReused
	ErrRefreshTokenInvalid          = model.ErrRefreshTokenInvalid
	ErrRefreshTokenReused           = model.ErrRefreshTokenReused
	ErrAPINotGranted                = model.ErrAPINotGranted
)

func NewCodeVerifier(s string) (CodeVerifier, error) { return value.NewCodeVerifier(s) }

func NewSignIn(id SignInID, account AccountID, keyHash SignInKeyHash, method SignInMethod, now time.Time) (*SignIn, error) {
	return model.NewSignIn(id, account, keyHash, method, now)
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreSignIn(s SignInSnapshot) *SignIn { return model.RestoreSignIn(s) }

func NewAuthorizationRequest(id AuthorizationRequestID, values AuthorizationRequestValues, now time.Time) (*AuthorizationRequest, error) {
	return model.NewAuthorizationRequest(id, values, now)
}

func NewRefreshToken(id RefreshTokenID, grant AuthorizationGrant, request AuthorizationRequestID, token RefreshTokenHash, now time.Time) (*RefreshToken, error) {
	return model.NewRefreshToken(id, grant, request, token, now)
}

func NewIssuedAccessToken(token StandardAccessToken, refreshToken RefreshTokenID, grant AuthorizationGrant) (*IssuedAccessToken, error) {
	return model.NewIssuedAccessToken(token, refreshToken, grant)
}

func NewTemporaryToken(id TokenID, app ClientID, systemUser TokenSubject, details AuthorizationDetails,
	lifetime AccessTokenLifetime, now time.Time) (*TemporaryToken, error) {
	return model.NewTemporaryToken(id, app, systemUser, details, lifetime, now)
}

func RestoreTemporaryToken(accessToken StandardAccessToken, details AuthorizationDetails) *TemporaryToken {
	return model.RestoreTemporaryToken(accessToken, details)
}

func RestoreIssuedAccessToken(s IssuedAccessTokenSnapshot) *IssuedAccessToken {
	return model.RestoreIssuedAccessToken(s)
}

func RestoreRefreshToken(s RefreshTokenSnapshot) *RefreshToken { return model.RestoreRefreshToken(s) }

func RestoreAuthorizationRequest(s AuthorizationRequestSnapshot) *AuthorizationRequest {
	return model.RestoreAuthorizationRequest(s)
}

func NewRefreshSession(id RefreshSessionID, expiresAt time.Time) (*RefreshSession, error) {
	return model.NewRefreshSession(id, expiresAt)
}

func NewHandoffSession(id RefreshSessionID, now time.Time) (*RefreshSession, error) {
	return model.NewHandoffSession(id, now)
}

// Token claims and verification errors (internal/claims)

var (
	ErrTokenMissing     = claims.ErrTokenMissing
	ErrTokenInvalid     = claims.ErrTokenInvalid
	ErrTokenExpired     = claims.ErrTokenExpired
	ErrTokenAudience    = claims.ErrTokenAudience
	ErrNotStandardToken = claims.ErrNotStandardToken
)

type WrongAudienceError = claims.WrongAudienceError

func AccessClaims(s Subject, audience Audience) map[string]any {
	return claims.AccessClaims(s, audience)
}

func IsUserAccessClaims(c map[string]any) bool { return claims.IsUserAccess(c) }

// SupportedScopes and SupportedClaims are what the OIDC routes release (ADR-028).
func SupportedScopes() []string { return claims.SupportedScopes() }

func SupportedClaims() []string { return claims.SupportedClaims() }

func RefreshClaims(s *RefreshSession) map[string]any { return claims.RefreshClaims(s) }

func ParseRefreshClaims(c map[string]any, audience Audience) (RefreshSessionID, bool) {
	return claims.ParseRefreshClaims(c, audience)
}

func Int64Claim(c map[string]any, name string) (int64, bool) { return claims.Int64Claim(c, name) }

// Standard-format access tokens (ADR-020 §3, internal/value)

type (
	ClientID                  = value.ClientID
	ResourceAudience          = value.ResourceAudience
	Scope                     = value.Scope
	ScopeSet                  = value.ScopeSet
	APIID                     = value.APIID
	APIScopes                 = value.APIScopes
	TokenSubject              = value.TokenSubject
	ActorChain                = value.ActorChain
	TokenID                   = value.TokenID
	AccessTokenLifetime       = value.AccessTokenLifetime
	StandardAccessToken       = value.StandardAccessToken
	StandardAccessTokenClaims = value.StandardAccessTokenClaims
	AuthorizationDetails      = value.AuthorizationDetails
	IDToken                   = value.IDToken
	IDTokenHint               = value.IDTokenHint
	AuthorizationGrant        = value.AuthorizationGrant
	RefreshTokenID            = value.RefreshTokenID
	RefreshTokenHash          = value.RefreshTokenHash
	AuthorizationGrantValues  = value.AuthorizationGrantValues
	UserTokens                = value.UserTokens
	UserTokenSettings         = value.UserTokenSettings
)

var (
	ErrAccountDeactivated = value.ErrAccountDeactivated
	ErrScopeNotGranted    = value.ErrScopeNotGranted
)

func NewAPIID(s string) (APIID, error) { return value.NewAPIID(s) }

func NewAPIScopes(byAPI map[APIID]ScopeSet) APIScopes { return value.NewAPIScopes(byAPI) }

func NewRefreshTokenID(s string) (RefreshTokenID, error) { return value.NewRefreshTokenID(s) }

func NewRefreshTokenHash(s string) (RefreshTokenHash, error) { return value.NewRefreshTokenHash(s) }

func NewAuthorizationGrant(in AuthorizationGrantValues) (AuthorizationGrant, error) {
	return value.NewAuthorizationGrant(in)
}

func NewUserTokens(grant AuthorizationGrant, person Subject, settings UserTokenSettings, id TokenID, now time.Time) (UserTokens, error) {
	return value.NewUserTokens(grant, person, settings, id, now)
}

// UserInfoClaims are what userinfo answers for the person to a token with scopes (ADR-028 §2).
func UserInfoClaims(person Subject, scopes ScopeSet) map[string]any {
	return claims.UserInfo(person, scopes)
}

// IDTokenClaims are the ID token's claims but iss (ADR-028 §1).
func IDTokenClaims(t IDToken) map[string]any { return claims.IDToken(t) }

const MaxAccessTokenLifetime = value.MaxAccessTokenLifetime

var (
	ErrInvalidClientID            = value.ErrInvalidClientID
	ErrInvalidScope               = value.ErrInvalidScope
	ErrInvalidTokenID             = value.ErrInvalidTokenID
	ErrInvalidTokenSubject        = value.ErrInvalidTokenSubject
	ErrInvalidAccessTokenLifetime = value.ErrInvalidAccessTokenLifetime
	ErrInvalidStandardAccessToken = value.ErrInvalidStandardAccessToken
	ErrInvalidActorChain          = value.ErrInvalidActorChain
	ErrTooManyActors              = value.ErrTooManyActors

	ErrInvalidAuthorizationDetails = value.ErrInvalidAuthorizationDetails
)

func NewClientID(s string) (ClientID, error) { return value.NewClientID(s) }

func NewActorChain(clients ...ClientID) (ActorChain, error) { return value.NewActorChain(clients...) }

func NewResourceAudience(s string) (ResourceAudience, error) { return value.NewResourceAudience(s) }

func ParseAuthorizationDetails(api ResourceAudience, raw string) (AuthorizationDetails, error) {
	return value.ParseAuthorizationDetails(api, raw)
}

func NewScope(s string) (Scope, error) { return value.NewScope(s) }

func NewScopeSet(scopes ...Scope) (ScopeSet, error) { return value.NewScopeSet(scopes...) }

func ParseScopeSet(claim string) (ScopeSet, error) { return value.ParseScopeSet(claim) }

var OpenID = value.OpenID

func NewIDTokenHint(person AccountID, client ClientID) (IDTokenHint, error) {
	return value.NewIDTokenHint(person, client)
}

func UserSubject(id AccountID) (TokenSubject, error) { return value.UserSubject(id) }

func SystemUserSubject(id string) (TokenSubject, error) { return value.SystemUserSubject(id) }

func ParseTokenSubject(sub string) (TokenSubject, error) { return value.ParseTokenSubject(sub) }

func NewTokenID(s string) (TokenID, error) { return value.NewTokenID(s) }

func NewAccessTokenLifetime(d time.Duration) (AccessTokenLifetime, error) {
	return value.NewAccessTokenLifetime(d)
}

func NewStandardAccessToken(in StandardAccessTokenClaims) (StandardAccessToken, error) {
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
	KeySigningPeriod = value.KeySigningPeriod
)

var (
	StandardAccessTokenKeys = value.StandardAccessTokenKeys

	ErrInvalidPublicKey  = value.ErrInvalidPublicKey
	ErrUnknownSigningKey = model.ErrUnknownSigningKey
	ErrKeyNotRevocable   = model.ErrKeyNotRevocable
	ErrNoNextKey         = model.ErrNoNextKey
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

func RestoreKeyRing(purpose KeyPurpose, keys []SigningKey) (*KeyRing, error) {
	return model.RestoreKeyRing(purpose, keys)
}

// Repositories (internal/repository)

type (
	RefreshSessionRepository = repository.RefreshSessionRepository
	SignInRepository         = repository.SignInRepository

	AuthorizationRequestRepository = repository.AuthorizationRequestRepository
	RefreshTokenRepository         = repository.RefreshTokenRepository
	IssuedAccessTokenRepository    = repository.IssuedAccessTokenRepository
	TemporaryTokenRepository       = repository.TemporaryTokenRepository
	SigningKeyRepository           = repository.SigningKeyRepository
	NewKeyPair                     = repository.NewKeyPair
)
