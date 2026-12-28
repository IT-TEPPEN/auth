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
	AuditLogPort                 = port.AuditLogPort
	TokenAssertionPort           = port.TokenAssertionPort
	TokenAssertion               = port.TokenAssertion
	APIPort                      = port.APIPort
	SystemUserPort               = port.SystemUserPort
	SystemUser                   = port.SystemUser
	SSOClient                    = port.SSOClient
	ConsentPort                  = port.ConsentPort
	IDTokenSignerPort            = port.IDTokenSignerPort
	IDTokenHintReaderPort        = port.IDTokenHintReaderPort
)

// Use cases of the tokens and refresh sessions

type (
	TokenIssuerDeps = usecase.TokenIssuerDeps
	Principal       = usecase.Principal
	Tokens          = usecase.Tokens
	SessionView     = usecase.SessionView

	StartSignInUsecase = usecase.StartSignInUsecase
	StartSignInDeps    = usecase.StartSignInDeps
	StartSignInInput   = usecase.StartSignInInput
	StartSignInOutput  = usecase.StartSignInOutput

	AuthorizationDeps          = usecase.AuthorizationDeps
	Authorization              = usecase.Authorization
	FindClientUsecase          = usecase.FindClientUsecase
	FindClientInput            = usecase.FindClientInput
	FindClientOutput           = usecase.FindClientOutput
	StartAuthorizationUsecase  = usecase.StartAuthorizationUsecase
	StartAuthorizationInput    = usecase.StartAuthorizationInput
	ResumeAuthorizationUsecase = usecase.ResumeAuthorizationUsecase
	ResumeAuthorizationInput   = usecase.ResumeAuthorizationInput

	GetAuthorizationRequestUsecase = usecase.GetAuthorizationRequestUsecase
	GetAuthorizationRequestInput   = usecase.GetAuthorizationRequestInput
	GetAuthorizationRequestOutput  = usecase.GetAuthorizationRequestOutput
	AllowAuthorizationUsecase      = usecase.AllowAuthorizationUsecase
	AllowAuthorizationInput        = usecase.AllowAuthorizationInput
	RefuseAuthorizationUsecase     = usecase.RefuseAuthorizationUsecase
	RefuseAuthorizationInput       = usecase.RefuseAuthorizationInput

	ExchangeAuthorizationCodeUsecase = usecase.ExchangeAuthorizationCodeUsecase
	ExchangeAuthorizationCodeDeps    = usecase.ExchangeAuthorizationCodeDeps
	ExchangeAuthorizationCodeInput   = usecase.ExchangeAuthorizationCodeInput
	ExchangeAuthorizationCodeOutput  = usecase.ExchangeAuthorizationCodeOutput

	RefreshUserTokensUsecase = usecase.RefreshUserTokensUsecase
	RefreshUserTokensDeps    = usecase.RefreshUserTokensDeps
	RefreshUserTokensInput   = usecase.RefreshUserTokensInput
	RefreshUserTokensOutput  = usecase.RefreshUserTokensOutput

	DeleteEndedRefreshTokensInternalUsecase = usecase.DeleteEndedRefreshTokensInternalUsecase
	DeleteEndedRefreshTokensInternalDeps    = usecase.DeleteEndedRefreshTokensInternalDeps

	DeleteExpiredAuthorizationRequestsInternalUsecase = usecase.DeleteExpiredAuthorizationRequestsInternalUsecase
	DeleteExpiredAuthorizationRequestsInternalDeps    = usecase.DeleteExpiredAuthorizationRequestsInternalDeps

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

	EndSessionUsecase = usecase.EndSessionUsecase
	EndSessionDeps    = usecase.EndSessionDeps
	EndSessionInput   = usecase.EndSessionInput
	EndSessionOutput  = usecase.EndSessionOutput

	RevokeAllSessionsInternalUsecase = usecase.RevokeAllSessionsInternalUsecase
	RevokeAllSessionsInternalDeps    = usecase.RevokeAllSessionsInternalDeps
	RevokeAllSessionsInternalInput   = usecase.RevokeAllSessionsInternalInput
	RevokeAllSessionsInternalOutput  = usecase.RevokeAllSessionsInternalOutput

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
)

func NewFindClientUsecase(deps AuthorizationDeps) *FindClientUsecase {
	return usecase.NewFindClientUsecase(deps)
}

func NewRefreshUserTokensUsecase(deps RefreshUserTokensDeps) *RefreshUserTokensUsecase {
	return usecase.NewRefreshUserTokensUsecase(deps)
}

func NewDeleteEndedRefreshTokensInternalUsecase(deps DeleteEndedRefreshTokensInternalDeps) *DeleteEndedRefreshTokensInternalUsecase {
	return usecase.NewDeleteEndedRefreshTokensInternalUsecase(deps)
}

func NewExchangeAuthorizationCodeUsecase(deps ExchangeAuthorizationCodeDeps) *ExchangeAuthorizationCodeUsecase {
	return usecase.NewExchangeAuthorizationCodeUsecase(deps)
}

func NewStartAuthorizationUsecase(deps AuthorizationDeps) *StartAuthorizationUsecase {
	return usecase.NewStartAuthorizationUsecase(deps)
}

func NewResumeAuthorizationUsecase(deps AuthorizationDeps) *ResumeAuthorizationUsecase {
	return usecase.NewResumeAuthorizationUsecase(deps)
}

func NewGetAuthorizationRequestUsecase(deps AuthorizationDeps) *GetAuthorizationRequestUsecase {
	return usecase.NewGetAuthorizationRequestUsecase(deps)
}

func NewAllowAuthorizationUsecase(deps AuthorizationDeps) *AllowAuthorizationUsecase {
	return usecase.NewAllowAuthorizationUsecase(deps)
}

func NewRefuseAuthorizationUsecase(deps AuthorizationDeps) *RefuseAuthorizationUsecase {
	return usecase.NewRefuseAuthorizationUsecase(deps)
}

func NewDeleteExpiredAuthorizationRequestsInternalUsecase(deps DeleteExpiredAuthorizationRequestsInternalDeps) *DeleteExpiredAuthorizationRequestsInternalUsecase {
	return usecase.NewDeleteExpiredAuthorizationRequestsInternalUsecase(deps)
}

func NewStartSignInUsecase(deps StartSignInDeps) *StartSignInUsecase {
	return usecase.NewStartSignInUsecase(deps)
}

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

func NewEndSessionUsecase(deps EndSessionDeps) *EndSessionUsecase {
	return usecase.NewEndSessionUsecase(deps)
}

func NewRevokeAllSessionsInternalUsecase(deps RevokeAllSessionsInternalDeps) *RevokeAllSessionsInternalUsecase {
	return usecase.NewRevokeAllSessionsInternalUsecase(deps)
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

// Use cases of the standard-format tokens

type (
	IssueSystemUserTokenUsecase = usecase.IssueSystemUserTokenUsecase
	IssueSystemUserTokenDeps    = usecase.IssueSystemUserTokenDeps
	IssueSystemUserTokenInput   = usecase.IssueSystemUserTokenInput
	IssueSystemUserTokenOutput  = usecase.IssueSystemUserTokenOutput
)

func NewIssueSystemUserTokenUsecase(deps IssueSystemUserTokenDeps) *IssueSystemUserTokenUsecase {
	return usecase.NewIssueSystemUserTokenUsecase(deps)
}

// Use cases that let an access token call this app's API

type (
	Operation = usecase.Operation

	AuthenticateSystemUserUsecase = usecase.AuthenticateSystemUserUsecase
	AuthenticateSystemUserDeps    = usecase.AuthenticateSystemUserDeps
	AuthenticateSystemUserInput   = usecase.AuthenticateSystemUserInput
	AuthenticateSystemUserOutput  = usecase.AuthenticateSystemUserOutput

	ReadUserInfoUsecase = usecase.ReadUserInfoUsecase
	ReadUserInfoDeps    = usecase.ReadUserInfoDeps
	ReadUserInfoInput   = usecase.ReadUserInfoInput
	ReadUserInfoOutput  = usecase.ReadUserInfoOutput

	AuthorizeOperationUsecase = usecase.AuthorizeOperationUsecase
	AuthorizeOperationInput   = usecase.AuthorizeOperationInput
)

var (
	ReadUsers         = usecase.ReadUsers
	ReadOrganizations = usecase.ReadOrganizations
	ReadSites         = usecase.ReadSites
	TakeOutSecrets    = usecase.TakeOutSecrets
)

func NewAuthenticateSystemUserUsecase(deps AuthenticateSystemUserDeps) *AuthenticateSystemUserUsecase {
	return usecase.NewAuthenticateSystemUserUsecase(deps)
}

func NewReadUserInfoUsecase(deps ReadUserInfoDeps) *ReadUserInfoUsecase {
	return usecase.NewReadUserInfoUsecase(deps)
}

func NewAuthorizeOperationUsecase() *AuthorizeOperationUsecase {
	return usecase.NewAuthorizeOperationUsecase()
}

// Use cases of the signing keys: one type each (ADR-007).

type (
	KeepSigningKeysInternalUsecase = usecase.KeepSigningKeysInternalUsecase
	KeepSigningKeysInternalDeps    = usecase.KeepSigningKeysInternalDeps
	KeepSigningKeysInternalInput   = usecase.KeepSigningKeysInternalInput
	KeepSigningKeysInternalOutput  = usecase.KeepSigningKeysInternalOutput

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

func NewKeepSigningKeysInternalUsecase(d KeepSigningKeysInternalDeps) *KeepSigningKeysInternalUsecase {
	return usecase.NewKeepSigningKeysInternalUsecase(d)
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
	ErrSignInEnded            = usecase.ErrSignInEnded

	ErrUnknownClient                      = usecase.ErrUnknownClient
	ErrRedirectURINotRegistered           = usecase.ErrRedirectURINotRegistered
	ErrIDTokenHintRequired                = usecase.ErrIDTokenHintRequired
	ErrIDTokenHintInvalid                 = usecase.ErrIDTokenHintInvalid
	ErrPostLogoutRedirectURINotRegistered = usecase.ErrPostLogoutRedirectURINotRegistered
	ErrConsentRequired                    = usecase.ErrConsentRequired
	ErrLoginRequired                      = usecase.ErrLoginRequired
	ErrInvalidPrompt                      = usecase.ErrInvalidPrompt
	ErrAuthorizationRequestNotFound       = usecase.ErrAuthorizationRequestNotFound
	ErrClientNotAuthenticated             = usecase.ErrClientNotAuthenticated
	ErrAuthorizationCodeInvalid           = usecase.ErrAuthorizationCodeInvalid
	ErrAuthorizationCodeReused            = usecase.ErrAuthorizationCodeReused
	ErrRefreshTokenInvalid                = usecase.ErrRefreshTokenInvalid
	ErrRefreshTokenReused                 = usecase.ErrRefreshTokenReused
	ErrScopeNotGranted                    = usecase.ErrScopeNotGranted
	ErrNotInitialized                     = usecase.ErrNotInitialized
	ErrInvalidAssertion                   = usecase.ErrInvalidAssertion
	ErrSystemUserNotUsable                = usecase.ErrSystemUserNotUsable
	ErrUnknownResource                    = usecase.ErrUnknownResource
	ErrScopeNotAssigned                   = usecase.ErrScopeNotAssigned
	ErrNotAllowedListAll                  = usecase.ErrNotAllowedListAll
	ErrNotStandardFormat                  = usecase.ErrNotStandardFormat
	ErrNotAllowedOperation                = usecase.ErrNotAllowedOperation

	ErrNotAllowedListSigningKeys   = usecase.ErrNotAllowedListSigningKeys
	ErrNotAllowedRevokeSigningKey  = usecase.ErrNotAllowedRevokeSigningKey
	ErrNotAllowedRotateSigningKeys = usecase.ErrNotAllowedRotateSigningKeys
)

func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }
