//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
	"github.com/IT-TEPPEN/auth/internal/session/infra"
)

var pg *pgtest.Server

func TestMain(m *testing.M) {
	ctx := context.Background()
	var err error
	if pg, err = pgtest.Start(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	pg.Stop(ctx)
	os.Exit(code)
}

// subjects stands in for the account and organization contexts.
type subjects map[domain.AccountID]domain.Subject

func (s subjects) Subject(_ context.Context, id domain.AccountID) (*domain.Subject, error) {
	if sub, ok := s[id]; ok {
		return &sub, nil
	}
	return nil, nil
}

var (
	id7, _ = domain.NewAccountID(7)
	id8, _ = domain.NewAccountID(8)
	id9, _ = domain.NewAccountID(9)
)

// usecases runs the session use cases with the arguments the tests use.
type usecases struct {
	issue                 *app.IssueTokensUsecase
	authenticate          *app.AuthenticateUsecase
	refresh               *app.RefreshTokensUsecase
	signOut               *app.SignOutUsecase
	revokeAll             *app.RevokeAllSessionsUsecase
	jwks                  *app.GetLegacyJWKSUsecase
	issueForApplication   *app.IssueApplicationTokensUsecase
	refreshForApplication *app.RefreshApplicationTokensUsecase
	sessions              *app.ListApplicationSessionsUsecase
	removeMySession       *app.RemoveMySessionUsecase
	issueForSystemUser    *app.IssueSystemUserTokensUsecase
	refreshForSystemUser  *app.RefreshSystemUserTokensUsecase
	issueTemporaryToken   *app.IssueTemporaryTokenUsecase
}

func (u usecases) Issue(ctx context.Context, accountID int64) (*app.Tokens, error) {
	output, err := u.issue.Run(ctx, app.IssueTokensInput{AccountID: accountID})
	return output.Tokens, err
}

func (u usecases) Authenticate(ctx context.Context, accessToken, audience string) (*app.Principal, error) {
	output, err := u.authenticate.Run(ctx, app.AuthenticateInput{AccessToken: accessToken, Audience: audience})
	return output.Principal, err
}

func (u usecases) Refresh(ctx context.Context, refreshToken string) (*app.Tokens, error) {
	output, err := u.refresh.Run(ctx, app.RefreshTokensInput{RefreshToken: refreshToken})
	return output.Tokens, err
}

func (u usecases) SignOut(ctx context.Context, refreshToken string) error {
	return u.signOut.Run(ctx, app.SignOutInput{RefreshToken: refreshToken})
}

func (u usecases) RevokeAll(ctx context.Context, accountID int64) (int64, error) {
	output, err := u.revokeAll.Run(ctx, app.RevokeAllSessionsInput{AccountID: accountID})
	return output.Revoked, err
}

func (u usecases) JWKS(ctx context.Context) ([]app.JWK, error) {
	output, err := u.jwks.Run(ctx)
	return output.Keys, err
}

func (u usecases) IssueForApplication(ctx context.Context, accountID int64, audience string) (*app.Tokens, error) {
	output, err := u.issueForApplication.Run(ctx, app.IssueApplicationTokensInput{AccountID: accountID, Audience: audience})
	return output.Tokens, err
}

func (u usecases) RefreshForApplication(ctx context.Context, refreshToken, audience string) (*app.Tokens, error) {
	output, err := u.refreshForApplication.Run(ctx, app.RefreshApplicationTokensInput{RefreshToken: refreshToken, Audience: audience})
	return output.Tokens, err
}

func (u usecases) Sessions(ctx context.Context, actor principal.Principal, everyone bool) ([]app.SessionView, error) {
	output, err := u.sessions.Run(ctx, app.ListApplicationSessionsInput{Actor: actor, Everyone: everyone})
	return output.Sessions, err
}

func (u usecases) RemoveMySession(ctx context.Context, actor principal.Principal, key string) error {
	return u.removeMySession.Run(ctx, app.RemoveMySessionInput{Actor: actor, Key: key})
}

func (u usecases) IssueForSystemUser(ctx context.Context, accessKey string) (*app.SystemTokens, error) {
	output, err := u.issueForSystemUser.Run(ctx, app.IssueSystemUserTokensInput{AccessKey: accessKey})
	return output.Tokens, err
}

func (u usecases) RefreshForSystemUser(ctx context.Context, refreshToken string) (*app.SystemTokens, error) {
	output, err := u.refreshForSystemUser.Run(ctx, app.RefreshSystemUserTokensInput{RefreshToken: refreshToken})
	return output.Tokens, err
}

func (u usecases) IssueTemporaryToken(ctx context.Context, accessKey string) (*app.IssueTemporaryTokenOutput, error) {
	output, err := u.issueTemporaryToken.Run(ctx, app.IssueTemporaryTokenInput{AccessKey: accessKey})
	if err != nil {
		return nil, err
	}
	return &output, nil
}

func newService(t *testing.T) usecases {
	t.Helper()
	return newServiceAt(t, nil)
}

// newServiceAt uses now as the use cases' clock (nil: time.Now). The database clock is not changed.
func newServiceAt(t *testing.T, now func() time.Time) usecases {
	t.Helper()
	svc, _ := newAuditedService(t, now)
	return svc
}

func newAuditedService(t *testing.T, now func() time.Time) (usecases, *auditEvents) {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	ctx := context.Background()
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	// refresh_sessions references users.
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES (7, 'a@example.com', 'x'), (8, 'b@example.com', 'x'), (9, 'c@example.com', 'x')`); err != nil {
		t.Fatal(err)
	}
	// temporary_tokens references system_users.
	if _, err := pool.Exec(ctx, `INSERT INTO system_users (id, name, owner_id, is_active) VALUES ('sysuser-abcd1234', 'batch', 7, true)`); err != nil {
		t.Fatal(err)
	}
	accessKeys := infra.NewKeys(pool, infra.AccessToken, time.Hour, time.Hour)
	db := database.NewDB(pool)
	events := &auditEvents{}
	sessions := infra.NewPostgresRefreshSessionRepository(db, events)
	subjects := subjects{
		id7: {AccountID: id7, Email: "a@example.com", Profile: &domain.SubjectProfile{LastName: "山田", FirstName: "太郎"}},
		id8: {AccountID: id8, Email: "b@example.com"}, // no profile yet
		id9: {AccountID: id9, Email: "c@example.com", Deactivated: true, Profile: &domain.SubjectProfile{LastName: "佐藤", FirstName: "花子"}},
	}
	accessTokens := infra.NewManager(accessKeys, "iss", time.Hour)
	refreshTokens := infra.NewManager(infra.NewKeys(pool, infra.RefreshToken, time.Hour, time.Hour), "iss", time.Hour)
	issuer := app.TokenIssuerDeps{
		SubjectReaderPort: subjects, LegacyAccessTokenCodecPort: accessTokens, LegacyRefreshTokenCodecPort: refreshTokens,
		RefreshSessionRepository: sessions, Now: now,
	}
	return usecases{
		issue:        app.NewIssueTokensUsecase(app.IssueTokensDeps{TokenIssuerDeps: issuer}),
		authenticate: app.NewAuthenticateUsecase(app.AuthenticateDeps{LegacyAccessTokenCodecPort: accessTokens}),
		refresh:      app.NewRefreshTokensUsecase(app.RefreshTokensDeps{TokenIssuerDeps: issuer}),
		signOut: app.NewSignOutUsecase(app.SignOutDeps{
			LegacyRefreshTokenCodecPort: refreshTokens, RefreshSessionRepository: sessions,
		}),
		revokeAll: app.NewRevokeAllSessionsUsecase(app.RevokeAllSessionsDeps{RefreshSessionRepository: sessions}),
		jwks:      app.NewGetLegacyJWKSUsecase(app.GetLegacyJWKSDeps{LegacyJWKSPort: accessKeys}),
		issueForApplication: app.NewIssueApplicationTokensUsecase(app.IssueApplicationTokensDeps{
			TokenIssuerDeps: issuer,
		}),
		refreshForApplication: app.NewRefreshApplicationTokensUsecase(app.RefreshApplicationTokensDeps{TokenIssuerDeps: issuer}),
		sessions: app.NewListApplicationSessionsUsecase(app.ListApplicationSessionsDeps{
			SessionListingPort: sessions, SubjectReaderPort: subjects,
		}),
		removeMySession: app.NewRemoveMySessionUsecase(app.RemoveMySessionDeps{RefreshSessionRepository: sessions}),
		issueForSystemUser: app.NewIssueSystemUserTokensUsecase(app.IssueSystemUserTokensDeps{
			SystemUserDirectoryPort: systemUsers, LegacyAccessTokenCodecPort: accessTokens, LegacyRefreshTokenCodecPort: refreshTokens,
		}),
		refreshForSystemUser: app.NewRefreshSystemUserTokensUsecase(app.RefreshSystemUserTokensDeps{
			SystemUserDirectoryPort: systemUsers, LegacyAccessTokenCodecPort: accessTokens, LegacyRefreshTokenCodecPort: refreshTokens,
		}),
		issueTemporaryToken: app.NewIssueTemporaryTokenUsecase(app.IssueTemporaryTokenDeps{
			SystemUserDirectoryPort: systemUsers, TemporaryTokenRepository: infra.NewTemporaryTokens(db), Now: now,
		}),
	}, events
}

// auditEvents stands in for the audit context. The writer itself is tested there.
type auditEvents struct{ events []audit.Event }

func (a *auditEvents) Record(_ context.Context, e audit.Event) error {
	if err := e.Validate(); err != nil {
		return err
	}
	a.events = append(a.events, e)
	return nil
}

// summary lists the events as "actor action target".
func (a *auditEvents) summary() string {
	var out []string
	for _, e := range a.events {
		out = append(out, fmt.Sprintf("%s/%s %s %s/%s %s", e.Actor.Type, e.Actor.ID, e.Action, e.Target.Type, e.Target.ID, e.Result))
	}
	return strings.Join(out, "\n")
}

func TestIssueAndAuthenticate(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)

	tokens, err := svc.Issue(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	p, err := svc.Authenticate(ctx, tokens.AccessToken, "")
	if err != nil {
		t.Fatal(err)
	}
	if p.AccountID != 7 || p.Claims["name"] != "山田 太郎" || p.Claims["token_type"] != "access_token" {
		t.Errorf("principal = %+v", p)
	}
	if _, err := svc.Authenticate(ctx, tokens.AccessToken, "other-app"); !errors.Is(err, app.ErrInvalidAccessToken) {
		t.Errorf("別の aud: err = %v", err)
	}
	if _, err := svc.Authenticate(ctx, "", ""); !errors.Is(err, app.ErrNotSignedIn) {
		t.Errorf("トークンなし: err = %v", err)
	}
	keys, err := svc.JWKS(ctx)
	if err != nil || len(keys) != 1 {
		t.Errorf("keys = %v, err = %v", keys, err)
	}
}

func TestRefreshKeepsUsedRefreshTokenValidUntilSignOut(t *testing.T) {
	ctx := context.Background()
	svc, events := newAuditedService(t, nil)
	tokens, err := svc.Issue(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}

	// Concurrent refreshes with the same token all succeed (as in the Python version).
	for i := 0; i < 2; i++ {
		if _, err := svc.Refresh(ctx, tokens.RefreshToken); err != nil {
			t.Fatalf("%d 回目: err = %v", i+1, err)
		}
	}
	if err := svc.SignOut(ctx, tokens.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Refresh(ctx, tokens.RefreshToken); !errors.Is(err, app.ErrRefreshSessionNotFound) {
		t.Errorf("サインアウト後: err = %v", err)
	}
	// Signing out again deletes nothing, so it is not recorded.
	if err := svc.SignOut(ctx, tokens.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if got := events.summary(); !strings.HasPrefix(got, "user/7 auth:sign_out sessions/") || strings.Count(got, "\n") != 0 {
		t.Errorf("audit log: %s", got)
	}
	if _, err := svc.Refresh(ctx, "not-a-token"); !errors.Is(err, app.ErrInvalidRefreshToken) {
		t.Errorf("形式が不正: err = %v", err)
	}
}

func TestTokensForAnotherApplication(t *testing.T) {
	ctx := context.Background()
	svc, events := newAuditedService(t, nil)

	if _, err := svc.IssueForApplication(ctx, 7, "authentication"); !errors.Is(err, domain.ErrInvalidApplicationAudience) {
		t.Errorf("own audience: %v", err)
	}
	if _, err := svc.IssueForApplication(ctx, 8, "other_app"); !errors.Is(err, app.ErrNotInitialized) {
		t.Errorf("no profile: %v", err)
	}

	issued, err := svc.IssueForApplication(ctx, 7, "other_app")
	if err != nil {
		t.Fatal(err)
	}
	if p, err := svc.Authenticate(ctx, issued.AccessToken, "other_app"); err != nil || p.AccountID != 7 {
		t.Errorf("access token for other_app: %+v, %v", p, err)
	}
	if _, err := svc.Authenticate(ctx, issued.AccessToken, ""); !errors.Is(err, app.ErrInvalidAccessToken) {
		t.Errorf("used here: %v", err)
	}
	if _, err := svc.RefreshForApplication(ctx, issued.RefreshToken, "another_app"); !errors.Is(err, app.ErrRefreshSessionNotFound) {
		t.Errorf("refresh for another audience: %v", err)
	}
	if _, err := svc.RefreshForApplication(ctx, issued.RefreshToken, "other_app"); err != nil {
		t.Fatal(err)
	}

	// This application's own session never shows up; the handoff session stays after a refresh.
	if _, err := svc.Issue(ctx, 7); err != nil {
		t.Fatal(err)
	}
	mine, err := svc.Sessions(ctx, principaltest.User(7, false), false)
	if err != nil || len(mine) != 2 || mine[0].Audience != "other_app" || mine[0].Owner == nil || mine[0].Owner.Email != "a@example.com" {
		t.Fatalf("Sessions = %+v, %v", mine, err)
	}
	if _, err := svc.Sessions(ctx, principaltest.User(7, false), true); !errors.Is(err, app.ErrNotAllowedListAll) {
		t.Errorf("everyone, not admin: %v", err)
	}

	// Removing by key only touches the actor's own sessions.
	if err := svc.RemoveMySession(ctx, principaltest.User(8, false), mine[0].Key); err != nil {
		t.Fatal(err)
	}
	if left, _ := svc.Sessions(ctx, principaltest.User(7, false), false); len(left) != 2 {
		t.Errorf("someone else's key removed a session: %d left", len(left))
	}
	if err := svc.RemoveMySession(ctx, principaltest.User(7, false), mine[0].Key); err != nil {
		t.Fatal(err)
	}
	if left, _ := svc.Sessions(ctx, principaltest.User(7, false), false); len(left) != 1 {
		t.Errorf("after removal: %d left", len(left))
	}
	// Only the removal that deleted something is recorded.
	if got, want := events.summary(), "user/7 sessions:delete sessions/"+mine[0].Key+" success"; got != want {
		t.Errorf("audit log = %q, want %q", got, want)
	}
}

// The handoff session lives 5 minutes, even though its refresh token lives longer.
func TestHandoffSessionExpires(t *testing.T) {
	ctx := context.Background()
	// The service's clock runs 10 minutes behind, so the session is saved as expired 5 minutes ago;
	// the repository compares with the database clock.
	svc := newServiceAt(t, func() time.Time { return time.Now().Add(-10 * time.Minute) })
	issued, err := svc.IssueForApplication(ctx, 7, "other_app")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RefreshForApplication(ctx, issued.RefreshToken, "other_app"); !errors.Is(err, app.ErrRefreshSessionNotFound) {
		t.Errorf("expired handoff: %v", err)
	}
}
