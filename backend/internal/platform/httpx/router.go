// Package httpx holds HTTP helpers shared by the contexts' httpapi packages. It has no business knowledge.
package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

// Groups are where the contexts put their routes.
type Groups struct {
	API    *gin.RouterGroup // /api
	OAuth2 *gin.RouterGroup // /oauth2
	// WellKnown is /.well-known, for the OIDC discovery document and the JWKS (ADR-010 §4).
	WellKnown *gin.RouterGroup
}

// New is separate from Run so that tests can build the router. Around the routes, the handler
// answers as fastapi.go describes.
func New(cfg config.Config, auditLog AuditLog) (http.Handler, Groups) {
	router := gin.New()
	// Handlers pass *gin.Context to use cases as their context.Context. Without this, it carries
	// neither the request's cancellation nor its deadline, so queries keep running after the client is gone.
	router.ContextWithFallback = true
	// Starlette redirects with 307 and an absolute URL instead (see noRoute).
	router.RedirectTrailingSlash = false
	router.Use(requestID, requestLog, gin.CustomRecovery(recoverPanic), withAuditLog(auditLog), readBody)
	if cfg.OIDC.Enabled {
		router.Use(denyFraming) // the consent screen (ADR-026 §5)
	}
	// 405 for a known path with a wrong method, like FastAPI.
	router.HandleMethodNotAllowed = true

	// Development health check.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "auth-server"})
	})

	api := router.Group("/api")
	// apitest uses it to wait for the API.
	api.GET("/health-check", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Health Check O.K. (Go)"})
	})

	// Single-server setup: the built frontend is served too, at "/" instead of the redirect to /docs.
	var frontend gin.HandlerFunc
	if cfg.FrontendDir != "" {
		frontend = spaHandler(cfg.FrontendDir)
		router.GET("/", frontend)
	}
	registerDocuments(router, cfg.FrontendDir != "")
	document := v3DocumentFor(cfg)
	registerV3Document(router, document)
	routes := func() gin.RoutesInfo { return router.Routes() }
	router.NoRoute(noRoute(frontend, routes))
	router.NoMethod(noMethod(frontend, routes))

	groups := Groups{API: api, OAuth2: router.Group("/oauth2"), WellKnown: router.Group("/.well-known")}
	return &app{engine: router, cors: newCORSPolicy(cfg.CORSAllowedOrigins), v3Document: document}, groups
}
