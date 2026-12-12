// Package handler serves /api/v2/system-users. It may import errmap and other layers' entry points only.
package handler

import (
	"net/http"
	"time"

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
	ListSystemUsersUsecase       *app.ListSystemUsersUsecase
	GetSystemUserUsecase         *app.GetSystemUserUsecase
	CreateSystemUserUsecase      *app.CreateSystemUserUsecase
	RenameSystemUserUsecase      *app.RenameSystemUserUsecase
	AddApplicationURLsUsecase    *app.AddApplicationURLsUsecase
	RemoveApplicationURLsUsecase *app.RemoveApplicationURLsUsecase
	DeleteSystemUserUsecase      *app.DeleteSystemUserUsecase
	SetSystemUserActiveUsecase   *app.SetSystemUserActiveUsecase
	AddManagerUsecase            *app.AddManagerUsecase
	RemoveManagerUsecase         *app.RemoveManagerUsecase
	ListAccessKeysUsecase        *app.ListAccessKeysUsecase
	GetAccessKeyUsecase          *app.GetAccessKeyUsecase
	IssueAccessKeyUsecase        *app.IssueAccessKeyUsecase
	SetAccessKeyActiveUsecase    *app.SetAccessKeyActiveUsecase
	RemoveAccessKeyUsecase       *app.RemoveAccessKeyUsecase
	// Service holds the use cases that have not been split into one type each yet (ADR-007).
	Service *app.Service
}

// requireSignIn is the session context's middleware.
func NewHandler(usecases Usecases, requireSignIn gin.HandlerFunc) *Handler {
	return &Handler{usecases: usecases, requireSignIn: requireSignIn}
}

// Register takes the /api/v2 group. Every route needs sign-in, as in the Python version.
func (h *Handler) Register(v2 *gin.RouterGroup) {
	systemUsers := v2.Group("/system-users", h.requireSignIn)
	systemUsers.GET("", h.list)
	systemUsers.POST("", h.create)
	systemUsers.GET("/:id", h.get)
	systemUsers.PATCH("/:id", h.rename)
	systemUsers.DELETE("/:id", h.remove)
	systemUsers.POST("/:id/application-urls", h.addURLs)
	systemUsers.DELETE("/:id/application-urls", h.removeURLs)
	systemUsers.PATCH("/:id/active/:is_active", h.setActive)
	systemUsers.POST("/:id/managers", h.addManager)
	systemUsers.DELETE("/:id/managers/:user_id", h.removeManager)
	systemUsers.GET("/:id/access-keys", h.listKeys)
	systemUsers.POST("/:id/access-keys", h.issueKey)
	systemUsers.GET("/:id/access-keys/:key_id", h.getKey)
	systemUsers.PATCH("/:id/access-keys/:key_id", h.setKeyActive)
	systemUsers.DELETE("/:id/access-keys/:key_id", h.removeKey)
}

// The order of the choices is the Python enum's (it appears in the 422 message).
var triStates = []string{"all", "true", "false"}

func (h *Handler) list(c *gin.Context) {
	owner, ok := httpx.QueryInt(c, "owner_id")
	if !ok {
		return
	}
	active, ok := triState(c, "is_active", domain.Yes)
	if !ok {
		return
	}
	deleted, ok := triState(c, "is_deleted", domain.No)
	if !ok {
		return
	}
	output, err := h.usecases.ListSystemUsersUsecase.Run(c, app.ListSystemUsersInput{Owner: owner, Active: active, Deleted: deleted})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	listed := make([]gin.H, 0, len(output.SystemUsers))
	for _, systemUser := range output.SystemUsers {
		listed = append(listed, systemUserBase(systemUser))
	}
	c.JSON(http.StatusOK, gin.H{"total_count": len(listed), "system_users": listed})
}

func triState(c *gin.Context, name string, fallback domain.TriState) (domain.TriState, bool) {
	raw, ok := httpx.QueryChoice(c, name, fallback.String(), triStates...)
	if !ok {
		return domain.TriState{}, false
	}
	parsed, err := domain.ParseTriState(raw)
	if err != nil {
		errmap.Write(c, err)
		return domain.TriState{}, false
	}
	return parsed, true
}

// application_ids is accepted and ignored, as in the Python version.
func (h *Handler) create(c *gin.Context) {
	body, ok := httpx.BindBody(c,
		httpx.Field{Name: "username"},
		httpx.Field{Name: "application_ids", List: true},
		httpx.Field{Name: "application_urls", List: true})
	if !ok {
		return
	}
	output, err := h.usecases.CreateSystemUserUsecase.Run(c, app.CreateSystemUserInput{
		Actor: httpx.PrincipalOf(c), Name: httpx.Value(body, "username"), ApplicationURLs: httpx.ListValue(body, "application_urls"),
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	h.writeSystemUser(c, http.StatusCreated, output.SystemUser, output.AccessKeys)
}

func (h *Handler) get(c *gin.Context) {
	output, err := h.usecases.GetSystemUserUsecase.Run(c, app.GetSystemUserInput{SystemUserID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	h.writeSystemUser(c, http.StatusOK, output.SystemUser, output.AccessKeys)
}

func (h *Handler) rename(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "username"})
	if !ok {
		return
	}
	output, err := h.usecases.RenameSystemUserUsecase.Run(c, app.RenameSystemUserInput{
		Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id"), Name: httpx.Value(body, "username"),
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	h.writeSystemUser(c, http.StatusOK, output.SystemUser, output.AccessKeys)
}

func (h *Handler) remove(c *gin.Context) {
	err := h.usecases.DeleteSystemUserUsecase.Run(c, app.DeleteSystemUserInput{Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) addURLs(c *gin.Context) {
	urls, ok := bindURLs(c)
	if !ok {
		return
	}
	output, err := h.usecases.AddApplicationURLsUsecase.Run(c, app.AddApplicationURLsInput{
		Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id"), ApplicationURLs: urls,
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	h.writeSystemUser(c, http.StatusOK, output.SystemUser, output.AccessKeys)
}

func (h *Handler) removeURLs(c *gin.Context) {
	urls, ok := bindURLs(c)
	if !ok {
		return
	}
	output, err := h.usecases.RemoveApplicationURLsUsecase.Run(c, app.RemoveApplicationURLsInput{
		Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id"), ApplicationURLs: urls,
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	h.writeSystemUser(c, http.StatusOK, output.SystemUser, output.AccessKeys)
}

// setActive takes 1 or 0 and refuses any other value, as PATCH /api/users/{id}/active/{is_active} does.
func (h *Handler) setActive(c *gin.Context) {
	active, ok := httpx.PathFlag(c, "is_active")
	if !ok {
		return
	}
	output, err := h.usecases.SetSystemUserActiveUsecase.Run(c, app.SetSystemUserActiveInput{
		Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id"), Active: active,
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	h.writeSystemUser(c, http.StatusOK, output.SystemUser, output.AccessKeys)
}

func (h *Handler) addManager(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "user_id", Required: true, Int: true})
	if !ok {
		return
	}
	output, err := h.usecases.AddManagerUsecase.Run(c, app.AddManagerInput{
		Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id"), AccountID: *httpx.IntValue(body, "user_id"),
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	h.writeSystemUser(c, http.StatusOK, output.SystemUser, output.AccessKeys)
}

func (h *Handler) removeManager(c *gin.Context) {
	userID, ok := httpx.PathInt(c, "user_id")
	if !ok {
		return
	}
	output, err := h.usecases.RemoveManagerUsecase.Run(c, app.RemoveManagerInput{
		Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id"), AccountID: userID,
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	h.writeSystemUser(c, http.StatusOK, output.SystemUser, output.AccessKeys)
}

func bindURLs(c *gin.Context) ([]string, bool) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "application_urls", List: true})
	if !ok {
		return nil, false
	}
	return httpx.ListValue(body, "application_urls"), true
}

func (h *Handler) listKeys(c *gin.Context) {
	output, err := h.usecases.ListAccessKeysUsecase.Run(c, app.ListAccessKeysInput{SystemUserID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, accessKeys(output.AccessKeys))
}

func (h *Handler) getKey(c *gin.Context) {
	output, err := h.usecases.GetAccessKeyUsecase.Run(c, app.GetAccessKeyInput{SystemUserID: c.Param("id"), AccessKeyID: c.Param("key_id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, accessKey(output.AccessKey))
}

func (h *Handler) issueKey(c *gin.Context) {
	body, ok := httpx.BindBody(c,
		httpx.Field{Name: "name", Nullable: true},
		httpx.Field{Name: "description", Nullable: true},
		httpx.Field{Name: "expires_in", Nullable: true, Int: true},
		httpx.Field{Name: "expires_in_unit", Nullable: true})
	if !ok {
		return
	}
	output, err := h.usecases.IssueAccessKeyUsecase.Run(c, app.IssueAccessKeyInput{
		Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id"),
		Name: body["name"], Description: body["description"],
		ExpiresIn: httpx.IntValue(body, "expires_in"), ExpiresInUnit: body["expires_in_unit"],
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	response := accessKey(output.AccessKey)
	response["access_key"] = output.Secret.Reveal()
	c.JSON(http.StatusCreated, response)
}

func (h *Handler) setKeyActive(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "is_active", Nullable: true, Bool: true})
	if !ok {
		return
	}
	output, err := h.usecases.SetAccessKeyActiveUsecase.Run(c, app.SetAccessKeyActiveInput{
		Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id"), AccessKeyID: c.Param("key_id"),
		Active: httpx.BoolValue(body, "is_active"),
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, accessKey(output.AccessKey))
}

func (h *Handler) removeKey(c *gin.Context) {
	err := h.usecases.RemoveAccessKeyUsecase.Run(c, app.RemoveAccessKeyInput{
		Actor: httpx.PrincipalOf(c), SystemUserID: c.Param("id"), AccessKeyID: c.Param("key_id"),
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) writeSystemUser(c *gin.Context, status int, systemUser *domain.SystemUser, keys []*domain.AccessKey) {
	response := systemUserBase(systemUser)
	response["access_keys"] = accessKeys(keys)
	c.JSON(status, response)
}

// systemUserBase is BaseResponse of the Python version (a list item has no access_keys).
// applications is always empty: the Python version accepts application_ids but never stores them.
func systemUserBase(systemUser *domain.SystemUser) gin.H {
	urls := make([]string, 0)
	for _, url := range systemUser.ApplicationURLs() {
		urls = append(urls, url.String())
	}
	managers := make([]int64, 0)
	for _, manager := range systemUser.Managers() {
		managers = append(managers, manager.Int64())
	}
	return gin.H{
		"id": systemUser.ID().String(), "username": systemUser.Name().String(), "owner_id": systemUser.Owner().Int64(), "manager_ids": managers,
		"is_active": systemUser.IsActive(), "applications": []any{}, "application_urls": urls,
		"created_at": httpx.Timestamp(systemUser.CreatedAt()), "updated_at": httpx.Timestamp(systemUser.UpdatedAt()),
		"deleted_at": optionalTimestamp(systemUser.DeletedAt()),
	}
}

func accessKeys(keys []*domain.AccessKey) []gin.H {
	response := make([]gin.H, 0, len(keys))
	for _, key := range keys {
		response = append(response, accessKey(key))
	}
	return response
}

// accessKey never includes the key's value; only the response to issuing a key does.
func accessKey(key *domain.AccessKey) gin.H {
	return gin.H{
		"id": key.ID().String(), "name": key.Name().String(), "description": key.Description().Ptr(),
		"is_active": key.IsActive(), "created_by": key.CreatedBy().Int64(),
		"created_at": httpx.Timestamp(key.CreatedAt()), "expired_at": optionalTimestamp(key.ExpiresAt()),
	}
}

func optionalTimestamp(at *time.Time) *string {
	if at == nil {
		return nil
	}
	timestamp := httpx.Timestamp(*at)
	return &timestamp
}
