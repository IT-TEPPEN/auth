package handlers

import (
	"net/http"

	"github.com/IT-TEPPEN/auth/internal/config"
	"github.com/gin-gonic/gin"
)

type OIDCHandler struct {
	config *config.Config
}

func NewOIDCHandler(cfg *config.Config) *OIDCHandler {
	return &OIDCHandler{config: cfg}
}

// Configuration handles the OIDC discovery endpoint
// @Summary OIDC Discovery
// @Description Returns OIDC provider configuration
// @Tags oidc
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /.well-known/openid-configuration [get]
func (h *OIDCHandler) Configuration(c *gin.Context) {
	baseURL := "http://" + h.config.ServerHost + ":" + h.config.ServerPort

	config := map[string]interface{}{
		"issuer":                 baseURL,
		"authorization_endpoint": baseURL + "/api/v1/auth",
		"token_endpoint":         baseURL + "/api/v1/token",
		"userinfo_endpoint":      baseURL + "/api/v1/userinfo",
		"jwks_uri":               baseURL + "/.well-known/jwks.json",
		"end_session_endpoint":   baseURL + "/api/v1/logout",
		"scopes_supported": []string{
			"openid",
			"profile",
			"email",
		},
		"response_types_supported": []string{
			"code",
			"id_token",
			"code id_token",
		},
		"subject_types_supported": []string{
			"public",
		},
		"id_token_signing_alg_values_supported": []string{
			"RS256",
		},
		"token_endpoint_auth_methods_supported": []string{
			"client_secret_basic",
			"client_secret_post",
		},
		"claims_supported": []string{
			"sub",
			"iss",
			"aud",
			"exp",
			"iat",
			"nonce",
			"name",
			"email",
			"email_verified",
		},
	}

	c.JSON(http.StatusOK, config)
}

// JWKS handles the JSON Web Key Set endpoint
// @Summary JWKS endpoint
// @Description Returns JSON Web Key Set for token verification
// @Tags oidc
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /.well-known/jwks.json [get]
func (h *OIDCHandler) JWKS(c *gin.Context) {
	// TODO: Implement actual JWKS with real keys
	// For now, return empty key set
	jwks := map[string]interface{}{
		"keys": []map[string]interface{}{
			// TODO: Add actual public keys here
		},
	}

	c.JSON(http.StatusOK, jwks)
}
