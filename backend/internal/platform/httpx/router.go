// Package httpx は、HTTP の共通処理をまとめる（ルーターの土台、リクエストの形の確認、Cookie、エラーの書き出し）。
// 業務の知識は持たない。各コンテキストの httpapi が使う。
package httpx

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

// New は、ルーターの土台と、各コンテキストが API を登録する /api のグループを返す。
// テストからも呼べるよう、サーバーの起動（Run）とは分けている。
func New(cfg config.Config) (*gin.Engine, *gin.RouterGroup) {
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
	// 現行の Python 版と同じ GET /api/health-check。api-tester は API の起動確認にこれを使う
	api.GET("/health-check", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Health Check O.K. (Go)"})
	})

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

	return router, api
}
