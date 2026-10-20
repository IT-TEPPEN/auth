// サーバーを起動する。
//
//	server                         マイグレーションを適用し、管理者がいなければ作ってから、サーバーを起動する
//	server migrate                 マイグレーションだけを適用して終了する
//	server import-legacy [-dry-run] Python 版のデータベース（LEGACY_DATABASE_URL）からデータを移す
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/IT-TEPPEN/auth/internal/config"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/bootstrap"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/database"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/legacyimport"
	"github.com/IT-TEPPEN/auth/internal/interfaces/httpapi"
	"github.com/jackc/pgx/v5/pgxpool"
)

const dbConnectTimeout = 60 * time.Second

func main() {
	cfg := config.Load()
	ctx := context.Background()

	command := ""
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	pool := connectAndMigrate(ctx, cfg)
	defer pool.Close()

	switch command {
	case "":
		if _, err := bootstrap.EnsureAdmin(ctx, pool, cfg.AdminEmail, cfg.AdminPassword); err != nil {
			log.Fatalf("管理者を用意できません: %v", err)
		}
		serve(cfg)
	case "migrate":
		// マイグレーションは connectAndMigrate で済んでいる
	case "import-legacy":
		importLegacy(ctx, pool, os.Args[2:])
	default:
		log.Fatalf("不明なコマンドです: %s（migrate または import-legacy）", command)
	}
}

func connectAndMigrate(ctx context.Context, cfg config.Config) *pgxpool.Pool {
	pool, err := database.Connect(ctx, cfg.DatabaseURL, dbConnectTimeout)
	if err != nil {
		log.Fatal(err)
	}
	applied, err := database.Migrate(ctx, pool)
	if err != nil {
		log.Fatalf("マイグレーションに失敗しました: %v", err)
	}
	log.Printf("マイグレーション: 今回適用 %d 件", len(applied))
	return pool
}

func serve(cfg config.Config) {
	router := httpapi.NewRouter(cfg)
	log.Printf("Starting server on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func importLegacy(ctx context.Context, dst *pgxpool.Pool, args []string) {
	fs := flag.NewFlagSet("import-legacy", flag.ExitOnError)
	dryRun := fs.Bool("dry-run", false, "最後まで実行したうえで、移行先への書き込みを取り消す")
	from := fs.String("from", os.Getenv("LEGACY_DATABASE_URL"), "Python 版のデータベースの接続先（既定: LEGACY_DATABASE_URL）")
	_ = fs.Parse(args)

	src, err := database.Connect(ctx, *from, dbConnectTimeout)
	if err != nil {
		log.Fatalf("移行元: %v", err)
	}
	defer src.Close()

	report, err := legacyimport.Import(ctx, src, dst, legacyimport.Options{DryRun: *dryRun})
	if err != nil {
		log.Fatalf("データの移行に失敗しました（移行先は変更していません）: %v", err)
	}
	fmt.Print(report.String())
}
