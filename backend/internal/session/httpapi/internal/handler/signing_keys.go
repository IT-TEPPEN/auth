package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/httpapi/internal/errmap"
)

// SigningKeysHandler serves the administrators' operations on the standard-format signing keys
// under /api/v3/signing-keys (ADR-021 §6, ADR-018).
type SigningKeysHandler struct {
	list          *app.ListSigningKeysUsecase
	requireSignIn gin.HandlerFunc
}

func NewSigningKeysHandler(list *app.ListSigningKeysUsecase, requireSignIn gin.HandlerFunc) *SigningKeysHandler {
	return &SigningKeysHandler{list: list, requireSignIn: requireSignIn}
}

func (h *SigningKeysHandler) RegisterV3(v3 *gin.RouterGroup) {
	g := v3.Group("/signing-keys", h.requireSignIn)
	g.GET("", h.listKeys)
}

func (h *SigningKeysHandler) listKeys(c *gin.Context) {
	out, err := h.list.Run(c, app.ListSigningKeysInput{Actor: httpx.PrincipalOf(c)})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, len(out.Keys))
	for i, l := range out.Keys {
		k := l.Key
		var revokedAt any // null unless revoked
		if at, ok := k.RevokedAt(); ok {
			revokedAt = httpx.Timestamp(at)
		}
		// The public key is not listed: the JWKS serves it.
		items[i] = gin.H{
			"kid":           k.ID().String(),
			"purpose":       k.Purpose().String(),
			"state":         l.State.String(),
			"published_at":  httpx.Timestamp(k.PublishedAt()),
			"signing_from":  httpx.Timestamp(k.SigningFrom()),
			"signing_until": httpx.Timestamp(k.SigningUntil()),
			"retires_at":    httpx.Timestamp(k.RetiresAt()),
			"revoked_at":    revokedAt,
		}
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}
