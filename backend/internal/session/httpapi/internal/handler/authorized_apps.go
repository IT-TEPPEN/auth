package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/httpapi/internal/errmap"
)

type AuthorizedAppsUsecases struct {
	ListAuthorizedAppsUsecase *app.ListAuthorizedAppsUsecase
	StopAuthorizedAppUsecase  *app.StopAuthorizedAppUsecase
}

// AuthorizedAppsHandler serves /api/v3/authorized-apps, a person's own list of the apps that can act
// for them (ADR-026 §5).
type AuthorizedAppsHandler struct {
	usecases      AuthorizedAppsUsecases
	requireSignIn gin.HandlerFunc
}

func NewAuthorizedAppsHandler(usecases AuthorizedAppsUsecases, requireSignIn gin.HandlerFunc) *AuthorizedAppsHandler {
	return &AuthorizedAppsHandler{usecases: usecases, requireSignIn: requireSignIn}
}

func (h *AuthorizedAppsHandler) RegisterV3(v3 *gin.RouterGroup) {
	apps := v3.Group("/authorized-apps", h.requireSignIn)
	apps.GET("", h.listAuthorizedApps)
	apps.DELETE("/:id", h.stopAuthorizedApp)
}

type authorizedAppBody struct {
	App        authorizedAppNameBody `json:"app"`
	Consented  bool                  `json:"consented"`
	Scopes     []string              `json:"scopes"`
	APIs       []describedAPIBody    `json:"apis"`
	LastUsedAt *time.Time            `json:"last_used_at"`
}

type authorizedAppNameBody struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Approved bool   `json:"approved"`
	Stopped  bool   `json:"stopped"`
}

func (h *AuthorizedAppsHandler) listAuthorizedApps(c *gin.Context) {
	output, err := h.usecases.ListAuthorizedAppsUsecase.Run(c, app.ListAuthorizedAppsInput{Actor: httpx.PrincipalOf(c)})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]authorizedAppBody, len(output.Apps))
	for i, a := range output.Apps {
		items[i] = authorizedAppBody{
			App: authorizedAppNameBody{ID: a.ClientID, Name: a.Name, Approved: a.Approved, Stopped: a.Stopped}, Consented: a.Consented, Scopes: a.Scopes,
			APIs: describedAPIBodies(a.APIs),
		}
		if items[i].Scopes == nil {
			items[i].Scopes = []string{}
		}
		if !a.LastUsedAt.IsZero() {
			items[i].LastUsedAt = &a.LastUsedAt
		}
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AuthorizedAppsHandler) stopAuthorizedApp(c *gin.Context) {
	if err := h.usecases.StopAuthorizedAppUsecase.Run(c, app.StopAuthorizedAppInput{Actor: httpx.PrincipalOf(c), ClientID: c.Param("id")}); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
