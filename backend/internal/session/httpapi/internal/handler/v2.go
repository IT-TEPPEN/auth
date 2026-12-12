package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/httpapi/internal/errmap"
)

// RegisterV2 takes the /api/v2 group: tokens for system users.
func (h *Handler) RegisterV2(v2 *gin.RouterGroup) {
	v2.POST("/tokens", h.issueForSystemUser)
	v2.POST("/temporary-tokens", h.issueTemporaryToken)
}

const invalidAuthorization = "Invalid Authorization header format"

// credentials reads "<scheme> <value>" like the Python version: the value is the second word.
func credentials(header, scheme string) (string, bool) {
	if !strings.HasPrefix(header, scheme+" ") {
		return "", false
	}
	return strings.Split(header, " ")[1], true
}

// issueForSystemUser takes grant_type "access_key" (Basic <access key>) or "refresh_token" (Bearer <refresh token>).
func (h *Handler) issueForSystemUser(c *gin.Context) {
	header := c.GetHeader("Authorization")
	if header == "" {
		// FastAPI's APIKeyHeader, checked before the body.
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"detail": "Not authenticated"})
		return
	}
	body, ok := httpx.BindBody(c, httpx.Field{Name: "grant_type", Required: true})
	if !ok {
		return
	}
	var (
		scheme string
		issue  = h.issueSystemUserTokens
	)
	switch httpx.Value(body, "grant_type") {
	case "access_key":
		scheme = "Basic"
	case "refresh_token":
		scheme, issue = "Bearer", h.refreshSystemUserTokens
	default:
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"detail": "Invalid grant_type"})
		return
	}
	value, ok := credentials(header, scheme)
	if !ok {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"detail": invalidAuthorization})
		return
	}
	tokens, err := issue(c, value)
	if err != nil {
		errmap.Write(c, err)
		return
	}
	// expires_in is 300 whatever the access token's lifetime, as in the Python version.
	c.JSON(http.StatusCreated, gin.H{
		"access_token": tokens.AccessToken, "refresh_token": tokens.RefreshToken, "expires_in": 300, "token_type": "Bearer",
	})
}

func (h *Handler) issueTemporaryToken(c *gin.Context) {
	header := c.GetHeader("Authorization")
	_, cookieErr := c.Cookie("access_token")
	switch {
	case header == "" && cookieErr != nil:
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"detail": "Authorization header or access token cookie is required"})
		return
	case header == "":
		// Temporary tokens for users are not designed yet: the Python version answers 500 here
		// (its response lacks expired_at).
		c.AbortWithStatusJSON(http.StatusNotImplemented, gin.H{"detail": "Not Implemented"})
		return
	}
	key, ok := credentials(header, "Basic")
	if !ok {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"detail": invalidAuthorization})
		return
	}
	t, err := h.usecases.IssueTemporaryTokenUsecase.Run(c, app.IssueTemporaryTokenInput{AccessKey: key})
	if err != nil {
		errmap.Write(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"temporary_token": t.Token, "expired_at": httpx.Timestamp(t.ExpiresAt),
	})
}

func (h *Handler) issueSystemUserTokens(c *gin.Context, accessKey string) (*app.SystemTokens, error) {
	output, err := h.usecases.IssueSystemUserTokensUsecase.Run(c, app.IssueSystemUserTokensInput{AccessKey: accessKey})
	return output.Tokens, err
}

func (h *Handler) refreshSystemUserTokens(c *gin.Context, refreshToken string) (*app.SystemTokens, error) {
	output, err := h.usecases.RefreshSystemUserTokensUsecase.Run(c, app.RefreshSystemUserTokensInput{RefreshToken: refreshToken})
	return output.Tokens, err
}
