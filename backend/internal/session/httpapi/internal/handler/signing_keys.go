package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/httpapi/internal/errmap"
)

type SigningKeysUsecases struct {
	ListSigningKeysUsecase   *app.ListSigningKeysUsecase
	RevokeSigningKeyUsecase  *app.RevokeSigningKeyUsecase
	RotateSigningKeysUsecase *app.RotateSigningKeysUsecase
}

// SigningKeysHandler serves the administrators' operations on the standard-format signing keys
// under /api/v3/signing-keys (ADR-021 §6, ADR-018).
type SigningKeysHandler struct {
	usecases      SigningKeysUsecases
	requireSignIn gin.HandlerFunc
}

func NewSigningKeysHandler(usecases SigningKeysUsecases, requireSignIn gin.HandlerFunc) *SigningKeysHandler {
	return &SigningKeysHandler{usecases: usecases, requireSignIn: requireSignIn}
}

func (h *SigningKeysHandler) RegisterV3(v3 *gin.RouterGroup) {
	signingKeys := v3.Group("/signing-keys", h.requireSignIn)
	signingKeys.GET("", h.listSigningKeys)
	signingKeys.POST("/rotate", h.rotateSigningKeys)
	signingKeys.POST("/:kid/revoke", h.revokeSigningKey)
}

func (h *SigningKeysHandler) listSigningKeys(c *gin.Context) {
	output, err := h.usecases.ListSigningKeysUsecase.Run(c, app.ListSigningKeysInput{Actor: httpx.PrincipalOf(c)})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, signingKeyList(output.Keys))
}

func (h *SigningKeysHandler) revokeSigningKey(c *gin.Context) {
	output, err := h.usecases.RevokeSigningKeyUsecase.Run(c, app.RevokeSigningKeyInput{
		Actor: httpx.PrincipalOf(c), KeyID: c.Param("kid"),
	})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, signingKeyList(output.Keys))
}

func (h *SigningKeysHandler) rotateSigningKeys(c *gin.Context) {
	output, err := h.usecases.RotateSigningKeysUsecase.Run(c, app.RotateSigningKeysInput{Actor: httpx.PrincipalOf(c)})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, signingKeyList(output.Keys))
}

// signingKeyList never has the public key: the JWKS serves it.
func signingKeyList(keys []app.ListedSigningKey) gin.H {
	items := make([]gin.H, len(keys))
	for i, listed := range keys {
		key := listed.Key
		var revokedAt any // null unless revoked
		if at, revoked := key.RevokedAt(); revoked {
			revokedAt = httpx.Timestamp(at)
		}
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
	return gin.H{"items": items}
}
