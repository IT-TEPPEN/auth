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

type Usecases struct {
	ListOrganizationsUsecase       *app.ListOrganizationsUsecase
	GetOrganizationUsecase         *app.GetOrganizationUsecase
	ListParentOrganizationsUsecase *app.ListParentOrganizationsUsecase
	ListChildOrganizationsUsecase  *app.ListChildOrganizationsUsecase
	AddOrganizationUsecase         *app.AddOrganizationUsecase
	RemoveOrganizationUsecase      *app.RemoveOrganizationUsecase
}

// Guards are the middlewares from the session context.
type Guards struct {
	RequireSignIn gin.HandlerFunc
	// ReadOrganizations refuses an access token in the Authorization header that is not valid for it,
	// and lets a call without one through.
	ReadOrganizations gin.HandlerFunc
}

type Handler struct {
	usecases Usecases
	guards   Guards
}

func NewHandler(usecases Usecases, guards Guards) *Handler {
	return &Handler{usecases: usecases, guards: guards}
}

// Reading organizations needs no sign-in.
func (h *Handler) Register(api *gin.RouterGroup) {
	g := api.Group("/organizations")
	g.GET("", h.guards.ReadOrganizations, h.list)
	g.POST("", h.guards.RequireSignIn, h.add)
	g.GET("/:id", h.guards.ReadOrganizations, h.detail)
	g.DELETE("/:id", h.guards.RequireSignIn, h.remove)
	g.GET("/:id/parents", h.guards.ReadOrganizations, h.parents)
	g.GET("/:id/children", h.guards.ReadOrganizations, h.children)
}

func (h *Handler) list(c *gin.Context) {
	output, err := h.usecases.ListOrganizationsUsecase.Run(c)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, minimumList(output.Organizations))
}

func (h *Handler) add(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "name", Required: true}, httpx.Field{Name: "parent", Nullable: true, Int: true})
	if !ok {
		return
	}
	output, err := h.usecases.AddOrganizationUsecase.Run(c, app.AddOrganizationInput{
		Actor: httpx.PrincipalOf(c), Name: httpx.Value(body, "name"), ParentID: httpx.IntValue(body, "parent"),
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, minimum(output.Organization))
}

func (h *Handler) detail(c *gin.Context) {
	id, ok := httpx.PathInt(c, "id")
	if !ok {
		return
	}
	d, err := h.usecases.GetOrganizationUsecase.Run(c, app.GetOrganizationInput{OrganizationID: id})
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
	if err := h.usecases.RemoveOrganizationUsecase.Run(c, app.RemoveOrganizationInput{Actor: httpx.PrincipalOf(c), OrganizationID: id}); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) parents(c *gin.Context) {
	h.tree(c, func(ctx context.Context, id int64) ([]*domain.Organization, error) {
		output, err := h.usecases.ListParentOrganizationsUsecase.Run(ctx, app.ListParentOrganizationsInput{OrganizationID: id})
		return output.Organizations, err
	})
}

func (h *Handler) children(c *gin.Context) {
	h.tree(c, func(ctx context.Context, id int64) ([]*domain.Organization, error) {
		output, err := h.usecases.ListChildOrganizationsUsecase.Run(ctx, app.ListChildOrganizationsInput{OrganizationID: id})
		return output.Organizations, err
	})
}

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
