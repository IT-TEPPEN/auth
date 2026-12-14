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
	LegacyAccessTokenCodecPort   = port.LegacyAccessTokenCodecPort
	LegacyRefreshTokenCodecPort  = port.LegacyRefreshTokenCodecPort
	LegacyJWKSPort               = port.LegacyJWKSPort
	JWK                          = port.JWK
	StandardAccessTokenCodecPort = port.StandardAccessTokenCodecPort
	SubjectReaderPort            = port.SubjectReaderPort
	SessionRow                   = port.SessionRow
	SessionListingPort           = port.SessionListingPort
	SystemUserDirectoryPort      = port.SystemUserDirectoryPort
)

// Use cases of the tokens and refresh sessions

type (
	TokenIssuerDeps = usecase.TokenIssuerDeps
	Principal       = usecase.Principal
	Tokens          = usecase.Tokens
	SessionView     = usecase.SessionView
	SystemTokens    = usecase.SystemTokens

	IssueTokensUsecase = usecase.IssueTokensUsecase
	IssueTokensDeps    = usecase.IssueTokensDeps
	IssueTokensInput   = usecase.IssueTokensInput
	IssueTokensOutput  = usecase.IssueTokensOutput

	AuthenticateUsecase = usecase.AuthenticateUsecase
	AuthenticateDeps    = usecase.AuthenticateDeps
	AuthenticateInput   = usecase.AuthenticateInput
	AuthenticateOutput  = usecase.AuthenticateOutput

	RefreshTokensUsecase = usecase.RefreshTokensUsecase
	RefreshTokensDeps    = usecase.RefreshTokensDeps
	RefreshTokensInput   = usecase.RefreshTokensInput
	RefreshTokensOutput  = usecase.RefreshTokensOutput

	SignOutUsecase = usecase.SignOutUsecase
	SignOutDeps    = usecase.SignOutDeps
	SignOutInput   = usecase.SignOutInput

	RevokeAllSessionsUsecase = usecase.RevokeAllSessionsUsecase
	RevokeAllSessionsDeps    = usecase.RevokeAllSessionsDeps
	RevokeAllSessionsInput   = usecase.RevokeAllSessionsInput
	RevokeAllSessionsOutput  = usecase.RevokeAllSessionsOutput

	GetLegacyJWKSUsecase = usecase.GetLegacyJWKSUsecase
	GetLegacyJWKSDeps    = usecase.GetLegacyJWKSDeps
	GetLegacyJWKSOutput  = usecase.GetLegacyJWKSOutput

	IssueApplicationTokensUsecase = usecase.IssueApplicationTokensUsecase
	IssueApplicationTokensDeps    = usecase.IssueApplicationTokensDeps
	IssueApplicationTokensInput   = usecase.IssueApplicationTokensInput
	IssueApplicationTokensOutput  = usecase.IssueApplicationTokensOutput

	RefreshApplicationTokensUsecase = usecase.RefreshApplicationTokensUsecase
	RefreshApplicationTokensDeps    = usecase.RefreshApplicationTokensDeps
	RefreshApplicationTokensInput   = usecase.RefreshApplicationTokensInput
	RefreshApplicationTokensOutput  = usecase.RefreshApplicationTokensOutput

	ListApplicationSessionsUsecase = usecase.ListApplicationSessionsUsecase
	ListApplicationSessionsDeps    = usecase.ListApplicationSessionsDeps
	ListApplicationSessionsInput   = usecase.ListApplicationSessionsInput
	ListApplicationSessionsOutput  = usecase.ListApplicationSessionsOutput

	RemoveMySessionUsecase = usecase.RemoveMySessionUsecase
	RemoveMySessionDeps    = usecase.RemoveMySessionDeps
	RemoveMySessionInput   = usecase.RemoveMySessionInput

	IssueSystemUserTokensUsecase = usecase.IssueSystemUserTokensUsecase
	IssueSystemUserTokensDeps    = usecase.IssueSystemUserTokensDeps
	IssueSystemUserTokensInput   = usecase.IssueSystemUserTokensInput
	IssueSystemUserTokensOutput  = usecase.IssueSystemUserTokensOutput

	RefreshSystemUserTokensUsecase = usecase.RefreshSystemUserTokensUsecase
	RefreshSystemUserTokensDeps    = usecase.RefreshSystemUserTokensDeps
	RefreshSystemUserTokensInput   = usecase.RefreshSystemUserTokensInput
	RefreshSystemUserTokensOutput  = usecase.RefreshSystemUserTokensOutput

	IssueTemporaryTokenUsecase = usecase.IssueTemporaryTokenUsecase
	IssueTemporaryTokenDeps    = usecase.IssueTemporaryTokenDeps
	IssueTemporaryTokenInput   = usecase.IssueTemporaryTokenInput
	IssueTemporaryTokenOutput  = usecase.IssueTemporaryTokenOutput
)

func NewIssueTokensUsecase(deps IssueTokensDeps) *IssueTokensUsecase {
	return usecase.NewIssueTokensUsecase(deps)
}

func NewAuthenticateUsecase(deps AuthenticateDeps) *AuthenticateUsecase {
	return usecase.NewAuthenticateUsecase(deps)
}

func NewRefreshTokensUsecase(deps RefreshTokensDeps) *RefreshTokensUsecase {
	return usecase.NewRefreshTokensUsecase(deps)
}

func NewSignOutUsecase(deps SignOutDeps) *SignOutUsecase {
	return usecase.NewSignOutUsecase(deps)
}

func NewRevokeAllSessionsUsecase(deps RevokeAllSessionsDeps) *RevokeAllSessionsUsecase {
	return usecase.NewRevokeAllSessionsUsecase(deps)
}

func NewGetLegacyJWKSUsecase(deps GetLegacyJWKSDeps) *GetLegacyJWKSUsecase {
	return usecase.NewGetLegacyJWKSUsecase(deps)
}

func NewIssueApplicationTokensUsecase(deps IssueApplicationTokensDeps) *IssueApplicationTokensUsecase {
	return usecase.NewIssueApplicationTokensUsecase(deps)
}

func NewRefreshApplicationTokensUsecase(deps RefreshApplicationTokensDeps) *RefreshApplicationTokensUsecase {
	return usecase.NewRefreshApplicationTokensUsecase(deps)
}

func NewListApplicationSessionsUsecase(deps ListApplicationSessionsDeps) *ListApplicationSessionsUsecase {
	return usecase.NewListApplicationSessionsUsecase(deps)
}

func NewRemoveMySessionUsecase(deps RemoveMySessionDeps) *RemoveMySessionUsecase {
	return usecase.NewRemoveMySessionUsecase(deps)
}

func NewIssueSystemUserTokensUsecase(deps IssueSystemUserTokensDeps) *IssueSystemUserTokensUsecase {
	return usecase.NewIssueSystemUserTokensUsecase(deps)
}

func NewRefreshSystemUserTokensUsecase(deps RefreshSystemUserTokensDeps) *RefreshSystemUserTokensUsecase {
	return usecase.NewRefreshSystemUserTokensUsecase(deps)
}

func NewIssueTemporaryTokenUsecase(deps IssueTemporaryTokenDeps) *IssueTemporaryTokenUsecase {
	return usecase.NewIssueTemporaryTokenUsecase(deps)
}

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
	RevokeSigningKeyDeps    = usecase.RevokeSigningKeyDeps
	RevokeSigningKeyInput   = usecase.RevokeSigningKeyInput
	RevokeSigningKeyOutput  = usecase.RevokeSigningKeyOutput

	RotateSigningKeysUsecase = usecase.RotateSigningKeysUsecase
	RotateSigningKeysDeps    = usecase.RotateSigningKeysDeps
	RotateSigningKeysInput   = usecase.RotateSigningKeysInput
	RotateSigningKeysOutput  = usecase.RotateSigningKeysOutput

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
func NewRevokeSigningKeyUsecase(d RevokeSigningKeyDeps) *RevokeSigningKeyUsecase {
	return usecase.NewRevokeSigningKeyUsecase(d)
}
func NewRotateSigningKeysUsecase(d RotateSigningKeysDeps) *RotateSigningKeysUsecase {
	return usecase.NewRotateSigningKeysUsecase(d)
}
func NewGetStandardJWKSUsecase(d GetStandardJWKSDeps) *GetStandardJWKSUsecase {
	return usecase.NewGetStandardJWKSUsecase(d)
}

// Errors

var (
	ErrNotSignedIn            = usecase.ErrNotSignedIn
	ErrInvalidAccessToken     = usecase.ErrInvalidAccessToken
	ErrAccessTokenExpired     = usecase.ErrAccessTokenExpired
	ErrInvalidRefreshToken    = usecase.ErrInvalidRefreshToken
	ErrRefreshSessionNotFound = usecase.ErrRefreshSessionNotFound
	ErrNotInitialized         = usecase.ErrNotInitialized
	ErrNotAllowedListAll      = usecase.ErrNotAllowedListAll

	ErrNotAllowedListSigningKeys   = usecase.ErrNotAllowedListSigningKeys
	ErrNotAllowedRevokeSigningKey  = usecase.ErrNotAllowedRevokeSigningKey
	ErrNotAllowedRotateSigningKeys = usecase.ErrNotAllowedRotateSigningKeys

	ErrInvalidAccessKey          = usecase.ErrInvalidAccessKey
	ErrSystemUserNotFound        = usecase.ErrSystemUserNotFound
	ErrInvalidSystemRefreshToken = usecase.ErrInvalidSystemRefreshToken
	ErrSystemRefreshTokenExpired = usecase.ErrSystemRefreshTokenExpired
)

func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }
