// Package httpapi は HTTP API のルーティングを組み立てる。
package httpapi

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/application/auth"
	"github.com/IT-TEPPEN/auth/internal/config"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/token"
)

// Services は、API が使う処理。nil の項目の API は登録しない（ルーティングだけのテスト用）。
type Services struct {
	Auth *auth.Service
	// AccessKeys はアクセストークンの署名鍵（JWKS で公開する）。
	AccessKeys *token.Keys
}

// NewRouter は、API とフロントエンドの配信をまとめたルーターを返す。
// テストからも呼べるよう、サーバーの起動（Run）とは分けている。
func NewRouter(cfg config.Config, svc Services) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	// FastAPI と同じく、パスはあるがメソッドが違うときは 405 にする
	router.HandleMethodNotAllowed = true
	router.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"detail": "Method Not Allowed"})
	})

	// 既存の開発用ヘルスチェック
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "auth-server"})
	})

	api := router.Group("/api")
	api.GET("/health-check", healthCheck)
	if svc.Auth != nil {
		(&authHandler{svc: svc.Auth}).register(api)
	}
	if svc.AccessKeys != nil {
		api.GET("/tokens/jwks", jwksHandler(svc.AccessKeys))
	}

	// 単一サーバー構成のため、ビルド済みのフロントエンドも配信する
	if cfg.FrontendDir != "" {
		router.Static("/static", filepath.Join(cfg.FrontendDir, "static"))
		router.StaticFile("/", filepath.Join(cfg.FrontendDir, "index.html"))
	}

	router.NoRoute(func(c *gin.Context) {
		// API のパスは、現行の Python 版（FastAPI）と同じ形の JSON で 404 を返す
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"detail": "Not Found"})
			return
		}
		if cfg.FrontendDir == "" {
			c.Status(http.StatusNotFound)
			return
		}
		// クライアント側のルーティングのため、それ以外は index.html を返す
		c.File(filepath.Join(cfg.FrontendDir, "index.html"))
	})

	return router
}

// healthCheck は、現行の Python 版と同じ GET /api/health-check。
// api-tester は API の起動確認にこれを使う。
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Health Check O.K. (Go)"})
}

// jwksHandler は、アクセストークンを検証するための公開鍵（JWKS）を返す。
func jwksHandler(keys *token.Keys) gin.HandlerFunc {
	return func(c *gin.Context) {
		jwks, err := keys.JWKS(c)
		if err != nil {
			writeError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"keys": jwks})
	}
}
