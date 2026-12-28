// Package handler serves /api/v3/system-users. It may import errmap and other layers' entry points only.
package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
	"github.com/IT-TEPPEN/auth/internal/systemuser/httpapi/internal/errmap"
)

type Handler struct {
	usecases      Usecases
	requireSignIn gin.HandlerFunc
}

// Usecases are the use cases the routes run. Each field is named after its type.
type Usecases struct {
	ListSystemUsersUsecase  *app.ListSystemUsersUsecase
	GetSystemUserUsecase    *app.GetSystemUserUsecase
	CreateSystemUserUsecase *app.CreateSystemUserUsecase
	ChangeSystemUserUsecase *app.ChangeSystemUserUsecase
	DeleteSystemUserUsecase *app.DeleteSystemUserUsecase
	AddManagerUsecase       *app.AddManagerUsecase
	RemoveManagerUsecase    *app.RemoveManagerUsecase
	// DescribeSystemUsersUsecase names, in every answer, what the readers may not read in the client context.
	DescribeSystemUsersUsecase  *app.DescribeSystemUsersUsecase
	ListAssignableScopesUsecase *app.ListAssignableScopesUsecase
}

// requireSignIn is the session context's middleware.
func NewHandler(usecases Usecases, requireSignIn gin.HandlerFunc) *Handler {
	return &Handler{usecases: usecases, requireSignIn: requireSignIn}
}

// RegisterV3 takes the /api/v3 group. Every route needs sign-in.
func (h *Handler) RegisterV3(v3 *gin.RouterGroup) {
	systemUsers := v3.Group("/system-users", h.requireSignIn)
	systemUsers.GET("", h.list)
	systemUsers.POST("", h.create)
	systemUsers.GET("/:id", h.get)
	systemUsers.GET("/:id/assignable-scopes", h.listAssignableScopes)
	systemUsers.PATCH("/:id", h.change)
	systemUsers.DELETE("/:id", h.remove)
	systemUsers.POST("/:id/managers", h.addManager)
	systemUsers.DELETE("/:id/managers/:account_id", h.removeManager)
}

// list answers the system users that are not deleted and the actor may read, of one app if app_id is given.
func (h *Handler) list(c *gin.Context) {
	in := app.ListSystemUsersInput{Actor: httpx.PrincipalOf(c), Active: domain.Both.String(), Deleted: domain.No.String()}
	if appID, ok := c.GetQuery("app_id"); ok {
		in.AppID = &appID
	}
	output, err := h.usecases.ListSystemUsersUsecase.Run(c, in)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items, err := h.bodies(c, output.SystemUsers...)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) create(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.CreateSystemUserInput{Actor: httpx.PrincipalOf(c), AppID: body.String("app_id", true), Name: body.String("name", true)}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.CreateSystemUserUsecase.Run(c, in)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	bodies, err := h.bodies(c, output.SystemUser)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.Header("Location", httpx.V3Prefix+"/system-users/"+output.SystemUser.ID().String())
	c.JSON(http.StatusCreated, bodies[0])
}

func (h *Handler) get(c *gin.Context) {
	output, err := h.usecases.GetSystemUserUsecase.Run(c, app.GetSystemUserInput{Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id")})
	h.respond(c, output.SystemUser, err)
}

// change changes only the fields sent; scopes replace all the scopes.
func (h *Handler) change(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.ChangeSystemUserInput{Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id"), Version: body.Int("version", true)}
	if body.Has("name") {
		name := body.String("name", true)
		in.Name = &name
	}
	if body.Has("is_active") {
		active := body.Bool("is_active", true)
		in.Active = &active
	}
	if body.Has("scopes") {
		scopes := make([]app.ScopeInput, 0)
		for _, scope := range body.Objects("scopes") {
			scopes = append(scopes, app.ScopeInput{APIID: scope.String("api_id", true), Scope: scope.String("scope", true)})
		}
		in.Scopes = &scopes
	}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.ChangeSystemUserUsecase.Run(c, in)
	h.respond(c, output.SystemUser, err)
}

func (h *Handler) listAssignableScopes(c *gin.Context) {
	output, err := h.usecases.ListAssignableScopesUsecase.Run(c, app.ListAssignableScopesInput{Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, len(output.Scopes))
	for i, scope := range output.Scopes {
		items[i] = gin.H{"api": gin.H{"id": scope.APIID, "name": scope.APIName}, "scope": scope.Scope, "description": scope.Description}
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) remove(c *gin.Context) {
	err := h.usecases.DeleteSystemUserUsecase.Run(c, app.DeleteSystemUserInput{Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) addManager(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	accountID := body.Int("account_id", true)
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.AddManagerUsecase.Run(c, app.AddManagerInput{Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id"), AccountID: accountID})
	h.respond(c, output.SystemUser, err)
}

// removeManager takes 0 (no account) for an account that is not a number, which the use case
// answers as someone who is not a manager.
func (h *Handler) removeManager(c *gin.Context) {
	accountID, _ := strconv.ParseInt(c.Param("account_id"), 10, 64)
	output, err := h.usecases.RemoveManagerUsecase.Run(c, app.RemoveManagerInput{Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id"), AccountID: accountID})
	h.respond(c, output.SystemUser, err)
}

func (h *Handler) respond(c *gin.Context, systemUser *domain.SystemUser, err error) {
	if err != nil {
		errmap.Write(c, err)
		return
	}
	bodies, err := h.bodies(c, systemUser)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, bodies[0])
}

// bodies writes the system users with the names of their apps and of their scopes' APIs, which their
// readers may not read otherwise.
func (h *Handler) bodies(c *gin.Context, systemUsers ...*domain.SystemUser) ([]gin.H, error) {
	inputs := make([]app.SystemUserInput, len(systemUsers))
	for i, systemUser := range systemUsers {
		inputs[i] = app.SystemUserInput{SystemUserID: systemUser.ID().String(), AppID: systemUser.App().String()}
		for _, scope := range systemUser.Scopes() {
			inputs[i].Scopes = append(inputs[i].Scopes, app.ScopeInput{APIID: scope.API(), Scope: scope.Name()})
		}
	}
	described, err := h.usecases.DescribeSystemUsersUsecase.Run(c, app.DescribeSystemUsersInput{SystemUsers: inputs})
	if err != nil {
		return nil, err
	}
	bodies := make([]gin.H, len(systemUsers))
	for i, systemUser := range systemUsers {
		bodies[i] = systemUserBody(systemUser, described.Descriptions[systemUser.ID().String()])
	}
	return bodies, nil
}

func systemUserBody(systemUser *domain.SystemUser, described app.Description) gin.H {
	managers := make([]int64, 0)
	for _, manager := range systemUser.Managers() {
		managers = append(managers, manager.Int64())
	}
	scopes := make([]gin.H, len(described.Scopes))
	for i, scope := range described.Scopes {
		scopes[i] = gin.H{"api": gin.H{"id": scope.APIID, "name": scope.APIName}, "scope": scope.Scope, "in_effect": scope.InEffect}
	}
	var deletedAt *string
	if at := systemUser.DeletedAt(); at != nil {
		s := httpx.Timestamp(*at)
		deletedAt = &s
	}
	return gin.H{
		"id":   systemUser.ID().String(),
		"app":  gin.H{"id": systemUser.App().String(), "name": described.AppName},
		"name": systemUser.Name().String(),
		// managers: the account IDs that may change it (ADR-013)
		"created_by": systemUser.Owner().Int64(),
		"managers":   managers,
		"is_active":  systemUser.IsActive(),
		// scopes: in_effect is false while the app may not use the scope for system users (ADR-026 §8)
		"scopes":     scopes,
		"version":    systemUser.Version(),
		"created_at": httpx.Timestamp(systemUser.CreatedAt()),
		"updated_at": httpx.Timestamp(systemUser.UpdatedAt()),
		"deleted_at": deletedAt,
	}
}
