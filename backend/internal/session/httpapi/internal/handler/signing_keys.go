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
	listSigningKeysUsecase *app.ListSigningKeysUsecase
	requireSignIn          gin.HandlerFunc
}

func NewSigningKeysHandler(listSigningKeysUsecase *app.ListSigningKeysUsecase, requireSignIn gin.HandlerFunc) *SigningKeysHandler {
	return &SigningKeysHandler{listSigningKeysUsecase: listSigningKeysUsecase, requireSignIn: requireSignIn}
}

func (h *SigningKeysHandler) RegisterV3(v3 *gin.RouterGroup) {
	signingKeys := v3.Group("/signing-keys", h.requireSignIn)
	signingKeys.GET("", h.listSigningKeys)
}

func (h *SigningKeysHandler) listSigningKeys(c *gin.Context) {
	output, err := h.listSigningKeysUsecase.Run(c, app.ListSigningKeysInput{Actor: httpx.PrincipalOf(c)})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	items := make([]gin.H, len(output.Keys))
	for i, listed := range output.Keys {
		key := listed.Key
		var revokedAt any // null unless revoked
		if at, revoked := key.RevokedAt(); revoked {
			revokedAt = httpx.Timestamp(at)
		}
		// The public key is not listed: the JWKS serves it.
		items[i] = gin.H{
			"kid":           key.ID().String(),
			"purpose":       key.Purpose().String(),
			"state":         listed.State.String(),
			"published_at":  httpx.Timestamp(key.PublishedAt()),
			"signing_from":  httpx.Timestamp(key.SigningFrom()),
			"signing_until": httpx.Timestamp(key.SigningUntil()),
			"retires_at":    httpx.Timestamp(key.RetiresAt()),
			"revoked_at":    revokedAt,
		}
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}
