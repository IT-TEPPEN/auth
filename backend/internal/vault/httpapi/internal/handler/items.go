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
	// GetExpiryNoticeUsecase tells, in every answer with items, whether each is expiring.
	GetExpiryNoticeUsecase *app.GetExpiryNoticeUsecase
	GetItemUsecase         *app.GetItemUsecase
	RegisterItemUsecase    *app.RegisterItemUsecase

	ReplaceSecretUsecase          *app.ReplaceSecretUsecase
	RotateSecretUsecase           *app.RotateSecretUsecase
	ChangeItemUsecase             *app.ChangeItemUsecase
	ChangeRotationIntervalUsecase *app.ChangeRotationIntervalUsecase
	SetItemActiveUsecase          *app.SetItemActiveUsecase
	DeleteItemUsecase             *app.DeleteItemUsecase

	ShareItemUsecase   *app.ShareItemUsecase
	UnshareItemUsecase *app.UnshareItemUsecase

	TakeOutItemUsecase         *app.TakeOutItemUsecase
	TakeOutMatchingItemUsecase *app.TakeOutMatchingItemUsecase
}

// ItemsHandler serves the items under /api/v3/secrets and their kinds (ADR-016 §1). Only a take-out
// carries a secret.
type ItemsHandler struct {
	usecases      ItemsUsecases
	requireSignIn gin.HandlerFunc
	// takeOut takes only a system user's access token for the secrets service's API (ADR-016 §8).
	takeOut gin.HandlerFunc
}

func NewItemsHandler(usecases ItemsUsecases, requireSignIn, takeOut gin.HandlerFunc) *ItemsHandler {
	return &ItemsHandler{usecases: usecases, requireSignIn: requireSignIn, takeOut: takeOut}
}

func (h *ItemsHandler) RegisterV3(v3 *gin.RouterGroup) {
	secrets := v3.Group("/secrets", h.requireSignIn)
	secrets.GET("", h.listItems)
	secrets.GET("/:id", h.getItem)
	secrets.POST("", h.registerItem)
	secrets.POST("/:id/versions", h.replaceSecret)
	secrets.POST("/:id/rotate", h.rotateSecret)
	secrets.PUT("/:id/rotation-interval", h.changeRotationInterval)
	secrets.PATCH("/:id", h.changeItem)
	secrets.POST("/:id/suspend", h.setItemActive(false))
	secrets.POST("/:id/resume", h.setItemActive(true))
	secrets.DELETE("/:id", h.deleteItem)
	secrets.PUT("/:id/shares/:group_id", h.shareItem)
	secrets.DELETE("/:id/shares/:group_id", h.unshareItem)
	v3.GET("/secret-kinds", h.requireSignIn, h.listItemKinds)
	v3.POST("/secrets/:id/take-out", h.takeOut, h.takeOutItem)
	v3.POST("/secrets/take-out", h.takeOut, h.takeOutMatchingItem)
}

func (h *ItemsHandler) takeOutItem(c *gin.Context) {
	output, err := h.usecases.TakeOutItemUsecase.Run(c, app.TakeOutItemInput{Actor: httpx.PrincipalOf(c), ItemID: c.Param("id")})
	h.respondTakenOut(c, output, err)
}

func (h *ItemsHandler) takeOutMatchingItem(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.TakeOutMatchingItemInput{Actor: httpx.PrincipalOf(c), Kind: body.String("kind", true), Attributes: body.StringMap("attributes")}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.TakeOutMatchingItemUsecase.Run(c, in)
	h.respondTakenOut(c, output, err)
}

// respondTakenOut answers no-store: only the caller keeps the secret, for max_age seconds.
func (h *ItemsHandler) respondTakenOut(c *gin.Context, output app.TakeOutItemOutput, err error) {
	if err != nil {
		errmap.Write(c, err)
		return
	}
	item := output.Item
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{
		"id":         item.ID().String(),
		"kind":       item.Kind().String(),
		"attributes": item.Attributes().Map(),
		"secrets":    output.Secret.Reveal(),
		"version":    item.Version(),
		"expires_at": timestampOrNil(item.ExpiresAt()),
		"max_age":    int(output.MaxAge.Seconds()),
	})
}

func (h *ItemsHandler) listItemKinds(c *gin.Context) {
	output := h.usecases.ListItemKindsUsecase.Run()
	kinds := make([]gin.H, len(output.Kinds))
	for i, kind := range output.Kinds {
		var fields gin.H
		if !kind.TakesAnyFields() {
			fields = gin.H{"attributes": kindFieldsBody(kind.AttributeFields()), "secrets": kindFieldsBody(kind.SecretFields())}
		}
		kinds[i] = gin.H{"kind": kind.String(), "label": kind.Label(), "description": kind.Description(), "rotatable": kind.Rotatable(), "fields": fields}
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
	h.respond(c, output.Item, err)
}

func (h *ItemsHandler) unshareItem(c *gin.Context) {
	output, err := h.usecases.UnshareItemUsecase.Run(c, app.UnshareItemInput{Actor: httpx.PrincipalOf(c), ItemID: c.Param("id"), GroupID: c.Param("group_id")})
	h.respond(c, output.Item, err)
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
	h.respond(c, output.Item, err)
}

func (h *ItemsHandler) rotateSecret(c *gin.Context) {
	output, err := h.usecases.RotateSecretUsecase.Run(c, app.RotateSecretInput{Actor: httpx.PrincipalOf(c), ItemID: c.Param("id")})
	h.respond(c, output.Item, err)
}

func (h *ItemsHandler) changeRotationInterval(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.ChangeRotationIntervalInput{Actor: httpx.PrincipalOf(c), ItemID: c.Param("id")}
	if body.Has("days") {
		days := body.Int("days", true)
		in.Days = &days
	}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.ChangeRotationIntervalUsecase.Run(c, in)
	h.respond(c, output.Item, err)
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
	h.respond(c, output.Item, err)
}

func (h *ItemsHandler) setItemActive(active bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		output, err := h.usecases.SetItemActiveUsecase.Run(c, app.SetItemActiveInput{Actor: httpx.PrincipalOf(c), ItemID: c.Param("id"), Active: active})
		h.respond(c, output.Item, err)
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
func (h *ItemsHandler) respond(c *gin.Context, item *domain.Item, err error) {
	if err != nil {
		errmap.Write(c, err)
		return
	}
	if bodies, ok := h.itemBodies(c, item); ok {
		c.JSON(http.StatusOK, bodies[0])
	}
}

// itemBodies shows the items with whether each is expiring now; it answers the error itself if the
// notice cannot be read.
func (h *ItemsHandler) itemBodies(c *gin.Context, items ...*domain.Item) ([]gin.H, bool) {
	output, err := h.usecases.GetExpiryNoticeUsecase.Run(c)
	if err != nil {
		errmap.Write(c, err)
		return nil, false
	}
	now := time.Now()
	bodies := make([]gin.H, len(items))
	for i, item := range items {
		bodies[i] = itemBody(item, output.Notice.StateOf(item.ExpiresAt(), now))
	}
	return bodies, true
}

func (h *ItemsHandler) listItems(c *gin.Context) {
	output, err := h.usecases.ListItemsUsecase.Run(c, app.ListItemsInput{Actor: httpx.PrincipalOf(c), GroupID: c.Query("group_id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	if items, ok := h.itemBodies(c, output.Items...); ok {
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

func (h *ItemsHandler) getItem(c *gin.Context) {
	output, err := h.usecases.GetItemUsecase.Run(c, app.GetItemInput{Actor: httpx.PrincipalOf(c), ItemID: c.Param("id")})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	if bodies, ok := h.itemBodies(c, output.Item); ok {
		c.JSON(http.StatusOK, bodies[0])
	}
}

func (h *ItemsHandler) registerItem(c *gin.Context) {
	body, ok := httpx.ReadBody(c)
	if !ok {
		return
	}
	in := app.RegisterItemInput{
		Actor:   httpx.PrincipalOf(c),
		GroupID: body.String("group_id", true), Kind: body.String("kind", true), Name: body.String("name", true),
		Tags: body.Strings("tags"), Usage: body.String("usage", true), Attributes: body.StringMap("attributes"),
		Secrets: body.StringMap("secrets"), ExpiresAt: body.Time("expires_at"),
	}
	if body.Answered(c) {
		return
	}
	output, err := h.usecases.RegisterItemUsecase.Run(c, in)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	if bodies, ok := h.itemBodies(c, output.Item); ok {
		c.Header("Location", httpx.V3Prefix+"/secrets/"+output.Item.ID().String())
		c.JSON(http.StatusCreated, bodies[0])
	}
}

// itemBody shows everything but the secret: the names of its fields are not shown either.
func itemBody(item *domain.Item, expiry domain.ExpiryState) gin.H {
	return gin.H{
		"id":                     item.ID().String(),
		"group_id":               item.GroupID().String(),
		"kind":                   item.Kind().String(),
		"name":                   item.Name().String(),
		"tags":                   domain.Tags(item.Tags()),
		"usage":                  item.Usage().String(),
		"attributes":             item.Attributes().Map(),
		"status":                 item.Status().String(),
		"version":                item.Version(),
		"expires_at":             timestampOrNil(item.ExpiresAt()),
		"expiry":                 expiry.String(),
		"rotation_interval_days": item.RotationInterval().Days(),
		"next_rotation_at":       timestampOrNil(item.NextRotationAt()),
		"rotation_failed_at":     timestampOrNil(item.RotationFailedAt()),
		"shares":                 sharesBody(item.Shares()),
		"created_at":             httpx.Timestamp(item.CreatedAt()),
		"updated_at":             httpx.Timestamp(item.UpdatedAt()),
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
