package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/IT-TEPPEN/auth/internal/config"
	"github.com/IT-TEPPEN/auth/internal/database"
	"github.com/IT-TEPPEN/auth/internal/handlers"
	"github.com/IT-TEPPEN/auth/internal/middleware"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title OIDC Auth API
// @version 1.0
// @description OpenID Connect authentication server
// @contact.name API Support
// @contact.email support@auth.local
// @host localhost:8080
// @BasePath /
func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Gin router
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Middleware
	router.Use(middleware.CORS())
	router.Use(middleware.Logger())
	router.Use(middleware.Recovery())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"service": "auth-server",
		})
	})

	// API routes
	api := router.Group("/api")
	{
		// V1 API routes
		v1 := api.Group("/v1")
		{
			authHandler := handlers.NewAuthHandler(db)
			
			// OIDC endpoints as per ADR-001
			v1.GET("/auth", authHandler.Authorize)
			v1.POST("/token", authHandler.Token)
			v1.GET("/userinfo", authHandler.UserInfo)
			v1.POST("/logout", authHandler.Logout)
		}
	}

	// Well-known endpoints (no versioning as per ADR-001)
	wellKnown := router.Group("/.well-known")
	{
		oidcHandler := handlers.NewOIDCHandler(cfg)
		wellKnown.GET("/openid-configuration", oidcHandler.Configuration)
		wellKnown.GET("/jwks.json", oidcHandler.JWKS)
	}

	// Swagger documentation
	if cfg.Environment != "production" {
		router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	// Serve static files (React frontend) for single server deployment
	router.Static("/static", "./frontend/dist/static")
	router.StaticFile("/", "./frontend/dist/index.html")
	router.NoRoute(func(c *gin.Context) {
		// Serve React app for client-side routing
		c.File("./frontend/dist/index.html")
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}