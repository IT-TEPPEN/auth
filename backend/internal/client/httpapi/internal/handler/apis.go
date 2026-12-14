// Package handler serves the client context's endpoints.
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/client/httpapi/internal/errmap"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

type APIsUsecases struct {
	ListAPIsUsecase *app.ListAPIsUsecase
	GetAPIUsecase   *app.GetAPIUsecase
}

// APIsHandler serves the registered APIs under /api/v3/apis (ADR-025 §6).
type APIsHandler struct {
	usecases      APIsUsecases
	requireSignIn gin.HandlerFunc
}

func NewAPIsHandler(usecases APIsUsecases, requireSignIn gin.HandlerFunc) *APIsHandler {
	return &APIsHandler{usecases: usecases, requireSignIn: requireSignIn}
}

func (h *APIsHandler) RegisterV3(v3 *gin.RouterGroup) {
	apis := v3.Group("/apis", h.requireSignIn)
	apis.GET("", h.listAPIs)
	apis.GET("/:id", h.getAPI)
}

func (h *APIsHandler) listAPIs(c *gin.Context) {
	output, err := h.usecases.ListAPIsUsecase.Run(c)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, len(output.APIs))
	for i, api := range output.APIs {
		items[i] = apiBody(api)
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *APIsHandler) getAPI(c *gin.Context) {
	output, err := h.usecases.GetAPIUsecase.Run(c, app.GetAPIInput{APIID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, apiBody(output.API))
}

func apiBody(api *domain.API) gin.H {
	scopes := make([]gin.H, 0)
	for _, scope := range api.Scopes() {
		scopes = append(scopes, gin.H{"name": scope.Name().String(), "description": scope.Description().String()})
	}
	return gin.H{
		"id":          api.ID().String(),
		"identifier":  api.Identifier().String(),
		"name":        api.Name().String(),
		"description": api.Description().String(),
		"scopes":      scopes,
		// built_in: the auth app's own API, kept by the server; no one changes it.
		"built_in":   api.IsSelf(),
		"version":    api.Version(),
		"created_at": httpx.Timestamp(api.CreatedAt()),
		"updated_at": httpx.Timestamp(api.UpdatedAt()),
	}
}
