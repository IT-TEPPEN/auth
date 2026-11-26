// Command server runs the API server.
//
//	server                          apply migrations, import the Python version's data if LEGACY_DATABASE_URL
//	                                is set and the database is empty, create the admin if missing, then serve
//	server migrate                  apply migrations and exit
//	server import-legacy [-dry-run] copy data from the Python version's database (LEGACY_DATABASE_URL)
//
// This is the composition root: the only place that wires contexts together (ADR-007).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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
	orghttp "github.com/IT-TEPPEN/auth/internal/organization/httpapi"
	orginfra "github.com/IT-TEPPEN/auth/internal/organization/infra"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
	sessionhttp "github.com/IT-TEPPEN/auth/internal/session/httpapi"
	sessioninfra "github.com/IT-TEPPEN/auth/internal/session/infra"
	siteapp "github.com/IT-TEPPEN/auth/internal/site/app"
	sitehttp "github.com/IT-TEPPEN/auth/internal/site/httpapi"
	siteinfra "github.com/IT-TEPPEN/auth/internal/site/infra"
	systemuserapp "github.com/IT-TEPPEN/auth/internal/systemuser/app"
	systemuserhttp "github.com/IT-TEPPEN/auth/internal/systemuser/httpapi"
	systemuserinfra "github.com/IT-TEPPEN/auth/internal/systemuser/infra"
)

const dbConnectTimeout = 60 * time.Second

func main() {
	cfg := config.Load()
	// SIGTERM (docker stop, Kubernetes) and Ctrl-C stop the server gracefully and roll back an import.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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
		// connectAndMigrate has already applied the migrations.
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

func serve(ctx context.Context, cfg config.Config, pool *pgxpool.Pool) {
	db := database.NewDB(pool)

	members := &memberReader{}
	organizations := orgapp.NewService(orgapp.Deps{
		Tx:            db,
		Locker:        db,
		Organizations: orginfra.NewOrganizations(db),
		History:       orginfra.NewNames(db),
		Members:       members,
	})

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
		Organizations:  organizationDirectory{organizations: organizations},
		AdminEmail:     cfg.AdminEmail,
	})
	members.accounts = accounts

	systemUsers := systemuserapp.NewService(systemuserapp.Deps{Tx: db, SystemUsers: systemuserinfra.NewSystemUsers(db)})

	tc := cfg.Token
	accessKeys := sessioninfra.NewKeys(pool, sessioninfra.AccessToken, tc.KeyLifespan, tc.AccessTokenLifetime)
	refreshKeys := sessioninfra.NewKeys(pool, sessioninfra.RefreshToken, tc.KeyLifespan, tc.RefreshTokenLifetime)
	sessionRepo := sessioninfra.NewSessions(db)
	temporaryTokens := sessioninfra.NewTemporaryTokens(db)
	sessions := sessionapp.NewService(sessionapp.Deps{
		Sessions:      sessionRepo,
		Subjects:      subjectReader{accounts: accounts, organizations: organizations},
		AccessTokens:  sessioninfra.NewManager(accessKeys, tc.Issuer, tc.AccessTokenLifetime),
		RefreshTokens: sessioninfra.NewManager(refreshKeys, tc.Issuer, tc.RefreshTokenLifetime),
		AccessKeys:    accessKeys,
		Listings:      sessionRepo,
		Applications:  sessiondomain.NewApplicationAllowlist(tc.AllowedApplicationHosts),

		SystemUsers:     systemUserDirectory{systemUsers: systemUsers},
		TemporaryTokens: temporaryTokens,
	})

	// Before EnsureAdmin, which would make the database non-empty.
	if cfg.LegacyDatabaseURL != "" {
		importOnStartup(ctx, cfg.LegacyDatabaseURL, pool)
	}

	// Startup tasks, as in the Python version.
	if _, err := accounts.EnsureAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		log.Fatalf("管理者を用意できません: %v", err)
	}
	if err := sessioninfra.DeleteExpiredKeys(ctx, pool); err != nil {
		log.Fatal(err)
	}
	if err := sessionRepo.DeleteExpired(ctx); err != nil {
		log.Fatal(err)
	}
	if err := temporaryTokens.DeleteExpired(ctx); err != nil {
		log.Fatal(err)
	}

	sites := siteapp.NewService(siteapp.Deps{Sites: siteinfra.NewSites(db), Pages: siteinfra.NewPageReader()})
	router := newRouter(cfg, services{
		accounts: accounts, sessions: sessions, organizations: organizations, sites: sites, systemUsers: systemUsers,
	})

	ln, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	log.Printf("Starting server on port %s", cfg.Port)
	if err := httpx.Serve(ctx, ln, router); err != nil {
		log.Fatalf("Server stopped with an error: %v", err)
	}
	log.Print("Server stopped")
}

type services struct {
	accounts      *accountapp.Service
	sessions      *sessionapp.Service
	organizations *orgapp.Service
	sites         *siteapp.Service
	systemUsers   *systemuserapp.Service
}

func newRouter(cfg config.Config, s services) http.Handler {
	router, api := httpx.New(cfg)
	sessionHandler := sessionhttp.NewHandler(s.sessions)
	sessionHandler.Register(api)
	accounthttp.NewHandler(s.accounts, sessionHandler, accounthttp.Guards{
		RequireSignIn:      sessionHandler.RequireSignIn(),
		RequireAccessToken: sessionHandler.RequireAccessToken(),
	}).Register(api)
	orghttp.NewHandler(s.organizations, sessionHandler.RequireSignIn()).Register(api)
	sitehttp.NewHandler(s.sites, sessionHandler.RequireSignIn()).Register(api)
	v2 := api.Group("/v2")
	sessionHandler.RegisterV2(v2)
	systemuserhttp.NewHandler(s.systemUsers, sessionHandler.RequireSignIn()).Register(v2)
	return router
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

// importOnStartup copies the Python version's data into an empty database. A failure writes nothing
// and stops the server, so that it never serves a half-imported or empty database by mistake.
func importOnStartup(ctx context.Context, from string, dst *pgxpool.Pool) {
	src, err := database.Connect(ctx, from, dbConnectTimeout)
	if err != nil {
		log.Fatalf("データの移行: 移行元（LEGACY_DATABASE_URL）に接続できません: %v", err)
	}
	defer src.Close()

	report, err := legacy.Import(ctx, src, dst, legacy.Options{})
	switch {
	case errors.Is(err, legacy.ErrTargetNotEmpty):
		log.Print("データの移行: 移行先にデータがあるため行いません（移行済み）。LEGACY_DATABASE_URL は外してかまいません")
	case err != nil:
		log.Fatalf("データの移行に失敗しました（移行先は変更していません）: %v", err)
	default:
		log.Printf("データの移行: Python 版のデータを移しました\n%s", report)
	}
}
