// Package handler serves the vault context's endpoints.
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/vault/app"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
	"github.com/IT-TEPPEN/auth/internal/vault/httpapi/internal/errmap"
)

type ItemsUsecases struct {
	ListItemsUsecase    *app.ListItemsUsecase
	GetItemUsecase      *app.GetItemUsecase
	RegisterItemUsecase *app.RegisterItemUsecase
}

// ItemsHandler serves the items under /api/v3/secrets (ADR-016 §1). No answer carries a secret.
type ItemsHandler struct {
	usecases      ItemsUsecases
	requireSignIn gin.HandlerFunc
}

func NewItemsHandler(usecases ItemsUsecases, requireSignIn gin.HandlerFunc) *ItemsHandler {
	return &ItemsHandler{usecases: usecases, requireSignIn: requireSignIn}
}

func (h *ItemsHandler) RegisterV3(v3 *gin.RouterGroup) {
	secrets := v3.Group("/secrets", h.requireSignIn)
	secrets.GET("", h.listItems)
	secrets.GET("/:id", h.getItem)
	secrets.POST("", h.registerItem)
}

func (h *ItemsHandler) listItems(c *gin.Context) {
	output, err := h.usecases.ListItemsUsecase.Run(c, app.ListItemsInput{Actor: httpx.PrincipalOf(c), GroupID: c.Query("group_id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, len(output.Items))
	for i, item := range output.Items {
		items[i] = itemBody(item)
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *ItemsHandler) getItem(c *gin.Context) {
	output, err := h.usecases.GetItemUsecase.Run(c, app.GetItemInput{Actor: httpx.PrincipalOf(c), ItemID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, itemBody(output.Item))
}

func (h *ItemsHandler) registerItem(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := domain.ItemInput{
		GroupID: body.String("group_id", true), Kind: body.String("kind", true), Name: body.String("name", true),
		Tags: body.Strings("tags"), Usage: body.String("usage", true), Attributes: body.StringMap("attributes"),
		Secrets: body.StringMap("secrets"), ExpiresAt: body.Time("expires_at"),
	}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.RegisterItemUsecase.Run(c, app.RegisterItemInput{Actor: httpx.PrincipalOf(c), Item: in})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.Header("Location", httpx.V3Prefix+"/secrets/"+output.Item.ID().String())
	c.JSON(http.StatusCreated, itemBody(output.Item))
}

// itemBody shows everything but the secret: the names of its fields are not shown either.
func itemBody(item *domain.Item) gin.H {
	var expiresAt *string
	if at := item.ExpiresAt(); at != nil {
		s := httpx.Timestamp(*at)
		expiresAt = &s
	}
	return gin.H{
		"id":         item.ID().String(),
		"group_id":   item.GroupID().String(),
		"kind":       item.Kind().String(),
		"name":       item.Name().String(),
		"tags":       domain.Tags(item.Tags()),
		"usage":      item.Usage().String(),
		"attributes": item.Attributes().Map(),
		"status":     item.Status().String(),
		"version":    item.Version(),
		"expires_at": expiresAt,
		"created_at": httpx.Timestamp(item.CreatedAt()),
		"updated_at": httpx.Timestamp(item.UpdatedAt()),
	}
}
