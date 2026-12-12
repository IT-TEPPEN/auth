package main

import (
	"github.com/IT-TEPPEN/auth/internal/platform/config"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
	sessionhttp "github.com/IT-TEPPEN/auth/internal/session/httpapi"
	sessioninfra "github.com/IT-TEPPEN/auth/internal/session/infra"
)

// sessionPorts are what the session use cases read from the other contexts and the infrastructure.
type sessionPorts struct {
	refreshSessions *sessioninfra.PostgresRefreshSessionRepository
	temporaryTokens *sessioninfra.TemporaryTokens
	accessKeys      *sessioninfra.Keys
	refreshKeys     *sessioninfra.Keys
	subjects        sessionapp.SubjectReaderPort
	systemUsers     sessionapp.SystemUserDirectoryPort
}

func newSessionHTTPUsecases(tc config.TokenConfig, p sessionPorts) sessionhttp.Usecases {
	accessTokens := sessioninfra.NewManager(p.accessKeys, tc.Issuer, tc.AccessTokenLifetime)
	refreshTokens := sessioninfra.NewManager(p.refreshKeys, tc.Issuer, tc.RefreshTokenLifetime)
	issuer := sessionapp.TokenIssuerDeps{
		SubjectReaderPort:           p.subjects,
		LegacyAccessTokenCodecPort:  accessTokens,
		LegacyRefreshTokenCodecPort: refreshTokens,
		RefreshSessionRepository:    p.refreshSessions,
	}
	return sessionhttp.Usecases{
		IssueTokensUsecase: sessionapp.NewIssueTokensUsecase(sessionapp.IssueTokensDeps{TokenIssuerDeps: issuer}),
		AuthenticateUsecase: sessionapp.NewAuthenticateUsecase(sessionapp.AuthenticateDeps{
			LegacyAccessTokenCodecPort: accessTokens,
		}),
		RefreshTokensUsecase: sessionapp.NewRefreshTokensUsecase(sessionapp.RefreshTokensDeps{TokenIssuerDeps: issuer}),
		SignOutUsecase: sessionapp.NewSignOutUsecase(sessionapp.SignOutDeps{
			LegacyRefreshTokenCodecPort: refreshTokens, RefreshSessionRepository: p.refreshSessions,
		}),
		GetLegacyJWKSUsecase: sessionapp.NewGetLegacyJWKSUsecase(sessionapp.GetLegacyJWKSDeps{LegacyJWKSPort: p.accessKeys}),
		IssueApplicationTokensUsecase: sessionapp.NewIssueApplicationTokensUsecase(sessionapp.IssueApplicationTokensDeps{
			TokenIssuerDeps: issuer, ApplicationAllowlist: sessiondomain.NewApplicationAllowlist(tc.AllowedApplicationHosts),
		}),
		RefreshApplicationTokensUsecase: sessionapp.NewRefreshApplicationTokensUsecase(sessionapp.RefreshApplicationTokensDeps{
			TokenIssuerDeps: issuer,
		}),
		ListApplicationSessionsUsecase: sessionapp.NewListApplicationSessionsUsecase(sessionapp.ListApplicationSessionsDeps{
			SessionListingPort: p.refreshSessions, SubjectReaderPort: p.subjects,
		}),
		RemoveMySessionUsecase: sessionapp.NewRemoveMySessionUsecase(sessionapp.RemoveMySessionDeps{
			RefreshSessionRepository: p.refreshSessions,
		}),
		IssueSystemUserTokensUsecase: sessionapp.NewIssueSystemUserTokensUsecase(sessionapp.IssueSystemUserTokensDeps{
			SystemUserDirectoryPort: p.systemUsers, LegacyAccessTokenCodecPort: accessTokens, LegacyRefreshTokenCodecPort: refreshTokens,
		}),
		RefreshSystemUserTokensUsecase: sessionapp.NewRefreshSystemUserTokensUsecase(sessionapp.RefreshSystemUserTokensDeps{
			SystemUserDirectoryPort: p.systemUsers, LegacyAccessTokenCodecPort: accessTokens, LegacyRefreshTokenCodecPort: refreshTokens,
		}),
		IssueTemporaryTokenUsecase: sessionapp.NewIssueTemporaryTokenUsecase(sessionapp.IssueTemporaryTokenDeps{
			SystemUserDirectoryPort: p.systemUsers, TemporaryTokenRepository: p.temporaryTokens,
		}),
	}
}
