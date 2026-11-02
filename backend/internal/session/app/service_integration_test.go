//go:build integration

// session のユースケースを、実際の PostgreSQL とトークンの実装（infra）で確かめる。
package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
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

// subjects は、決まった持ち主を返す SubjectReader（account・organization の代わり）。
type subjects map[domain.AccountID]domain.Subject

func (s subjects) Subject(_ context.Context, id domain.AccountID) (*domain.Subject, error) {
	if sub, ok := s[id]; ok {
		return &sub, nil
	}
	return nil, nil
}

var id7, _ = domain.NewAccountID(7)

func newService(t *testing.T) *app.Service {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	ctx := context.Background()
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	// refresh_sessions は users を参照するので、持ち主のアカウントを用意する
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES (7, 'a@example.com', 'x')`); err != nil {
		t.Fatal(err)
	}
	accessKeys := infra.NewKeys(pool, infra.AccessToken, time.Hour, time.Hour)
	return app.NewService(app.Deps{
		Sessions:      infra.NewSessions(database.NewDB(pool)),
		Subjects:      subjects{id7: {AccountID: id7, Email: "a@example.com", Profile: &domain.SubjectProfile{LastName: "山田", FirstName: "太郎"}}},
		AccessTokens:  infra.NewManager(accessKeys, "iss", time.Hour),
		RefreshTokens: infra.NewManager(infra.NewKeys(pool, infra.RefreshToken, time.Hour, time.Hour), "iss", time.Hour),
		AccessKeys:    accessKeys,
	})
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
	svc := newService(t)
	tokens, err := svc.Issue(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}

	// 同時に届いたリクエストが、同じリフレッシュトークンでそれぞれリフレッシュしても失敗しない（Python 版と同じ）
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
	if _, err := svc.Refresh(ctx, "not-a-token"); !errors.Is(err, app.ErrInvalidRefreshToken) {
		t.Errorf("形式が不正: err = %v", err)
	}
}
