// Package handler serves /api/organizations (the membership routes belong to the account context).
// It may import errmap and other layers' entry points only.
package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/organization/app"
	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/organization/httpapi/internal/errmap"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

type Handler struct {
	svc           *app.Service
	requireSignIn gin.HandlerFunc
}

// requireSignIn is the session context's middleware.
func NewHandler(svc *app.Service, requireSignIn gin.HandlerFunc) *Handler {
	return &Handler{svc: svc, requireSignIn: requireSignIn}
}

// As in the Python version, reading organizations needs no sign-in.
func (h *Handler) Register(api *gin.RouterGroup) {
	g := api.Group("/organizations")
	g.GET("", h.list)
	g.POST("", h.requireSignIn, h.add)
	g.GET("/:id", h.detail)
	g.DELETE("/:id", h.requireSignIn, h.remove)
	g.GET("/:id/parents", h.parents)
	g.GET("/:id/children", h.children)
}

func actor(c *gin.Context) app.Actor {
	p := httpx.PrincipalOf(c)
	return app.Actor{AccountID: p.AccountID, IsAdmin: p.IsAdmin}
}

func (h *Handler) list(c *gin.Context) {
	orgs, err := h.svc.List(c)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, minimumList(orgs))
}

func (h *Handler) add(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "name", Required: true}, httpx.Field{Name: "parent", Nullable: true, Int: true})
	if !ok {
		return
	}
	o, err := h.svc.Add(c, actor(c), httpx.Value(body, "name"), httpx.IntValue(body, "parent"))
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, minimum(o))
}

func (h *Handler) detail(c *gin.Context) {
	id, ok := httpx.PathInt(c, "id")
	if !ok {
		return
	}
	d, err := h.svc.Detail(c, id)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	users := make([]gin.H, 0, len(d.Members))
	for _, m := range d.Members {
		users = append(users, gin.H{
			"id": m.ID, "employee_num": m.EmployeeNum, "last_name": m.LastName, "first_name": m.FirstName,
			"phs_number": m.PhsNumber,
		})
	}
	res := minimum(d.Organization)
	res["users"] = users
	c.JSON(http.StatusOK, res)
}

func (h *Handler) remove(c *gin.Context) {
	id, ok := httpx.PathInt(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Remove(c, actor(c), id); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) parents(c *gin.Context) { h.tree(c, h.svc.Parents) }

func (h *Handler) children(c *gin.Context) { h.tree(c, h.svc.Children) }

func (h *Handler) tree(c *gin.Context, read func(context.Context, int64) ([]*domain.Organization, error)) {
	id, ok := httpx.PathInt(c, "id")
	if !ok {
		return
	}
	orgs, err := read(c, id)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, minimumList(orgs))
}

// minimum matches ReadMinimum in the Python version.
func minimum(o *domain.Organization) gin.H {
	var parent *int64
	if p := o.ParentID(); p != nil {
		v := p.Int64()
		parent = &v
	}
	return gin.H{"id": o.ID().Int64(), "name": o.Name().String(), "parent": parent}
}

func minimumList(orgs []*domain.Organization) []gin.H {
	out := make([]gin.H, 0, len(orgs))
	for _, o := range orgs {
		out = append(out, minimum(o))
	}
	return out
}
