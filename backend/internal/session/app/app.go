// Package app is the public entry point of the session context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/usecase"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// Ports

type (
	Transactor      = port.Transactor
	Locker          = port.Locker
	AuditLog        = port.AuditLog
	TokenCodec      = port.TokenCodec
	SigningKeyPairs = port.SigningKeyPairs

	StandardAccessTokens = port.StandardAccessTokens
	SubjectReader        = port.SubjectReader
	KeySet               = port.KeySet
	JWK                  = port.JWK
	SessionRow           = port.SessionRow
	SessionListing       = port.SessionListing

	SystemUserDirectory = port.SystemUserDirectory
)

// Use cases

type (
	Service     = usecase.Service
	Deps        = usecase.Deps
	Principal   = usecase.Principal
	Tokens      = usecase.Tokens
	SessionView = usecase.SessionView

	SystemTokens         = usecase.SystemTokens
	IssuedTemporaryToken = usecase.IssuedTemporaryToken
)

// Use cases of the signing keys: one type each (ADR-007).

type (
	KeepSigningKeysUsecase = usecase.KeepSigningKeysUsecase
	KeepSigningKeysDeps    = usecase.KeepSigningKeysDeps
	KeepSigningKeysInput   = usecase.KeepSigningKeysInput
	KeepSigningKeysOutput  = usecase.KeepSigningKeysOutput

	ListSigningKeysUsecase = usecase.ListSigningKeysUsecase
	ListSigningKeysDeps    = usecase.ListSigningKeysDeps
	ListSigningKeysInput   = usecase.ListSigningKeysInput
	ListSigningKeysOutput  = usecase.ListSigningKeysOutput
	ListedSigningKey       = usecase.ListedSigningKey

	RevokeSigningKeyUsecase = usecase.RevokeSigningKeyUsecase
	RevokeSigningKeyInput   = usecase.RevokeSigningKeyInput

	RotateSigningKeysUsecase = usecase.RotateSigningKeysUsecase
	RotateSigningKeysInput   = usecase.RotateSigningKeysInput

	GetStandardJWKSUsecase = usecase.GetStandardJWKSUsecase
	GetStandardJWKSDeps    = usecase.GetStandardJWKSDeps
	GetStandardJWKSOutput  = usecase.GetStandardJWKSOutput
	PublishedKey           = usecase.PublishedKey
)

func NewKeepSigningKeysUsecase(d KeepSigningKeysDeps) *KeepSigningKeysUsecase {
	return usecase.NewKeepSigningKeysUsecase(d)
}
func NewListSigningKeysUsecase(d ListSigningKeysDeps) *ListSigningKeysUsecase {
	return usecase.NewListSigningKeysUsecase(d)
}
func NewRevokeSigningKeyUsecase() *RevokeSigningKeyUsecase {
	return usecase.NewRevokeSigningKeyUsecase()
}
func NewRotateSigningKeysUsecase() *RotateSigningKeysUsecase {
	return usecase.NewRotateSigningKeysUsecase()
}
func NewGetStandardJWKSUsecase(d GetStandardJWKSDeps) *GetStandardJWKSUsecase {
	return usecase.NewGetStandardJWKSUsecase(d)
}

func NewService(d Deps) *Service { return usecase.NewService(d) }

// Errors

var (
	ErrNotSignedIn            = usecase.ErrNotSignedIn
	ErrInvalidAccessToken     = usecase.ErrInvalidAccessToken
	ErrAccessTokenExpired     = usecase.ErrAccessTokenExpired
	ErrInvalidRefreshToken    = usecase.ErrInvalidRefreshToken
	ErrRefreshSessionNotFound = usecase.ErrRefreshSessionNotFound
	ErrNotInitialized         = usecase.ErrNotInitialized
	ErrNotAllowedListAll      = usecase.ErrNotAllowedListAll

	ErrNotAllowedListSigningKeys = usecase.ErrNotAllowedListSigningKeys
	ErrNotImplemented            = usecase.ErrNotImplemented

	ErrInvalidAccessKey          = usecase.ErrInvalidAccessKey
	ErrSystemUserNotFound        = usecase.ErrSystemUserNotFound
	ErrInvalidSystemRefreshToken = usecase.ErrInvalidSystemRefreshToken
	ErrSystemRefreshTokenExpired = usecase.ErrSystemRefreshTokenExpired
)

func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }
