// Package handler serves the vault context's endpoints.
package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/vault/app"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
	"github.com/IT-TEPPEN/auth/internal/vault/httpapi/internal/errmap"
)

type ItemsUsecases struct {
	ListItemsUsecase     *app.ListItemsUsecase
	ListItemKindsUsecase *app.ListItemKindsUsecase
	GetItemUsecase       *app.GetItemUsecase
	RegisterItemUsecase  *app.RegisterItemUsecase

	ReplaceSecretUsecase *app.ReplaceSecretUsecase
	ChangeItemUsecase    *app.ChangeItemUsecase
	SetItemActiveUsecase *app.SetItemActiveUsecase
	DeleteItemUsecase    *app.DeleteItemUsecase

	ShareItemUsecase   *app.ShareItemUsecase
	UnshareItemUsecase *app.UnshareItemUsecase
}

// ItemsHandler serves the items under /api/v3/secrets and their kinds (ADR-016 §1). No answer
// carries a secret.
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
	secrets.POST("/:id/versions", h.replaceSecret)
	secrets.PATCH("/:id", h.changeItem)
	secrets.POST("/:id/suspend", h.setItemActive(false))
	secrets.POST("/:id/resume", h.setItemActive(true))
	secrets.DELETE("/:id", h.deleteItem)
	secrets.PUT("/:id/shares/:group_id", h.shareItem)
	secrets.DELETE("/:id/shares/:group_id", h.unshareItem)
	v3.GET("/secret-kinds", h.requireSignIn, h.listItemKinds)
}

func (h *ItemsHandler) listItemKinds(c *gin.Context) {
	output := h.usecases.ListItemKindsUsecase.Run()
	kinds := make([]gin.H, len(output.Kinds))
	for i, kind := range output.Kinds {
		var fields gin.H
		if !kind.TakesAnyFields() {
			fields = gin.H{"attributes": kindFieldsBody(kind.AttributeFields()), "secrets": kindFieldsBody(kind.SecretFields())}
		}
		kinds[i] = gin.H{"kind": kind.String(), "label": kind.Label(), "description": kind.Description(), "fields": fields}
	}
	c.JSON(http.StatusOK, gin.H{"items": kinds})
}

func kindFieldsBody(fields []domain.KindField) []gin.H {
	body := make([]gin.H, len(fields))
	for i, f := range fields {
		var initial *string
		if f.Initial() != "" {
			value := f.Initial()
			initial = &value
		}
		body[i] = gin.H{
			"name": f.Name(), "label": f.Label(), "required": f.Required(), "format": f.Format().String(),
			"initial": initial, "options": f.Options(), "multiple": f.Multiple(),
		}
	}
	return body
}

func (h *ItemsHandler) shareItem(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.ShareItemInput{Actor: httpx.PrincipalOf(c), ItemID: c.Param("id"), GroupID: c.Param("group_id"), ExpiresAt: body.Time("expires_at")}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.ShareItemUsecase.Run(c, in)
	respond(c, output.Item, err)
}

func (h *ItemsHandler) unshareItem(c *gin.Context) {
	output, err := h.usecases.UnshareItemUsecase.Run(c, app.UnshareItemInput{Actor: httpx.PrincipalOf(c), ItemID: c.Param("id"), GroupID: c.Param("group_id")})
	respond(c, output.Item, err)
}

func (h *ItemsHandler) replaceSecret(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.ReplaceSecretInput{Actor: httpx.PrincipalOf(c), ItemID: c.Param("id"), Secrets: body.StringMap("secrets"), ExpiresAt: body.Time("expires_at")}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.ReplaceSecretUsecase.Run(c, in)
	respond(c, output.Item, err)
}

func (h *ItemsHandler) changeItem(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.ChangeItemInput{Actor: httpx.PrincipalOf(c), ItemID: c.Param("id"), Usage: body.String("usage", true)}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.ChangeItemUsecase.Run(c, in)
	respond(c, output.Item, err)
}

func (h *ItemsHandler) setItemActive(active bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		output, err := h.usecases.SetItemActiveUsecase.Run(c, app.SetItemActiveInput{Actor: httpx.PrincipalOf(c), ItemID: c.Param("id"), Active: active})
		respond(c, output.Item, err)
	}
}

func (h *ItemsHandler) deleteItem(c *gin.Context) {
	if err := h.usecases.DeleteItemUsecase.Run(c, app.DeleteItemInput{Actor: httpx.PrincipalOf(c), ItemID: c.Param("id")}); err != nil {
		errmap.Write(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// respond answers a change with the item after it.
func respond(c *gin.Context, item *domain.Item, err error) {
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, itemBody(item))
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
		"expires_at": timestampOrNil(item.ExpiresAt()),
		"shares":     sharesBody(item.Shares()),
		"created_at": httpx.Timestamp(item.CreatedAt()),
		"updated_at": httpx.Timestamp(item.UpdatedAt()),
	}
}

func sharesBody(shares []domain.Share) []gin.H {
	body := make([]gin.H, len(shares))
	for i, share := range shares {
		body[i] = gin.H{"group_id": share.Group().String(), "expires_at": timestampOrNil(share.ExpiresAt()), "created_at": httpx.Timestamp(share.CreatedAt())}
	}
	return body
}

func timestampOrNil(at *time.Time) *string {
	if at == nil {
		return nil
	}
	s := httpx.Timestamp(*at)
	return &s
}
