// Package httpapi is the public entry point of the session context's HTTP layer.
package httpapi

import (
	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/session/httpapi/internal/handler"
	"github.com/IT-TEPPEN/auth/internal/session/httpapi/internal/oidcserver"
)

// Handler also provides RequireSignIn, RequireAccessToken and StartSession to other contexts.
type (
	Handler  = handler.Handler
	Usecases = handler.Usecases
)

func NewHandler(usecases Usecases) *Handler { return handler.NewHandler(usecases) }

type (
	SigningKeysHandler  = handler.SigningKeysHandler
	SigningKeysUsecases = handler.SigningKeysUsecases
)

// requireSignIn is Handler.RequireSignIn.
type (
	AuthorizationRequestsHandler  = handler.AuthorizationRequestsHandler
	AuthorizationRequestsUsecases = handler.AuthorizationRequestsUsecases
	AuthorizedAppsHandler         = handler.AuthorizedAppsHandler
	AuthorizedAppsUsecases        = handler.AuthorizedAppsUsecases
)

func NewAuthorizedAppsHandler(usecases AuthorizedAppsUsecases, requireSignIn gin.HandlerFunc) *AuthorizedAppsHandler {
	return handler.NewAuthorizedAppsHandler(usecases, requireSignIn)
}

func NewAuthorizationRequestsHandler(usecases AuthorizationRequestsUsecases, requireSignIn gin.HandlerFunc) *AuthorizationRequestsHandler {
	return handler.NewAuthorizationRequestsHandler(usecases, requireSignIn)
}

func NewSigningKeysHandler(usecases SigningKeysUsecases, requireSignIn gin.HandlerFunc) *SigningKeysHandler {
	return handler.NewSigningKeysHandler(usecases, requireSignIn)
}

type (
	BearerGuard         = handler.BearerGuard
	BearerGuardUsecases = handler.BearerGuardUsecases
)

func NewBearerGuard(usecases BearerGuardUsecases) *BearerGuard {
	return handler.NewBearerGuard(usecases)
}

func LetThrough(c *gin.Context) { handler.LetThrough(c) }

type (
	OIDCServer   = oidcserver.Server
	OIDCUsecases = oidcserver.Usecases
)

// issuer is ISSUER_URL, already checked.
func NewOIDCServer(usecases OIDCUsecases, issuer string, allowHTTP bool) *OIDCServer {
	return oidcserver.New(usecases, issuer, allowHTTP, handler.SignInCookie)
}
