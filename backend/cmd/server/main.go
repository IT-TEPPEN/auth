// Command server runs the API server.
//
//	server          apply migrations, create the admin if missing, then serve
//	server migrate  apply migrations and exit
//
// This is the composition root: the only place that wires contexts together (ADR-007).
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/platform/logging"
	"github.com/IT-TEPPEN/auth/internal/platform/mail"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	accounthttp "github.com/IT-TEPPEN/auth/internal/account/httpapi"
	accountinfra "github.com/IT-TEPPEN/auth/internal/account/infra"
	auditapp "github.com/IT-TEPPEN/auth/internal/audit/app"
	audithttp "github.com/IT-TEPPEN/auth/internal/audit/httpapi"
	auditinfra "github.com/IT-TEPPEN/auth/internal/audit/infra"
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
	systemuserhttp "github.com/IT-TEPPEN/auth/internal/systemuser/httpapi"
)

const dbConnectTimeout = 60 * time.Second

func main() {
	cfg := config.Load()
	format, err := logging.ParseFormat(cfg.LogFormat)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// Also routes the standard "log" package (used by libraries) through the same handler.
	slog.SetDefault(logging.New(os.Stdout, format))
	if err := cfg.Check(); err != nil {
		fatal("設定が正しくありません", errAttr(err))
	}
	if cfg.IsDevelopment() {
		slog.Warn("開発環境の設定（APP_ENV=development）で動いています。本番では使わないでください", slog.String("app_env", cfg.Env))
	}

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
	default:
		fatal("不明なコマンドです（migrate のみ）", slog.String("command", command))
	}
}

func connectAndMigrate(ctx context.Context, cfg config.Config) *pgxpool.Pool {
	pool, err := database.Connect(ctx, cfg.DatabaseURL, dbConnectTimeout)
	if err != nil {
		fatal("データベースに接続できません", errAttr(err))
	}
	applied, err := database.Migrate(ctx, pool)
	if err != nil {
		fatal("マイグレーションに失敗しました", errAttr(err))
	}
	slog.Info(fmt.Sprintf("マイグレーション: 今回適用 %d 件", len(applied)), slog.Int("applied", len(applied)))
	return pool
}

func serve(ctx context.Context, cfg config.Config, pool *pgxpool.Pool) {
	router, err := newApp(ctx, cfg, pool, mail.NewSMTPSender(cfg.Mail))
	if err != nil {
		fatal("起動の準備に失敗しました", errAttr(err))
	}

	ln, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		fatal("Failed to start server", errAttr(err))
	}
	slog.Info("Starting server on port "+cfg.Port, slog.String("port", cfg.Port))
	if err := httpx.Serve(ctx, ln, router); err != nil {
		fatal("Server stopped with an error", errAttr(err))
	}
	slog.Info("Server stopped")
}

// newApp wires the contexts and runs the startup tasks. Tests pass their own mail sender.
func newApp(ctx context.Context, cfg config.Config, pool *pgxpool.Pool, sender mail.Sender) (http.Handler, error) {
	db := database.NewDB(pool)
	auditLog := auditinfra.NewWriter(db)

	members := &memberReader{}
	organizations := orgapp.NewService(orgapp.Deps{
		Tx:            db,
		Audit:         auditLog,
		Locker:        db,
		Organizations: orginfra.NewOrganizations(db),
		History:       orginfra.NewNames(db),
		Members:       members,
	})

	revoker := &sessionRevoker{}
	managed := &managedSystemUsers{}
	accounts := accountapp.NewService(accountapp.Deps{
		Tx:             db,
		Locker:         db,
		Accounts:       accountinfra.NewAccounts(db),
		Attempts:       accountinfra.NewSignInAttempts(db),
		PasswordTokens: accountinfra.NewPasswordTokens(db),
		Codes:          accountinfra.NewVerificationCodes(db),
		Hasher:         accountinfra.Hasher{},
		Notifier:       accountinfra.NewMailNotifier(sender),
		Audit:          auditLog,
		APHost:         cfg.Mail.APHost,
		Organizations:  organizationDirectory{organizations: organizations},
		Sessions:       revoker,
		SystemUsers:    managed,
		AdminEmail:     cfg.AdminEmail,
	})
	members.accounts = accounts

	systemUserUsecases := newSystemUserUsecases(db, auditLog, accountReader{accounts: accounts})
	managed.listSolelyManagedSystemUsersUsecase = systemUserUsecases.listSolelyManagedSystemUsersUsecase
	managed.setSystemUserActiveUsecase = systemUserUsecases.httpUsecases.SetSystemUserActiveUsecase
	managed.deleteSystemUserWithAccessKeysUsecase = systemUserUsecases.deleteSystemUserWithAccessKeysUsecase
	managed.removeManagerFromAllSystemUsersUsecase = systemUserUsecases.removeManagerFromAllSystemUsersUsecase

	tc := cfg.Token
	accessKeys := sessioninfra.NewKeys(pool, sessioninfra.AccessToken, tc.KeyLifespan, tc.AccessTokenLifetime)
	refreshKeys := sessioninfra.NewKeys(pool, sessioninfra.RefreshToken, tc.KeyLifespan, tc.RefreshTokenLifetime)
	sessionRepo := sessioninfra.NewSessions(db)
	temporaryTokens := sessioninfra.NewTemporaryTokens(db)
	sessions := sessionapp.NewService(sessionapp.Deps{
		Tx:            db,
		Audit:         auditLog,
		Sessions:      sessionRepo,
		Subjects:      subjectReader{accounts: accounts, organizations: organizations},
		AccessTokens:  sessioninfra.NewManager(accessKeys, tc.Issuer, tc.AccessTokenLifetime),
		RefreshTokens: sessioninfra.NewManager(refreshKeys, tc.Issuer, tc.RefreshTokenLifetime),
		AccessKeys:    accessKeys,
		Listings:      sessionRepo,
		Applications:  sessiondomain.NewApplicationAllowlist(tc.AllowedApplicationHosts),

		SystemUsers: systemUserDirectory{
			authenticateAccessKeyUsecase: systemUserUsecases.authenticateAccessKeyUsecase,
			getSystemUserUsecase:         systemUserUsecases.httpUsecases.GetSystemUserUsecase,
		},
		TemporaryTokens: temporaryTokens,
	})
	revoker.sessions = sessions

	// Startup tasks, as in the Python version.
	if _, err := accounts.EnsureAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		return nil, fmt.Errorf("管理者を用意できません: %w", err)
	}
	if err := sessioninfra.DeleteExpiredKeys(ctx, pool); err != nil {
		return nil, fmt.Errorf("期限切れの署名の鍵を削除できません: %w", err)
	}
	if err := sessionRepo.DeleteExpired(ctx); err != nil {
		return nil, fmt.Errorf("期限切れのセッションを削除できません: %w", err)
	}
	if err := temporaryTokens.DeleteExpired(ctx); err != nil {
		return nil, fmt.Errorf("期限切れの一時トークンを削除できません: %w", err)
	}

	sites := siteapp.NewService(siteapp.Deps{
		TransactorPort: db, AuditLogPort: auditLog,
		SiteRepository: siteinfra.NewPostgresSiteRepository(db), PageReaderPort: siteinfra.NewOGPPageReader(),
	})
	auditEvents := auditapp.NewService(auditapp.Deps{
		Events: auditinfra.NewReader(db), Audit: auditLog, Users: userDirectory{accounts: accounts},
	})
	return newRouter(cfg, services{
		accounts: accounts, sessions: sessions, organizations: organizations, sites: sites, systemUserHTTPUsecases: systemUserUsecases.httpUsecases,
		auditEvents: auditEvents, auditLog: auditLog,
		listSigningKeysUsecase: sessionapp.NewListSigningKeysUsecase(sessionapp.ListSigningKeysDeps{SigningKeyRepository: sessioninfra.NewSigningKeyRepository(db)}),
	}), nil
}

type services struct {
	accounts      *accountapp.Service
	sessions      *sessionapp.Service
	organizations *orgapp.Service
	sites         *siteapp.Service
	auditEvents   *auditapp.Service
	auditLog      httpx.AuditLog

	systemUserHTTPUsecases systemuserhttp.Usecases
	listSigningKeysUsecase *sessionapp.ListSigningKeysUsecase
}

func newRouter(cfg config.Config, s services) http.Handler {
	router, api := httpx.New(cfg, s.auditLog)
	sessionHandler := sessionhttp.NewHandler(s.sessions)
	sessionHandler.Register(api)
	accounthttp.NewHandler(s.accounts, sessionHandler, accounthttp.Guards{
		RequireSignIn:      sessionHandler.RequireSignIn(),
		RequireAccessToken: sessionHandler.RequireAccessToken(),
	}).Register(api)
	orghttp.NewHandler(s.organizations, sessionHandler.RequireSignIn()).Register(api)
	sitehttp.NewHandler(s.sites, sessionHandler.RequireSignIn()).Register(api)
	auditHandler := audithttp.NewHandler(s.auditEvents, sessionHandler.RequireSignIn())
	auditHandler.Register(api)
	v2 := api.Group("/v2")
	sessionHandler.RegisterV2(v2)
	systemuserhttp.NewHandler(s.systemUserHTTPUsecases, sessionHandler.RequireSignIn()).Register(v2)
	// New APIs go under /api/v3 (ADR-018).
	v3 := api.Group("/v3")
	auditHandler.RegisterV3(v3)
	sessionhttp.NewSigningKeysHandler(s.listSigningKeysUsecase, sessionHandler.RequireSignIn()).RegisterV3(v3)
	return router
}

func fatal(msg string, attrs ...slog.Attr) {
	slog.LogAttrs(context.Background(), slog.LevelError, msg, attrs...)
	os.Exit(1)
}

func errAttr(err error) slog.Attr { return slog.Any("error", err) }
