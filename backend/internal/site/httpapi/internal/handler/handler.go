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
	service       *app.Service
	requireSignIn gin.HandlerFunc
}

// requireSignIn is the session context's middleware.
func NewHandler(service *app.Service, requireSignIn gin.HandlerFunc) *Handler {
	return &Handler{service: service, requireSignIn: requireSignIn}
}

// Every route needs sign-in, as in the Python version.
func (h *Handler) Register(api *gin.RouterGroup) {
	signedIn := api.Group("", h.requireSignIn)
	signedIn.GET("/sites", h.list)
	signedIn.POST("/sites", h.add)
	signedIn.DELETE("/sites/:id", h.remove)
	signedIn.GET("/ogp", h.openGraph)
}

func (h *Handler) list(c *gin.Context) {
	sites, err := h.service.List(c)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, 0, len(sites))
	for _, site := range sites {
		items = append(items, siteResponse(site))
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) add(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "url", Nullable: true})
	if !ok {
		return
	}
	site, err := h.service.Add(c, httpx.PrincipalOf(c), body["url"])
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, siteResponse(site))
}

func (h *Handler) remove(c *gin.Context) {
	id, ok := httpx.PathInt(c, "id")
	if !ok {
		return
	}
	if err := h.service.Delete(c, httpx.PrincipalOf(c), id); err != nil {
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
	openGraph, err := h.service.OpenGraph(c, url)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	// ResponseOgpSchema in the Python version (og:type is read but not returned).
	c.JSON(http.StatusOK, gin.H{"open_graph": gin.H{
		"title": openGraph.Title, "description": openGraph.Description, "image": openGraph.Image, "site_name": openGraph.SiteName,
	}})
}

func siteResponse(site *domain.Site) gin.H {
	return gin.H{"id": site.ID().Int64(), "url": site.URL().String()}
}
