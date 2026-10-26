// サーバーを起動する。
//
//	server                          マイグレーションを適用し、管理者がいなければ作ってから、サーバーを起動する
//	server migrate                  マイグレーションだけを適用して終了する
//	server import-legacy [-dry-run] Python 版のデータベース（LEGACY_DATABASE_URL）からデータを移す
//
// ここは組み立て（composition root）で、コンテキストどうしをつなぐのはここだけ（ADR-007）。
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/legacy"
	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/platform/mail"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	accounthttp "github.com/IT-TEPPEN/auth/internal/account/httpapi"
	accountinfra "github.com/IT-TEPPEN/auth/internal/account/infra"
	orgapp "github.com/IT-TEPPEN/auth/internal/organization/app"
	orginfra "github.com/IT-TEPPEN/auth/internal/organization/infra"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessionhttp "github.com/IT-TEPPEN/auth/internal/session/httpapi"
	sessioninfra "github.com/IT-TEPPEN/auth/internal/session/infra"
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
		serve(ctx, cfg, pool)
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

// serve は、各コンテキストを組み立ててサーバーを起動する。
func serve(ctx context.Context, cfg config.Config, pool *pgxpool.Pool) {
	db := database.NewDB(pool)

	// organization
	organizations := orgapp.NewService(orginfra.NewNames(db))

	// account
	accounts := accountapp.NewService(accountapp.Deps{
		Tx:             db,
		Locker:         db,
		Accounts:       accountinfra.NewAccounts(db),
		Attempts:       accountinfra.NewSignInAttempts(db),
		PasswordTokens: accountinfra.NewPasswordTokens(db),
		Codes:          accountinfra.NewVerificationCodes(db),
		Hasher:         accountinfra.Hasher{},
		Notifier:       accountinfra.NewMailNotifier(mail.NewSMTPSender(cfg.Mail)),
		APHost:         cfg.Mail.APHost,
	})

	// session
	tc := cfg.Token
	accessKeys := sessioninfra.NewKeys(pool, sessioninfra.AccessToken, tc.KeyLifespan, tc.AccessTokenLifetime)
	refreshKeys := sessioninfra.NewKeys(pool, sessioninfra.RefreshToken, tc.KeyLifespan, tc.RefreshTokenLifetime)
	sessionRepo := sessioninfra.NewSessions(db)
	sessions := sessionapp.NewService(sessionapp.Deps{
		Sessions:      sessionRepo,
		Subjects:      subjectReader{accounts: accounts, organizations: organizations},
		AccessTokens:  sessioninfra.NewManager(accessKeys, tc.Issuer, tc.AccessTokenLifetime),
		RefreshTokens: sessioninfra.NewManager(refreshKeys, tc.Issuer, tc.RefreshTokenLifetime),
		AccessKeys:    accessKeys,
	})

	// 起動時の処理（Python 版と同じ）
	if _, err := accounts.EnsureAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		log.Fatalf("管理者を用意できません: %v", err)
	}
	if err := sessioninfra.DeleteExpiredKeys(ctx, pool); err != nil {
		log.Fatal(err)
	}
	if err := sessionRepo.DeleteExpired(ctx); err != nil {
		log.Fatal(err)
	}

	// HTTP
	router, api := httpx.New(cfg)
	sessionHandler := sessionhttp.NewHandler(sessions)
	sessionHandler.Register(api)
	accounthttp.NewHandler(accounts, sessionHandler, accounthttp.Guards{
		RequireSignIn:      sessionHandler.RequireSignIn(),
		RequireAccessToken: sessionHandler.RequireAccessToken(),
	}).Register(api)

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

	report, err := legacy.Import(ctx, src, dst, legacy.Options{DryRun: *dryRun})
	if err != nil {
		log.Fatalf("データの移行に失敗しました（移行先は変更していません）: %v", err)
	}
	fmt.Print(report.String())
}
