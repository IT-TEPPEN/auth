package handler

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/httpapi/internal/errmap"
)

type BearerGuardUsecases struct {
	AuthenticateSystemUserUsecase *app.AuthenticateSystemUserUsecase
	AuthorizeOperationUsecase     *app.AuthorizeOperationUsecase
}

// BearerGuard lets a system user call this app's API with its standard-format access token.
type BearerGuard struct {
	usecases BearerGuardUsecases
}

func NewBearerGuard(usecases BearerGuardUsecases) *BearerGuard {
	return &BearerGuard{usecases: usecases}
}

// LetThrough leaves a request without an access token unauthenticated. The sign-in cookie, sent by
// the screens, is not checked but noted, so that the request log tells who still calls with nothing.
func LetThrough(c *gin.Context) { noteCookie(c) }

// Allow decides by the standard-format access token in the Authorization header. A request that
// carries none, whatever else the header holds, goes to otherwise.
func (g *BearerGuard) Allow(operation app.Operation, otherwise gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		caller, err := g.usecases.AuthenticateSystemUserUsecase.Run(c, app.AuthenticateSystemUserInput{AccessToken: bearerCredentials(c)})
		if errors.Is(err, app.ErrNotStandardFormat) {
			otherwise(c)
			return
		}
		httpx.SetCredentials(c, httpx.BearerCredentials)
		if err == nil {
			err = g.authorize(c, caller, operation)
		}
		if err != nil {
			errmap.WriteBearer(c, err, operation)
		}
	}
}

// Require takes only the standard-format access token, for an API that the screens do not call.
func (g *BearerGuard) Require(operation app.Operation) gin.HandlerFunc {
	return g.Allow(operation, func(c *gin.Context) { errmap.WriteBearer(c, app.ErrNotStandardFormat, operation) })
}

// authorize sets the principal first: a refusal is recorded as the system user's.
func (g *BearerGuard) authorize(c *gin.Context, caller app.AuthenticateSystemUserOutput, operation app.Operation) error {
	who, err := principal.SystemUser(caller.SystemUserID)
	if err != nil {
		return err
	}
	httpx.SetPrincipal(c, who)
	return g.usecases.AuthorizeOperationUsecase.Run(c, app.AuthorizeOperationInput{Operation: operation, Scope: caller.Scopes.String()})
}

// bearerCredentials is empty when the request has no Bearer credentials.
func bearerCredentials(c *gin.Context) string {
	scheme, credentials, _ := strings.Cut(c.GetHeader("Authorization"), " ")
	if !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(credentials)
}
