// Package httpx holds HTTP helpers shared by the contexts' httpapi packages. It has no business knowledge.
package httpx

import (
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

// New is separate from Run so that tests can build the router. The handler answers like the
// Python version's framework around the routes (see fastapi.go); routes go on the returned group.
func New(cfg config.Config) (http.Handler, *gin.RouterGroup) {
	router := gin.New()
	// Handlers pass *gin.Context to use cases as their context.Context. Without this, it carries
	// neither the request's cancellation nor its deadline, so queries keep running after the client is gone.
	router.ContextWithFallback = true
	// Starlette redirects with 307 and an absolute URL instead (see noRoute).
	router.RedirectTrailingSlash = false
	router.Use(gin.Logger(), gin.CustomRecovery(recoverPanic), readBody)
	// 405 for a known path with a wrong method, like FastAPI.
	router.HandleMethodNotAllowed = true

	// Development health check.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "auth-server"})
	})

	api := router.Group("/api")
	// Same as the Python version apart from the name. api-tester uses it to wait for the API.
	api.GET("/health-check", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Health Check O.K. (Go)"})
	})

	// Single-server setup: the built frontend is served too, at "/" instead of the redirect to /docs.
	var frontend gin.HandlerFunc
	if cfg.FrontendDir != "" {
		router.Static("/static", filepath.Join(cfg.FrontendDir, "static"))
		router.StaticFile("/", filepath.Join(cfg.FrontendDir, "index.html"))
		// Client-side routing.
		index := filepath.Join(cfg.FrontendDir, "index.html")
		frontend = func(c *gin.Context) { c.File(index) }
	}
	registerDocuments(router, cfg.FrontendDir != "")
	router.NoRoute(noRoute(frontend))
	router.NoMethod(noMethod(frontend))

	return &app{engine: router, cors: newCORSPolicy(cfg.CORSAllowedOrigins)}, api
}
