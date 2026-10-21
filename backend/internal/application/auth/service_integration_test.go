//go:build integration

package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/apperr"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/database"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/mail"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/password"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/store"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/token"
	"github.com/IT-TEPPEN/auth/internal/testutil/pgtest"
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

type sentMail struct{ messages []mail.Message }

func (s *sentMail) Send(_ context.Context, m mail.Message) error {
	s.messages = append(s.messages, m)
	return nil
}

func newService(t *testing.T) (*Service, *pgxpool.Pool, *sentMail) {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	access := token.NewManager(token.NewKeys(pool, token.AccessToken, time.Hour, time.Hour), "iss", time.Hour)
	refresh := token.NewManager(token.NewKeys(pool, token.RefreshToken, time.Hour, time.Hour), "iss", time.Hour)
	mailer := &sentMail{}
	return NewService(store.NewAuth(pool), access, refresh, mailer, "auth.example.com"), pool, mailer
}

// Python 版から移したユーザーが、今のパスワードでサインインでき、新しい方式で保存し直される。
func TestSignInWithLegacyPasswordRehashes(t *testing.T) {
	ctx := context.Background()
	svc, pool, _ := newService(t)
	sum := sha256.Sum256([]byte("Salt012345" + "legacy-pass"))
	if _, err := pool.Exec(ctx, `INSERT INTO users (email, email_verified, password_hash) VALUES ('old@example.com', true, $1)`,
		password.Legacy("Salt012345", hex.EncodeToString(sum[:]))); err != nil {
		t.Fatal(err)
	}

	tokens, err := svc.SignIn(ctx, "old@example.com", "legacy-pass", RequestInfo{})
	if err != nil {
		t.Fatal(err)
	}
	if tokens.Access["email"] != "old@example.com" || tokens.Access["initialized"] != false {
		t.Errorf("claims = %v", tokens.Access)
	}
	var hash string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = 'old@example.com'").Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Errorf("保存し直されていません: %s", hash)
	}
	// 保存し直した後も、同じパスワードでサインインできる
	if _, err := svc.SignIn(ctx, "old@example.com", "legacy-pass", RequestInfo{}); err != nil {
		t.Errorf("err = %v", err)
	}
}

func TestSignInLocksAfterFiveFailures(t *testing.T) {
	ctx := context.Background()
	svc, _, sent := newService(t)
	if _, _, err := svc.SignUp(ctx, ptr("user@example.com"), ptr("right-password")); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 5; i++ {
		if _, err := svc.SignIn(ctx, "user@example.com", "wrong", RequestInfo{}); !errors.Is(err, apperr.FailedToSignIn) {
			t.Fatalf("%d 回目: err = %v", i+1, err)
		}
	}

	if _, err := svc.SignIn(ctx, "user@example.com", "right-password", RequestInfo{}); !errors.Is(err, apperr.FailedToSignIn) {
		t.Errorf("ロック後: err = %v", err)
	}
	var subjects []string
	for _, m := range sent.messages {
		subjects = append(subjects, m.Subject)
	}
	if strings.Join(subjects, ",") != "3回連続でログインに失敗しました,アカウントがロックされました" {
		t.Errorf("メール: %v", subjects)
	}
}

func TestRefreshKeepsUsedRefreshTokenValid(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := newService(t)
	_, tokens, err := svc.SignUp(ctx, ptr("user@example.com"), ptr("right-password"))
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
	if _, err := svc.Refresh(ctx, tokens.RefreshToken); !errors.Is(err, apperr.NotFoundRefreshToken) {
		t.Errorf("サインアウト後: err = %v", err)
	}
}

func ptr(s string) *string { return &s }
