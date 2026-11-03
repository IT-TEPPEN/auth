// Package app is the public entry point of the session context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/usecase"
)

// Ports

type (
	TokenCodec     = port.TokenCodec
	SubjectReader  = port.SubjectReader
	KeySet         = port.KeySet
	JWK            = port.JWK
	SessionRow     = port.SessionRow
	SessionListing = port.SessionListing
)

// Use cases

type (
	Service     = usecase.Service
	Deps        = usecase.Deps
	Principal   = usecase.Principal
	Tokens      = usecase.Tokens
	Actor       = usecase.Actor
	SessionView = usecase.SessionView
)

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
)
