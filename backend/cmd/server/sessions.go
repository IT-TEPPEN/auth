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
	signIns         *sessioninfra.PostgresSignInRepository
	accessKeys      *sessioninfra.Keys
	refreshKeys     *sessioninfra.Keys
	subjects        sessionapp.SubjectReaderPort
}

// requireSignIns is OIDC_ENABLED (ADR-027 §3).
func newSessionHTTPUsecases(tc config.TokenConfig, requireSignIns bool, p sessionPorts) sessionhttp.Usecases {
	accessTokens := sessioninfra.NewManager(p.accessKeys, tc.Issuer, tc.AccessTokenLifetime)
	refreshTokens := sessioninfra.NewManager(p.refreshKeys, tc.Issuer, tc.RefreshTokenLifetime)
	issuer := sessionapp.TokenIssuerDeps{
		SubjectReaderPort:           p.subjects,
		LegacyAccessTokenCodecPort:  accessTokens,
		LegacyRefreshTokenCodecPort: refreshTokens,
		RefreshSessionRepository:    p.refreshSessions,
		SignInRepository:            p.signIns,
		RequireSignIns:              requireSignIns,
	}
	return sessionhttp.Usecases{
		StartSignInUsecase: sessionapp.NewStartSignInUsecase(sessionapp.StartSignInDeps{TokenIssuerDeps: issuer}),
		IssueTokensUsecase: sessionapp.NewIssueTokensUsecase(sessionapp.IssueTokensDeps{TokenIssuerDeps: issuer}),
		AuthenticateUsecase: sessionapp.NewAuthenticateUsecase(sessionapp.AuthenticateDeps{
			LegacyAccessTokenCodecPort: accessTokens,
		}),
		RefreshTokensUsecase: sessionapp.NewRefreshTokensUsecase(sessionapp.RefreshTokensDeps{TokenIssuerDeps: issuer}),
		SignOutUsecase: sessionapp.NewSignOutUsecase(sessionapp.SignOutDeps{
			LegacyRefreshTokenCodecPort: refreshTokens, RefreshSessionRepository: p.refreshSessions, SignInRepository: p.signIns,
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
	}
}
