package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/httpapi/internal/errmap"
)

type AuthorizationRequestsUsecases struct {
	GetAuthorizationRequestUsecase *app.GetAuthorizationRequestUsecase
	AllowAuthorizationUsecase      *app.AllowAuthorizationUsecase
	RefuseAuthorizationUsecase     *app.RefuseAuthorizationUsecase
}

// AuthorizationRequestsHandler serves the consent screen under /api/v3/authorization-requests
// (ADR-026 §5). After allowing or refusing, the screen sends the browser to /oauth2/authorize/callback.
type AuthorizationRequestsHandler struct {
	usecases      AuthorizationRequestsUsecases
	requireSignIn gin.HandlerFunc
}

func NewAuthorizationRequestsHandler(usecases AuthorizationRequestsUsecases, requireSignIn gin.HandlerFunc) *AuthorizationRequestsHandler {
	return &AuthorizationRequestsHandler{usecases: usecases, requireSignIn: requireSignIn}
}

func (h *AuthorizationRequestsHandler) RegisterV3(v3 *gin.RouterGroup) {
	requests := v3.Group("/authorization-requests", h.requireSignIn)
	requests.GET("/:id", h.getAuthorizationRequest)
	requests.POST("/:id/allow", h.allowAuthorization)
	requests.POST("/:id/refuse", h.refuseAuthorization)
}

func (h *AuthorizationRequestsHandler) getAuthorizationRequest(c *gin.Context) {
	output, err := h.usecases.GetAuthorizationRequestUsecase.Run(c, app.GetAuthorizationRequestInput{
		Actor: httpx.PrincipalOf(c), RequestID: c.Param("id"),
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	owners := output.Owners
	if owners == nil {
		owners = []int64{}
	}
	c.JSON(http.StatusOK, gin.H{
		"app": gin.H{"id": output.ClientID, "name": output.AppName, "approved": output.Approved, "owners": owners}, "scopes": output.Scopes,
		"apis": describedAPIBodies(output.APIs),
	})
}

func (h *AuthorizationRequestsHandler) allowAuthorization(c *gin.Context) {
	if err := h.usecases.AllowAuthorizationUsecase.Run(c, app.AllowAuthorizationInput{
		Actor: httpx.PrincipalOf(c), RequestID: c.Param("id"),
	}); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AuthorizationRequestsHandler) refuseAuthorization(c *gin.Context) {
	if err := h.usecases.RefuseAuthorizationUsecase.Run(c, app.RefuseAuthorizationInput{
		Actor: httpx.PrincipalOf(c), RequestID: c.Param("id"),
	}); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
