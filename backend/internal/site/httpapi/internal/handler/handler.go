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

type Usecases struct {
	ListSitesUsecase      *app.ListSitesUsecase
	AddSiteUsecase        *app.AddSiteUsecase
	DeleteSiteUsecase     *app.DeleteSiteUsecase
	FetchOpenGraphUsecase *app.FetchOpenGraphUsecase
}

// Guards are the middlewares from the session context.
type Guards struct {
	RequireSignIn gin.HandlerFunc
	// ReadSites takes an access token in the Authorization header, or a sign-in.
	ReadSites gin.HandlerFunc
}

type Handler struct {
	usecases Usecases
	guards   Guards
}

func NewHandler(usecases Usecases, guards Guards) *Handler {
	return &Handler{usecases: usecases, guards: guards}
}

func (h *Handler) Register(api *gin.RouterGroup) {
	api.GET("/sites", h.guards.ReadSites, h.list)
	signedIn := api.Group("", h.guards.RequireSignIn)
	signedIn.POST("/sites", h.add)
	signedIn.DELETE("/sites/:id", h.remove)
	signedIn.GET("/ogp", h.openGraph)
}

func (h *Handler) list(c *gin.Context) {
	output, err := h.usecases.ListSitesUsecase.Run(c)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, 0, len(output.Sites))
	for _, site := range output.Sites {
		items = append(items, siteResponse(site))
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) add(c *gin.Context) {
	body, ok := httpx.BindBody(c, httpx.Field{Name: "url", Nullable: true})
	if !ok {
		return
	}
	output, err := h.usecases.AddSiteUsecase.Run(c, app.AddSiteInput{Actor: httpx.PrincipalOf(c), URL: body["url"]})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, siteResponse(output.Site))
}

func (h *Handler) remove(c *gin.Context) {
	id, ok := httpx.PathInt(c, "id")
	if !ok {
		return
	}
	if err := h.usecases.DeleteSiteUsecase.Run(c, app.DeleteSiteInput{Actor: httpx.PrincipalOf(c), SiteID: id}); err != nil {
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
	output, err := h.usecases.FetchOpenGraphUsecase.Run(c, app.FetchOpenGraphInput{URL: url})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	openGraph := output.OpenGraph
	// og:type is read but not returned.
	c.JSON(http.StatusOK, gin.H{"open_graph": gin.H{
		"title": openGraph.Title, "description": openGraph.Description, "image": openGraph.Image, "site_name": openGraph.SiteName,
	}})
}

func siteResponse(site *domain.Site) gin.H {
	return gin.H{"id": site.ID().Int64(), "url": site.URL().String()}
}
