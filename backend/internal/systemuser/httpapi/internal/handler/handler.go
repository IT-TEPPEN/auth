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
	service       *app.Service
	requireSignIn gin.HandlerFunc
}

// requireSignIn is the session context's middleware.
func NewHandler(service *app.Service, requireSignIn gin.HandlerFunc) *Handler {
	return &Handler{service: service, requireSignIn: requireSignIn}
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
	systemUsers, err := h.service.List(c, app.ListQuery{Owner: owner, Active: active, Deleted: deleted})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	listed := make([]gin.H, 0, len(systemUsers))
	for _, systemUser := range systemUsers {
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
	detail, err := h.service.Create(c, httpx.PrincipalOf(c), httpx.Value(body, "username"), httpx.ListValue(body, "application_urls"))
	h.writeSystemUser(c, http.StatusCreated, detail, err)
}

func (h *Handler) get(c *gin.Context) {
	detail, err := h.service.Get(c, c.Param("id"))
	h.writeSystemUser(c, http.StatusOK, detail, err)
}

func (h *Handler) rename(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "username"})
	if !ok {
		return
	}
	detail, err := h.service.Rename(c, httpx.PrincipalOf(c), c.Param("id"), httpx.Value(body, "username"))
	h.writeSystemUser(c, http.StatusOK, detail, err)
}

func (h *Handler) remove(c *gin.Context) {
	if err := h.service.Delete(c, httpx.PrincipalOf(c), c.Param("id")); err != nil {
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
	detail, err := h.service.AddApplicationURLs(c, httpx.PrincipalOf(c), c.Param("id"), urls)
	h.writeSystemUser(c, http.StatusOK, detail, err)
}

func (h *Handler) removeURLs(c *gin.Context) {
	urls, ok := bindURLs(c)
	if !ok {
		return
	}
	detail, err := h.service.RemoveApplicationURLs(c, httpx.PrincipalOf(c), c.Param("id"), urls)
	h.writeSystemUser(c, http.StatusOK, detail, err)
}

// setActive takes 1 or 0 and refuses any other value, as PATCH /api/users/{id}/active/{is_active} does.
func (h *Handler) setActive(c *gin.Context) {
	active, ok := httpx.PathFlag(c, "is_active")
	if !ok {
		return
	}
	detail, err := h.service.SetActive(c, httpx.PrincipalOf(c), c.Param("id"), active)
	h.writeSystemUser(c, http.StatusOK, detail, err)
}

func (h *Handler) addManager(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "user_id", Required: true, Int: true})
	if !ok {
		return
	}
	detail, err := h.service.AddManager(c, httpx.PrincipalOf(c), c.Param("id"), *httpx.IntValue(body, "user_id"))
	h.writeSystemUser(c, http.StatusOK, detail, err)
}

func (h *Handler) removeManager(c *gin.Context) {
	userID, ok := httpx.PathInt(c, "user_id")
	if !ok {
		return
	}
	detail, err := h.service.RemoveManager(c, httpx.PrincipalOf(c), c.Param("id"), userID)
	h.writeSystemUser(c, http.StatusOK, detail, err)
}

func bindURLs(c *gin.Context) ([]string, bool) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "application_urls", List: true})
	if !ok {
		return nil, false
	}
	return httpx.ListValue(body, "application_urls"), true
}

func (h *Handler) listKeys(c *gin.Context) {
	keys, err := h.service.AccessKeys(c, c.Param("id"))
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, accessKeys(keys))
}

func (h *Handler) getKey(c *gin.Context) {
	key, err := h.service.AccessKey(c, c.Param("id"), c.Param("key_id"))
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, accessKey(key))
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
	issued, err := h.service.IssueAccessKey(c, httpx.PrincipalOf(c), c.Param("id"), app.AccessKeyInput{
		Name: body["name"], Description: body["description"],
		ExpiresIn: httpx.IntValue(body, "expires_in"), ExpiresInUnit: body["expires_in_unit"],
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	response := accessKey(issued.Key)
	response["access_key"] = issued.Secret.Reveal()
	c.JSON(http.StatusCreated, response)
}

func (h *Handler) setKeyActive(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "is_active", Nullable: true, Bool: true})
	if !ok {
		return
	}
	key, err := h.service.SetAccessKeyActive(c, httpx.PrincipalOf(c), c.Param("id"), c.Param("key_id"), httpx.BoolValue(body, "is_active"))
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, accessKey(key))
}

func (h *Handler) removeKey(c *gin.Context) {
	if err := h.service.RemoveAccessKey(c, httpx.PrincipalOf(c), c.Param("id"), c.Param("key_id")); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) writeSystemUser(c *gin.Context, status int, detail *app.Detail, err error) {
	if err != nil {
		errmap.Write(c, err)
		return
	}
	response := systemUserBase(detail.SystemUser)
	response["access_keys"] = accessKeys(detail.AccessKeys)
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
