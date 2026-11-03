// Package handler serves /api/sites and /api/ogp. It may import errmap and other layers' entry points only.
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/site/app"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
	"github.com/IT-TEPPEN/auth/internal/site/httpapi/internal/errmap"
)

type Handler struct {
	svc           *app.Service
	requireSignIn gin.HandlerFunc
}

// requireSignIn is the session context's middleware.
func NewHandler(svc *app.Service, requireSignIn gin.HandlerFunc) *Handler {
	return &Handler{svc: svc, requireSignIn: requireSignIn}
}

// Every route needs sign-in, as in the Python version.
func (h *Handler) Register(api *gin.RouterGroup) {
	g := api.Group("", h.requireSignIn)
	g.GET("/sites", h.list)
	g.POST("/sites", h.add)
	g.DELETE("/sites/:id", h.remove)
	g.GET("/ogp", h.openGraph)
}

func actor(c *gin.Context) app.Actor {
	p := httpx.PrincipalOf(c)
	return app.Actor{AccountID: p.AccountID, IsAdmin: p.IsAdmin}
}

func (h *Handler) list(c *gin.Context) {
	sites, err := h.svc.List(c)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	out := make([]gin.H, 0, len(sites))
	for _, s := range sites {
		out = append(out, siteResponse(s))
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) add(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "url", Nullable: true})
	if !ok {
		return
	}
	s, err := h.svc.Add(c, actor(c), body["url"])
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, siteResponse(s))
}

func (h *Handler) remove(c *gin.Context) {
	id, ok := httpx.PathInt(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c, actor(c), id); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) openGraph(c *gin.Context) {
	url, ok := httpx.QueryRequired(c, "url")
	if !ok {
		return
	}
	og, err := h.svc.OpenGraph(c, url)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	// ResponseOgpSchema in the Python version (og:type is read but not returned).
	c.JSON(http.StatusOK, gin.H{"open_graph": gin.H{
		"title": og.Title, "description": og.Description, "image": og.Image, "site_name": og.SiteName,
	}})
}

func siteResponse(s *domain.Site) gin.H {
	return gin.H{"id": s.ID().Int64(), "url": s.URL().String()}
}
