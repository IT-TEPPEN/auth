// Package httpx holds HTTP helpers shared by the contexts' httpapi packages. It has no business knowledge.
package httpx

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

// New is separate from Run so that tests can build the router.
func New(cfg config.Config) (*gin.Engine, *gin.RouterGroup) {
	router := gin.New()
	// Handlers pass *gin.Context to use cases as their context.Context. Without this, it carries
	// neither the request's cancellation nor its deadline, so queries keep running after the client is gone.
	router.ContextWithFallback = true
	router.Use(gin.Logger(), gin.Recovery())
	// 405 for a known path with a wrong method, like FastAPI.
	router.HandleMethodNotAllowed = true
	router.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"detail": "Method Not Allowed"})
	})

	// Development health check.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "auth-server"})
	})

	api := router.Group("/api")
	// Same as the Python version. api-tester uses it to wait for the API.
	api.GET("/health-check", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Health Check O.K. (Go)"})
	})

	// Single-server setup: the built frontend is served too.
	if cfg.FrontendDir != "" {
		router.Static("/static", filepath.Join(cfg.FrontendDir, "static"))
		router.StaticFile("/", filepath.Join(cfg.FrontendDir, "index.html"))
	}

	router.NoRoute(func(c *gin.Context) {
		// Same JSON 404 as the Python version (FastAPI) under /api.
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"detail": "Not Found"})
			return
		}
		if cfg.FrontendDir == "" {
			c.Status(http.StatusNotFound)
			return
		}
		// Client-side routing.
		c.File(filepath.Join(cfg.FrontendDir, "index.html"))
	})

	return router, api
}
