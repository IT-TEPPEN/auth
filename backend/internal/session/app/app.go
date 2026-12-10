// Package app is the public entry point of the session context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/usecase"
)

// Ports

type (
	Transactor      = port.Transactor
	Locker          = port.Locker
	AuditLog        = port.AuditLog
	TokenCodec      = port.TokenCodec
	SigningKeyPairs = port.SigningKeyPairs
	Signer          = port.Signer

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

	SigningKeys    = usecase.SigningKeys
	SigningKeyDeps = usecase.SigningKeyDeps
	StandardTokens = usecase.StandardTokens
)

const KeyReloadInterval = usecase.KeyReloadInterval

var ErrNoSigningKey = usecase.ErrNoSigningKey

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

	ErrInvalidAccessKey          = usecase.ErrInvalidAccessKey
	ErrSystemUserNotFound        = usecase.ErrSystemUserNotFound
	ErrInvalidSystemRefreshToken = usecase.ErrInvalidSystemRefreshToken
	ErrSystemRefreshTokenExpired = usecase.ErrSystemRefreshTokenExpired
)

func NewSigningKeys(d SigningKeyDeps) *SigningKeys { return usecase.NewSigningKeys(d) }

func NewStandardTokens(keys *SigningKeys, codec StandardAccessTokens) *StandardTokens {
	return usecase.NewStandardTokens(keys, codec)
}
