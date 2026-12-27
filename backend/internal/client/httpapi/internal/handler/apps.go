package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/client/httpapi/internal/errmap"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

type AppsUsecases struct {
	ListAppsUsecase    *app.ListAppsUsecase
	GetAppUsecase      *app.GetAppUsecase
	CreateAppUsecase   *app.CreateAppUsecase
	ChangeAppUsecase   *app.ChangeAppUsecase
	AddOwnerUsecase    *app.AddOwnerUsecase
	RemoveOwnerUsecase *app.RemoveOwnerUsecase
}

// AppsHandler serves apps and their owners under /api/v3/apps (ADR-026 §1).
type AppsHandler struct {
	usecases      AppsUsecases
	requireSignIn gin.HandlerFunc
}

func NewAppsHandler(usecases AppsUsecases, requireSignIn gin.HandlerFunc) *AppsHandler {
	return &AppsHandler{usecases: usecases, requireSignIn: requireSignIn}
}

func (h *AppsHandler) RegisterV3(v3 *gin.RouterGroup) {
	apps := v3.Group("/apps", h.requireSignIn)
	apps.GET("", h.listApps)
	apps.GET("/:id", h.getApp)
	apps.POST("", h.createApp)
	apps.PATCH("/:id", h.changeApp)
	apps.POST("/:id/owners", h.addOwner)
	apps.DELETE("/:id/owners/:account_id", h.removeOwner)
}

func (h *AppsHandler) listApps(c *gin.Context) {
	output, err := h.usecases.ListAppsUsecase.Run(c, app.ListAppsInput{Actor: httpx.PrincipalOf(c)})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, len(output.Apps))
	for i, a := range output.Apps {
		items[i] = appBody(a)
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AppsHandler) getApp(c *gin.Context) {
	output, err := h.usecases.GetAppUsecase.Run(c, app.GetAppInput{Actor: httpx.PrincipalOf(c), AppID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, appBody(output.App))
}

func (h *AppsHandler) createApp(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.CreateAppInput{
		Actor: httpx.PrincipalOf(c), Name: body.String("name", true),
		Description: body.String("description", false), URL: body.String("url", false),
	}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.CreateAppUsecase.Run(c, in)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.Header("Location", httpx.V3Prefix+"/apps/"+output.App.ID().String())
	c.JSON(http.StatusCreated, appBody(output.App))
}

// changeApp changes only the fields sent.
func (h *AppsHandler) changeApp(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.ChangeAppInput{Actor: httpx.PrincipalOf(c), AppID: c.Param("id"), Version: body.Int("version", true)}
	optional := func(name string) *string {
		if !body.Has(name) {
			return nil
		}
		s := body.String(name, true)
		return &s
	}
	in.Name = optional("name")
	in.Description = optional("description")
	in.URL = optional("url")
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.ChangeAppUsecase.Run(c, in)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, appBody(output.App))
}

func (h *AppsHandler) addOwner(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	accountID := body.Int("account_id", true)
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.AddOwnerUsecase.Run(c, app.AddOwnerInput{Actor: httpx.PrincipalOf(c), AppID: c.Param("id"), AccountID: accountID})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, appBody(output.App))
}

func (h *AppsHandler) removeOwner(c *gin.Context) {
	accountID, err := strconv.ParseInt(c.Param("account_id"), 10, 64)
	if err != nil {
		accountID = 0 // no account: the use case answers that the person is not an owner
	}
	output, err := h.usecases.RemoveOwnerUsecase.Run(c, app.RemoveOwnerInput{Actor: httpx.PrincipalOf(c), AppID: c.Param("id"), AccountID: accountID})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, appBody(output.App))
}

func appBody(a *domain.App) gin.H {
	owners := make([]int64, 0)
	for _, owner := range a.Owners() {
		owners = append(owners, owner.Int64())
	}
	return gin.H{
		"id":          a.ID().String(),
		"name":        a.Name().String(),
		"description": a.Description().String(),
		"url":         a.URL().String(), // "" for an app without one
		"owners":      owners,           // account IDs
		"approval":    approvalBody(a.Approval()),
		"version":     a.Version(),
		"created_at":  httpx.Timestamp(a.CreatedAt()),
		"updated_at":  httpx.Timestamp(a.UpdatedAt()),
	}
}

// approvalBody is null for an app not approved (ADR-026 §8).
func approvalBody(approval *domain.Approval) gin.H {
	if approval == nil {
		return nil
	}
	return gin.H{
		"approved_by":    approval.ApprovedBy.Int64(),
		"approved_at":    httpx.Timestamp(approval.ApprovedAt),
		"key_thumbprint": approval.Key.Thumbprint(),
		"repository_url": approval.Repository.String(),
	}
}
