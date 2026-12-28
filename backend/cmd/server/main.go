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
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/platform/logging"
	"github.com/IT-TEPPEN/auth/internal/platform/mail"

	accountapp "github.com/IT-TEPPEN/auth/internal/account/app"
	accounthttp "github.com/IT-TEPPEN/auth/internal/account/httpapi"
	accountinfra "github.com/IT-TEPPEN/auth/internal/account/infra"
	auditapp "github.com/IT-TEPPEN/auth/internal/audit/app"
	audithttp "github.com/IT-TEPPEN/auth/internal/audit/httpapi"
	auditinfra "github.com/IT-TEPPEN/auth/internal/audit/infra"
	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	clientdomain "github.com/IT-TEPPEN/auth/internal/client/domain"
	clienthttp "github.com/IT-TEPPEN/auth/internal/client/httpapi"
	clientinfra "github.com/IT-TEPPEN/auth/internal/client/infra"
	grouphttp "github.com/IT-TEPPEN/auth/internal/group/httpapi"
	orghttp "github.com/IT-TEPPEN/auth/internal/organization/httpapi"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
	sessionhttp "github.com/IT-TEPPEN/auth/internal/session/httpapi"
	sessioninfra "github.com/IT-TEPPEN/auth/internal/session/infra"
	sitehttp "github.com/IT-TEPPEN/auth/internal/site/httpapi"
	systemuserhttp "github.com/IT-TEPPEN/auth/internal/systemuser/httpapi"
	vaulthttp "github.com/IT-TEPPEN/auth/internal/vault/httpapi"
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
	auditLog := auditinfra.NewPostgresAuditLog(db)

	members := &memberReader{}
	organizationUsecases := newOrganizationUsecases(db, auditLog, members)

	refreshSessions := sessioninfra.NewPostgresRefreshSessionRepository(db, auditLog)
	signIns := sessioninfra.NewPostgresSignInRepository(db)
	revoker := sessionRevoker{revokeAllSessionsInternalUsecase: sessionapp.NewRevokeAllSessionsInternalUsecase(sessionapp.RevokeAllSessionsInternalDeps{
		RefreshSessionRepository: refreshSessions, SignInRepository: signIns,
	})}
	managed := &managedSystemUsers{}
	managedGroups := &managedGroups{}
	managedApps := &managedApps{}
	accountRepository := accountinfra.NewPostgresAccountRepository(db, auditLog)
	organizations := organizationDirectory{
		checkOrganizationExistsInternalUsecase: organizationUsecases.checkOrganizationExistsInternalUsecase,
		listOrganizationNamesInternalUsecase:   organizationUsecases.listOrganizationNamesInternalUsecase,
	}
	ports := accountPorts{
		accounts:      accountRepository,
		attempts:      accountinfra.NewPostgresSignInAttemptRepository(db),
		hasher:        accountinfra.Argon2PasswordHasher{},
		notifier:      accountinfra.NewMailNotifier(sender),
		auditLog:      auditLog,
		organizations: organizations,
		sessions:      revoker,
		systemUsers:   managed,
		groups:        managedGroups,
		apps:          managedApps,
		adminEmail:    cfg.AdminEmail,
		apHost:        cfg.Mail.APHost,
	}
	accountUsecases := newAccountUsecases(ports)
	members.listUsersUsecase = accountUsecases.httpUsecases.ListUsersUsecase
	apps := clientinfra.NewPostgresAppRepository(db, auditLog)
	managedApps.listSolelyOwnedAppsInternalUsecase = clientapp.NewListSolelyOwnedAppsInternalUsecase(clientapp.ListSolelyOwnedAppsInternalDeps{
		AppRepository: apps, AccountStatusPort: accountReader{getAccountInternalUsecase: accountUsecases.getAccountInternalUsecase},
	})
	managedApps.removeOwnerFromAllAppsInternalUsecase = clientapp.NewRemoveOwnerFromAllAppsInternalUsecase(clientapp.RemoveOwnerFromAllAppsInternalDeps{AppRepository: apps})
	apis := clientinfra.NewPostgresAPIRepository(db, auditLog)
	grants := clientinfra.NewPostgresGrantRepository(db, auditLog)
	ssoSettings := clientinfra.NewPostgresSSOSettingsRepository(db, auditLog)
	systemUserUsecases := newSystemUserUsecases(db, auditLog, accountReader{getAccountInternalUsecase: accountUsecases.getAccountInternalUsecase},
		appReader{findAppInternalUsecase: clientapp.NewFindAppInternalUsecase(clientapp.FindAppInternalDeps{AppRepository: apps})},
		apiReader{
			listSystemUserScopesInternalUsecase: clientapp.NewListSystemUserScopesInternalUsecase(clientapp.ListSystemUserScopesInternalDeps{
				AppRepository: apps, GrantRepository: grants, APIRepository: apis,
			}),
			listAPIsUsecase: clientapp.NewListAPIsUsecase(clientapp.ListAPIsDeps{APIRepository: apis}),
		})
	managed.listSolelyManagedSystemUsersInternalUsecase = systemUserUsecases.listSolelyManagedSystemUsersInternalUsecase
	managed.deactivateUnmanagedSystemUserInternalUsecase = systemUserUsecases.deactivateUnmanagedSystemUserInternalUsecase
	managed.deleteUnmanagedSystemUserInternalUsecase = systemUserUsecases.deleteUnmanagedSystemUserInternalUsecase
	managed.removeManagerFromAllSystemUsersInternalUsecase = systemUserUsecases.removeManagerFromAllSystemUsersInternalUsecase
	// Groups and their secret items are asked whatever SECRETS_ENABLED says: those made while it was on
	// stay after it is off.
	items := &secretItems{}
	groupUsecases := newGroupsUsecases(db, auditLog, accountReader{getAccountInternalUsecase: accountUsecases.getAccountInternalUsecase},
		systemUserManagers{findSystemUserInternalUsecase: systemUserUsecases.findSystemUserInternalUsecase}, items)
	managedGroups.listSolelyManagedGroupsInternalUsecase = groupUsecases.listSolelyManagedGroupsInternalUsecase
	managedGroups.removeAccountFromAllGroupsInternalUsecase = groupUsecases.removeAccountFromAllGroupsInternalUsecase
	// Without SECRETS_ENABLED, no secret is sealed or opened: the items are only read and suspended.
	var secretsEnvelope *kms.Envelope
	if cfg.Secrets.Enabled {
		// config.Check makes sure the secrets have their own master key.
		var err error
		if secretsEnvelope, err = masterKeyEnvelope(ctx, cfg.Secrets.KMS); err != nil {
			return nil, fmt.Errorf("秘密のマスター鍵（KMS）を用意できません: %w", err)
		}
	}
	vaultUsecases := newVaultUsecases(db, secretsEnvelope, auditLog, groupRoles{
		findGroupInternalUsecase: groupUsecases.findGroupInternalUsecase, listGroupsOfMemberInternalUsecase: groupUsecases.listGroupsOfMemberInternalUsecase,
		findGroupOfSystemUserInternalUsecase: groupUsecases.findGroupOfSystemUserInternalUsecase,
	})
	items.hasGroupItemsInternalUsecase = vaultUsecases.hasGroupItemsInternalUsecase
	managedGroups.suspendGroupItemsInternalUsecase = vaultUsecases.suspendGroupItemsInternalUsecase

	tc := cfg.Token
	subjects := subjectReader{getAccountInternalUsecase: accountUsecases.getAccountInternalUsecase, getOrganizationNamesInternalUsecase: organizationUsecases.getOrganizationNamesInternalUsecase}
	legacyRefreshKeys := sessioninfra.NewKeys(pool, sessioninfra.RefreshToken, tc.KeyLifespan, tc.RefreshTokenLifetime)
	sessionHTTPUsecases := newSessionHTTPUsecases(tc, cfg.OIDC.Enabled, sessionPorts{
		refreshSessions: refreshSessions,
		signIns:         signIns,
		accessKeys:      sessioninfra.NewKeys(pool, sessioninfra.AccessToken, tc.KeyLifespan, tc.AccessTokenLifetime),
		refreshKeys:     legacyRefreshKeys,
		subjects:        subjects,
	})

	// Startup tasks.
	if _, err := accountUsecases.ensureAdminInternalUsecase.Run(ctx, accountapp.EnsureAdminInternalInput{
		Email: cfg.AdminEmail, Password: cfg.AdminPassword,
	}); err != nil {
		return nil, fmt.Errorf("管理者を用意できません: %w", err)
	}
	if err := sessioninfra.DeleteExpiredKeys(ctx, pool); err != nil {
		return nil, fmt.Errorf("期限切れの署名の鍵を削除できません: %w", err)
	}
	if err := refreshSessions.DeleteExpired(ctx); err != nil {
		return nil, fmt.Errorf("期限切れのセッションを削除できません: %w", err)
	}

	auditEvents := auditinfra.NewPostgresAuditEventRepository(db)
	users := userDirectory{listAccountsByIDInternalUsecase: accountUsecases.listAccountsByIDInternalUsecase}
	auditHTTPUsecases := audithttp.Usecases{
		ListAuditEventsUsecase: auditapp.NewListAuditEventsUsecase(auditapp.ListAuditEventsDeps{
			AuditEventRepository: auditEvents, UserDirectoryPort: users,
		}),
		ExportAuditEventsUsecase: auditapp.NewExportAuditEventsUsecase(auditapp.ExportAuditEventsDeps{
			AuditEventRepository: auditEvents, UserDirectoryPort: users, AuditLogPort: auditLog,
		}),
	}
	// Without it, the signing keys are only read.
	envelope, err := masterKeyEnvelope(ctx, cfg.KMS)
	if err != nil {
		// Only the standard-format tokens need them: the sign-ins go on without.
		slog.ErrorContext(ctx, "署名の鍵のマスター鍵（KMS）を用意できません", errAttr(err))
	}
	signingKeys := sessioninfra.NewPostgresSigningKeyRepository(db, envelope, auditLog)
	accessTokenKeys := sessioninfra.NewSigningKeyCache(signingKeys, sessiondomain.StandardAccessTokenKeys, nil)
	if envelope != nil {
		keepSigningKeys(ctx, sessionapp.NewKeepSigningKeysInternalUsecase(sessionapp.KeepSigningKeysInternalDeps{SigningKeyRepository: signingKeys}),
			accessTokenKeys, keepSigningKeysInterval)
	}
	if cfg.Secrets.Enabled {
		alertExpiringItems(ctx, vaultUsecases.alertExpiringItemsInternalUsecase, alertExpiringItemsInterval)
	}
	signingKeysHTTPUsecases := sessionhttp.SigningKeysUsecases{
		ListSigningKeysUsecase:   sessionapp.NewListSigningKeysUsecase(sessionapp.ListSigningKeysDeps{SigningKeyRepository: signingKeys}),
		RevokeSigningKeyUsecase:  sessionapp.NewRevokeSigningKeyUsecase(sessionapp.RevokeSigningKeyDeps{SigningKeyRepository: signingKeys}),
		RotateSigningKeysUsecase: sessionapp.NewRotateSigningKeysUsecase(sessionapp.RotateSigningKeysDeps{SigningKeyRepository: signingKeys}),
	}

	issuerURL, err := clientdomain.NewIssuerURL(cfg.Token.IssuerURL, urlSchemes(cfg))
	if err != nil {
		return nil, fmt.Errorf("ISSUER_URL から API の識別子を作れません: %w", err)
	}
	keepSelfAPIs(ctx, clientapp.NewKeepSelfAPIInternalUsecase(clientapp.KeepSelfAPIInternalDeps{APIRepository: apis}), cfg.Secrets.Enabled)
	assertions := clientinfra.NewJWTClientAssertions(issuerURL, nil)
	standardTokens, err := sessioninfra.NewStandardAccessTokens(accessTokenKeys, issuerURL.String())
	if err != nil {
		return nil, err
	}
	standardLifetime, err := standardAccessTokenLifetime(tc.AccessTokenLifetime)
	if err != nil {
		return nil, fmt.Errorf("ACCESS_TOKEN_LIMIT が正しくありません: %w", err)
	}
	issueSystemUserTokenUsecase := sessionapp.NewIssueSystemUserTokenUsecase(sessionapp.IssueSystemUserTokenDeps{
		TokenAssertionPort: tokenAssertions{checkTokenAssertionInternalUsecase: clientapp.NewCheckTokenAssertionInternalUsecase(clientapp.CheckTokenAssertionInternalDeps{
			AppRepository: apps, TokenAssertionPort: assertions,
		})},
		APIPort: apiIdentifiers{findAPIInternalUsecase: clientapp.NewFindAPIInternalUsecase(clientapp.FindAPIInternalDeps{
			APIRepository: apis, IssuerURL: issuerURL,
		})},
		SystemUserPort: tokenSystemUsers{
			findSystemUserInternalUsecase: systemUserUsecases.findSystemUserInternalUsecase, describeSystemUsersUsecase: systemUserUsecases.httpUsecases.DescribeSystemUsersUsecase,
		},
		StandardAccessTokenCodecPort: standardTokens, AuditLogPort: auditLog, AccessTokenLifetime: standardLifetime,
	})
	selfAudience, err := sessiondomain.NewResourceAudience(issuerURL.APIIdentifier(clientdomain.SelfAPIID).String())
	if err != nil {
		return nil, fmt.Errorf("認証アプリ自身の API の識別子が正しくありません: %w", err)
	}
	secretsAudience, err := sessiondomain.NewResourceAudience(issuerURL.APIIdentifier(clientdomain.SecretsAPIID).String())
	if err != nil {
		return nil, fmt.Errorf("秘密の保管の API の識別子が正しくありません: %w", err)
	}
	authorizationRequests := sessioninfra.NewPostgresAuthorizationRequestRepository(db)
	consentRepository := clientinfra.NewPostgresConsentRepository(db, auditLog)
	clients := ssoClients{
		pkceOptional: cfg.OIDC.PKCEOptionalClients,
		findSignInClientInternalUsecase: clientapp.NewFindSignInClientInternalUsecase(clientapp.FindSignInClientInternalDeps{
			AppRepository: apps, SSOSettingsRepository: ssoSettings, GrantRepository: grants,
		}),
		authenticateClientInternalUsecase: clientapp.NewAuthenticateClientInternalUsecase(clientapp.AuthenticateClientInternalDeps{SSOSettingsRepository: ssoSettings}),
		checkSignInAllowedInternalUsecase: clientapp.NewCheckSignInAllowedInternalUsecase(clientapp.CheckSignInAllowedInternalDeps{
			AppRepository: apps, ConsentRepository: consentRepository,
		}),
	}
	authorization := sessionapp.AuthorizationDeps{
		SSOClientPort:                  clients,
		ConsentPort:                    newConsents(consentRepository),
		AuthorizationRequestRepository: authorizationRequests, SignInRepository: signIns, SignInIdle: tc.RefreshTokenLifetime,
	}
	var (
		exchangeAuthorizationCodeUsecase *sessionapp.ExchangeAuthorizationCodeUsecase
		refreshUserTokensUsecase         *sessionapp.RefreshUserTokensUsecase
		endSessionUsecase                *sessionapp.EndSessionUsecase
	)
	if cfg.OIDC.Enabled {
		idTokens, err := sessioninfra.NewIDTokens(accessTokenKeys, issuerURL.String())
		if err != nil {
			return nil, err
		}
		refreshTokens := sessioninfra.NewPostgresRefreshTokenRepository(db)
		exchangeAuthorizationCodeUsecase = sessionapp.NewExchangeAuthorizationCodeUsecase(sessionapp.ExchangeAuthorizationCodeDeps{
			SSOClientPort: clients, AuthorizationRequestRepository: authorizationRequests, RefreshTokenRepository: refreshTokens,
			SignInRepository: signIns, SubjectReaderPort: subjects, StandardAccessTokenCodecPort: standardTokens,
			IDTokenSignerPort: idTokens, AuditLogPort: auditLog, SignInIdle: tc.RefreshTokenLifetime,
			AccessTokenLifetime: standardLifetime, ResourceAudience: selfAudience,
		})
		refreshUserTokensUsecase = sessionapp.NewRefreshUserTokensUsecase(sessionapp.RefreshUserTokensDeps{
			SSOClientPort: clients, RefreshTokenRepository: refreshTokens, SignInRepository: signIns,
			SubjectReaderPort: subjects, StandardAccessTokenCodecPort: standardTokens, IDTokenSignerPort: idTokens,
			AuditLogPort: auditLog, SignInIdle: tc.RefreshTokenLifetime, AccessTokenLifetime: standardLifetime,
			ResourceAudience: selfAudience,
		})
		endSessionUsecase = sessionapp.NewEndSessionUsecase(sessionapp.EndSessionDeps{
			IDTokenHintReaderPort: idTokens, SSOClientPort: clients, SignInRepository: signIns,
			LegacyRefreshTokenCodecPort: sessioninfra.NewManager(legacyRefreshKeys, tc.Issuer, tc.RefreshTokenLifetime),
			RefreshSessionRepository:    refreshSessions, AuditLogPort: auditLog,
		})
		every(ctx, cleanUpInterval, sessionapp.NewDeleteExpiredAuthorizationRequestsInternalUsecase(sessionapp.DeleteExpiredAuthorizationRequestsInternalDeps{
			AuthorizationRequestRepository: authorizationRequests,
		}).Run, "期限の切れた認可リクエストを消せません")
		every(ctx, cleanUpInterval, sessionapp.NewDeleteEndedRefreshTokensInternalUsecase(sessionapp.DeleteEndedRefreshTokensInternalDeps{
			RefreshTokenRepository: refreshTokens,
		}).Run, "使えなくなったリフレッシュトークンを消せません")
	}
	apisHTTPUsecases := clienthttp.APIsUsecases{
		ListAPIsUsecase:    clientapp.NewListAPIsUsecase(clientapp.ListAPIsDeps{APIRepository: apis}),
		GetAPIUsecase:      clientapp.NewGetAPIUsecase(clientapp.GetAPIDeps{APIRepository: apis}),
		RegisterAPIUsecase: clientapp.NewRegisterAPIUsecase(clientapp.RegisterAPIDeps{APIRepository: apis, AppRepository: apps}),
		ChangeAPIUsecase:   clientapp.NewChangeAPIUsecase(clientapp.ChangeAPIDeps{APIRepository: apis, AppRepository: apps, IssuerURL: issuerURL}),
	}

	return newRouter(cfg, services{
		accountHTTPUsecases: accountUsecases.httpUsecases, sessionHTTPUsecases: sessionHTTPUsecases, organizationHTTPUsecases: organizationUsecases.httpUsecases, siteHTTPUsecases: newSiteUsecases(db, auditLog), systemUserHTTPUsecases: systemUserUsecases.httpUsecases,
		auditHTTPUsecases: auditHTTPUsecases, auditLog: auditLog,
		signingKeysHTTPUsecases: signingKeysHTTPUsecases, apisHTTPUsecases: apisHTTPUsecases, issuerURL: issuerURL,
		groupsHTTPUsecases: groupUsecases.httpUsecases, itemsHTTPUsecases: vaultUsecases.httpUsecases,
		appsHTTPUsecases:        newAppsUsecases(apps, accountReader{getAccountInternalUsecase: accountUsecases.getAccountInternalUsecase}, urlSchemes(cfg)),
		grantsHTTPUsecases:      newGrantsUsecases(grants, apis, apps),
		approvalsHTTPUsecases:   newApprovalsUsecases(apps, assertions, clientinfra.NewHTTPAppKeys(cfg.IsDevelopment())),
		ssoSettingsHTTPUsecases: newSSOSettingsUsecases(ssoSettings, apps, urlSchemes(cfg)),
		bearerGuardUsecases: sessionhttp.BearerGuardUsecases{
			AuthenticateSystemUserUsecase: sessionapp.NewAuthenticateSystemUserUsecase(sessionapp.AuthenticateSystemUserDeps{
				StandardAccessTokenCodecPort: standardTokens, ResourceAudience: selfAudience,
			}),
			AuthorizeOperationUsecase: sessionapp.NewAuthorizeOperationUsecase(),
		},
		secretsBearerGuardUsecases: sessionhttp.BearerGuardUsecases{
			AuthenticateSystemUserUsecase: sessionapp.NewAuthenticateSystemUserUsecase(sessionapp.AuthenticateSystemUserDeps{
				StandardAccessTokenCodecPort: standardTokens, ResourceAudience: secretsAudience,
			}),
			AuthorizeOperationUsecase: sessionapp.NewAuthorizeOperationUsecase(),
		},
		oidcHTTPUsecases: sessionhttp.OIDCUsecases{
			IssueSystemUserTokenUsecase:      issueSystemUserTokenUsecase,
			GetStandardJWKSUsecase:           sessionapp.NewGetStandardJWKSUsecase(sessionapp.GetStandardJWKSDeps{SigningKeyRepository: signingKeys}),
			FindClientUsecase:                sessionapp.NewFindClientUsecase(authorization),
			StartAuthorizationUsecase:        sessionapp.NewStartAuthorizationUsecase(authorization),
			ResumeAuthorizationUsecase:       sessionapp.NewResumeAuthorizationUsecase(authorization),
			ExchangeAuthorizationCodeUsecase: exchangeAuthorizationCodeUsecase,
			RefreshUserTokensUsecase:         refreshUserTokensUsecase,
			EndSessionUsecase:                endSessionUsecase,
			ReadUserInfoUsecase: sessionapp.NewReadUserInfoUsecase(sessionapp.ReadUserInfoDeps{
				StandardAccessTokenCodecPort: standardTokens, SubjectReaderPort: subjects, ResourceAudience: selfAudience,
			}),
		},
		authorizationRequestsHTTPUsecases: sessionhttp.AuthorizationRequestsUsecases{
			GetAuthorizationRequestUsecase: sessionapp.NewGetAuthorizationRequestUsecase(authorization),
			AllowAuthorizationUsecase:      sessionapp.NewAllowAuthorizationUsecase(authorization),
			RefuseAuthorizationUsecase:     sessionapp.NewRefuseAuthorizationUsecase(authorization),
		},
	}), nil
}

type services struct {
	accountHTTPUsecases accounthttp.Usecases
	auditHTTPUsecases   audithttp.Usecases
	auditLog            httpx.AuditLog

	sessionHTTPUsecases      sessionhttp.Usecases
	organizationHTTPUsecases orghttp.Usecases
	siteHTTPUsecases         sitehttp.Usecases
	systemUserHTTPUsecases   systemuserhttp.Usecases
	signingKeysHTTPUsecases  sessionhttp.SigningKeysUsecases
	apisHTTPUsecases         clienthttp.APIsUsecases
	issuerURL                clientdomain.IssuerURL
	groupsHTTPUsecases       grouphttp.GroupsUsecases
	itemsHTTPUsecases        vaulthttp.ItemsUsecases
	appsHTTPUsecases         clienthttp.AppsUsecases
	grantsHTTPUsecases       clienthttp.GrantsUsecases
	// approvalsHTTPUsecases are the app approval (ADR-026 §8).
	approvalsHTTPUsecases clienthttp.ApprovalsUsecases
	oidcHTTPUsecases      sessionhttp.OIDCUsecases
	// authorizationRequestsHTTPUsecases are the consent screen's (ADR-026 §5).
	authorizationRequestsHTTPUsecases sessionhttp.AuthorizationRequestsUsecases
	bearerGuardUsecases               sessionhttp.BearerGuardUsecases
	// secretsBearerGuardUsecases take tokens for the secrets service's API (ADR-016 §8).
	secretsBearerGuardUsecases sessionhttp.BearerGuardUsecases
	ssoSettingsHTTPUsecases    clienthttp.SSOSettingsUsecases
}

func newRouter(cfg config.Config, s services) http.Handler {
	router, groups := httpx.New(cfg, s.auditLog)
	api := groups.API
	sessionHandler := sessionhttp.NewHandler(s.sessionHTTPUsecases)
	sessionHandler.Register(api)
	bearerGuard := sessionhttp.NewBearerGuard(s.bearerGuardUsecases)
	withoutToken := sessionhttp.LetThrough
	if cfg.APIAuthRequired {
		withoutToken = sessionHandler.RequireSignIn()
	}
	readOrganizations := bearerGuard.Allow(sessionapp.ReadOrganizations, withoutToken)
	accounthttp.NewHandler(s.accountHTTPUsecases, sessionHandler, accounthttp.Guards{
		RequireSignIn:      sessionHandler.RequireSignIn(),
		RequireAccessToken: sessionHandler.RequireAccessToken(),
		ReadUsers:          bearerGuard.Allow(sessionapp.ReadUsers, withoutToken),
		ReadOrganizations:  readOrganizations,
	}).Register(api)
	orghttp.NewHandler(s.organizationHTTPUsecases, orghttp.Guards{
		RequireSignIn: sessionHandler.RequireSignIn(), ReadOrganizations: readOrganizations,
	}).Register(api)
	sitehttp.NewHandler(s.siteHTTPUsecases, sitehttp.Guards{
		RequireSignIn: sessionHandler.RequireSignIn(), ReadSites: bearerGuard.Allow(sessionapp.ReadSites, sessionHandler.RequireSignIn()),
	}).Register(api)
	auditHandler := audithttp.NewHandler(s.auditHTTPUsecases, sessionHandler.RequireSignIn())
	auditHandler.Register(api)
	// New APIs go under /api/v3 (ADR-018).
	v3 := api.Group("/v3")
	auditHandler.RegisterV3(v3)
	sessionhttp.NewSigningKeysHandler(s.signingKeysHTTPUsecases, sessionHandler.RequireSignIn()).RegisterV3(v3)
	clienthttp.NewAPIsHandler(s.apisHTTPUsecases, sessionHandler.RequireSignIn(), s.issuerURL).RegisterV3(v3)
	clienthttp.NewAppsHandler(s.appsHTTPUsecases, sessionHandler.RequireSignIn()).RegisterV3(v3)
	clienthttp.NewGrantsHandler(s.grantsHTTPUsecases, sessionHandler.RequireSignIn()).RegisterV3(v3)
	approvals := clienthttp.NewApprovalsHandler(s.approvalsHTTPUsecases, sessionHandler.RequireSignIn())
	approvals.RegisterV3(v3)
	approvals.RegisterOAuth2(groups.OAuth2)
	systemuserhttp.NewHandler(s.systemUserHTTPUsecases, sessionHandler.RequireSignIn()).RegisterV3(v3)
	// The JWKS and the token endpoint are served whatever OIDC_ENABLED: system users get their tokens
	// there, and receivers verify them with it. The discovery document advertises the OIDC routes, so it follows the switch.
	oidcServer := sessionhttp.NewOIDCServer(s.oidcHTTPUsecases, s.issuerURL.String(), cfg.HTTPAllowed())
	oidcServer.RegisterJWKS(groups.WellKnown)
	oidcServer.RegisterToken(groups.OAuth2)
	if cfg.OIDC.Enabled {
		oidcServer.RegisterDiscovery(groups.WellKnown)
		oidcServer.RegisterAuthorize(groups.OAuth2)
		oidcServer.RegisterUserinfo(groups.OAuth2)
		oidcServer.RegisterEndSession(groups.OAuth2)
		sessionhttp.NewAuthorizationRequestsHandler(s.authorizationRequestsHTTPUsecases, sessionHandler.RequireSignIn()).RegisterV3(v3)
		clienthttp.NewSSOSettingsHandler(s.ssoSettingsHTTPUsecases, sessionHandler.RequireSignIn()).RegisterV3(v3)
	}
	if cfg.Secrets.Enabled {
		grouphttp.NewGroupsHandler(s.groupsHTTPUsecases, sessionHandler.RequireSignIn()).RegisterV3(v3)
		takeOut := sessionhttp.NewBearerGuard(s.secretsBearerGuardUsecases).Require(sessionapp.TakeOutSecrets)
		vaulthttp.NewItemsHandler(s.itemsHTTPUsecases, sessionHandler.RequireSignIn(), takeOut).RegisterV3(v3)
	}
	return router
}

func fatal(msg string, attrs ...slog.Attr) {
	slog.LogAttrs(context.Background(), slog.LevelError, msg, attrs...)
	os.Exit(1)
}

func errAttr(err error) slog.Attr { return slog.Any("error", err) }
