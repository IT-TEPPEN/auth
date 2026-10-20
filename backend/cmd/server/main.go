// サーバーを起動する。
//
//	server          マイグレーションを適用してから、サーバーを起動する（Python 版と同じ動き）
//	server migrate  マイグレーションだけを適用して終了する
package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/IT-TEPPEN/auth/internal/config"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/database"
	"github.com/IT-TEPPEN/auth/internal/interfaces/httpapi"
)

const dbConnectTimeout = 60 * time.Second

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := database.Connect(ctx, cfg.DatabaseURL, dbConnectTimeout)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	applied, err := database.Migrate(ctx, pool)
	if err != nil {
		log.Fatalf("マイグレーションに失敗しました: %v", err)
	}
	current, err := database.CurrentRevision(ctx, pool)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("データベースのリビジョン: %s（今回適用: %d 件）", current, len(applied))

	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		return
	}

	router := httpapi.NewRouter(cfg)
	log.Printf("Starting server on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
