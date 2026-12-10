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
	svc           *app.Service
	requireSignIn gin.HandlerFunc
}

// requireSignIn is the session context's middleware.
func NewHandler(svc *app.Service, requireSignIn gin.HandlerFunc) *Handler {
	return &Handler{svc: svc, requireSignIn: requireSignIn}
}

// Register takes the /api/v2 group. Every route needs sign-in, as in the Python version.
func (h *Handler) Register(v2 *gin.RouterGroup) {
	g := v2.Group("/system-users", h.requireSignIn)
	g.GET("", h.list)
	g.POST("", h.create)
	g.GET("/:id", h.get)
	g.PATCH("/:id", h.rename)
	g.DELETE("/:id", h.remove)
	g.POST("/:id/application-urls", h.addURLs)
	g.DELETE("/:id/application-urls", h.removeURLs)
	g.PATCH("/:id/active/:is_active", h.setActive)
	g.POST("/:id/managers", h.addManager)
	g.DELETE("/:id/managers/:user_id", h.removeManager)
	g.GET("/:id/access-keys", h.listKeys)
	g.POST("/:id/access-keys", h.issueKey)
	g.GET("/:id/access-keys/:key_id", h.getKey)
	g.PATCH("/:id/access-keys/:key_id", h.setKeyActive)
	g.DELETE("/:id/access-keys/:key_id", h.removeKey)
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
	users, err := h.svc.List(c, app.ListQuery{Owner: owner, Active: active, Deleted: deleted})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	out := make([]gin.H, 0, len(users))
	for _, u := range users {
		out = append(out, systemUserBase(u))
	}
	c.JSON(http.StatusOK, gin.H{"total_count": len(out), "system_users": out})
}

func triState(c *gin.Context, name string, def domain.TriState) (domain.TriState, bool) {
	raw, ok := httpx.QueryChoice(c, name, def.String(), triStates...)
	if !ok {
		return domain.TriState{}, false
	}
	t, err := domain.ParseTriState(raw)
	if err != nil {
		errmap.Write(c, err)
		return domain.TriState{}, false
	}
	return t, true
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
	u, err := h.svc.Create(c, httpx.PrincipalOf(c), httpx.Value(body, "username"), httpx.ListValue(body, "application_urls"))
	h.writeSystemUser(c, http.StatusCreated, u, err)
}

func (h *Handler) get(c *gin.Context) {
	u, err := h.svc.Get(c, c.Param("id"))
	h.writeSystemUser(c, http.StatusOK, u, err)
}

func (h *Handler) rename(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "username"})
	if !ok {
		return
	}
	u, err := h.svc.Rename(c, httpx.PrincipalOf(c), c.Param("id"), httpx.Value(body, "username"))
	h.writeSystemUser(c, http.StatusOK, u, err)
}

func (h *Handler) remove(c *gin.Context) {
	if err := h.svc.Delete(c, httpx.PrincipalOf(c), c.Param("id")); err != nil {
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
	u, err := h.svc.AddApplicationURLs(c, httpx.PrincipalOf(c), c.Param("id"), urls)
	h.writeSystemUser(c, http.StatusOK, u, err)
}

func (h *Handler) removeURLs(c *gin.Context) {
	urls, ok := bindURLs(c)
	if !ok {
		return
	}
	u, err := h.svc.RemoveApplicationURLs(c, httpx.PrincipalOf(c), c.Param("id"), urls)
	h.writeSystemUser(c, http.StatusOK, u, err)
}

// setActive takes 1 or 0 and refuses any other value, as PATCH /api/users/{id}/active/{is_active} does.
func (h *Handler) setActive(c *gin.Context) {
	active, ok := httpx.PathFlag(c, "is_active")
	if !ok {
		return
	}
	u, err := h.svc.SetActive(c, httpx.PrincipalOf(c), c.Param("id"), active)
	h.writeSystemUser(c, http.StatusOK, u, err)
}

func (h *Handler) addManager(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "user_id", Required: true, Int: true})
	if !ok {
		return
	}
	u, err := h.svc.AddManager(c, httpx.PrincipalOf(c), c.Param("id"), *httpx.IntValue(body, "user_id"))
	h.writeSystemUser(c, http.StatusOK, u, err)
}

func (h *Handler) removeManager(c *gin.Context) {
	userID, ok := httpx.PathInt(c, "user_id")
	if !ok {
		return
	}
	u, err := h.svc.RemoveManager(c, httpx.PrincipalOf(c), c.Param("id"), userID)
	h.writeSystemUser(c, http.StatusOK, u, err)
}

func bindURLs(c *gin.Context) ([]string, bool) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "application_urls", List: true})
	if !ok {
		return nil, false
	}
	return httpx.ListValue(body, "application_urls"), true
}

func (h *Handler) listKeys(c *gin.Context) {
	keys, err := h.svc.AccessKeys(c, c.Param("id"))
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, accessKeys(keys))
}

func (h *Handler) getKey(c *gin.Context) {
	k, err := h.svc.AccessKey(c, c.Param("id"), c.Param("key_id"))
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, accessKey(k))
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
	issued, err := h.svc.IssueAccessKey(c, httpx.PrincipalOf(c), c.Param("id"), app.AccessKeyInput{
		Name: body["name"], Description: body["description"],
		ExpiresIn: httpx.IntValue(body, "expires_in"), ExpiresInUnit: body["expires_in_unit"],
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	out := accessKey(issued.Key)
	out["access_key"] = issued.Secret.Reveal()
	c.JSON(http.StatusCreated, out)
}

func (h *Handler) setKeyActive(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "is_active", Nullable: true, Bool: true})
	if !ok {
		return
	}
	k, err := h.svc.SetAccessKeyActive(c, httpx.PrincipalOf(c), c.Param("id"), c.Param("key_id"), httpx.BoolValue(body, "is_active"))
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, accessKey(k))
}

func (h *Handler) removeKey(c *gin.Context) {
	if err := h.svc.RemoveAccessKey(c, httpx.PrincipalOf(c), c.Param("id"), c.Param("key_id")); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) writeSystemUser(c *gin.Context, status int, d *app.Detail, err error) {
	if err != nil {
		errmap.Write(c, err)
		return
	}
	out := systemUserBase(d.SystemUser)
	out["access_keys"] = accessKeys(d.AccessKeys)
	c.JSON(status, out)
}

// systemUserBase is BaseResponse of the Python version (a list item has no access_keys).
// applications is always empty: the Python version accepts application_ids but never stores them.
func systemUserBase(u *domain.SystemUser) gin.H {
	urls := make([]string, 0)
	for _, url := range u.ApplicationURLs() {
		urls = append(urls, url.String())
	}
	managers := make([]int64, 0)
	for _, m := range u.Managers() {
		managers = append(managers, m.Int64())
	}
	return gin.H{
		"id": u.ID().String(), "username": u.Name().String(), "owner_id": u.Owner().Int64(), "manager_ids": managers,
		"is_active": u.IsActive(), "applications": []any{}, "application_urls": urls,
		"created_at": httpx.Timestamp(u.CreatedAt()), "updated_at": httpx.Timestamp(u.UpdatedAt()),
		"deleted_at": optionalTimestamp(u.DeletedAt()),
	}
}

func accessKeys(keys []*domain.AccessKey) []gin.H {
	out := make([]gin.H, 0, len(keys))
	for _, k := range keys {
		out = append(out, accessKey(k))
	}
	return out
}

// accessKey never includes the key's value; only the response to issuing a key does.
func accessKey(k *domain.AccessKey) gin.H {
	return gin.H{
		"id": k.ID().String(), "name": k.Name().String(), "description": k.Description().Ptr(),
		"is_active": k.IsActive(), "created_by": k.CreatedBy().Int64(),
		"created_at": httpx.Timestamp(k.CreatedAt()), "expired_at": optionalTimestamp(k.ExpiresAt()),
	}
}

func optionalTimestamp(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := httpx.Timestamp(*t)
	return &s
}
