//go:build integration

// ユースケースを、実際の PostgreSQL とリポジトリの実装で確かめる。
package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/domain/account"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/database"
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

// sentMail は、送った知らせを覚えておく Notifier。
type sentMail struct {
	mu       sync.Mutex
	messages []account.Notification
}

func (s *sentMail) Notify(_ context.Context, n account.Notification) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messages = append(s.messages, n)
	return nil
}

func (s *sentMail) subjects() string {
	var out []string
	for _, m := range s.messages {
		out = append(out, m.Subject)
	}
	return strings.Join(out, ",")
}

func newService(t *testing.T) (*Service, *pgxpool.Pool, *sentMail) {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	db := store.New(pool)
	accounts := store.NewAccounts(db)
	mailer := &sentMail{}
	svc := NewService(Deps{
		Tx: db, Locker: db, Accounts: accounts, Subjects: accounts,
		Attempts: store.NewSignInAttempts(db), PasswordTokens: store.NewPasswordTokens(db),
		Codes: store.NewVerificationCodes(db), Sessions: store.NewSessions(db),
		Hasher: password.Hasher{}, Notifier: mailer,
		AccessTokens:  token.NewManager(token.NewKeys(pool, token.AccessToken, time.Hour, time.Hour), "iss", time.Hour),
		RefreshTokens: token.NewManager(token.NewKeys(pool, token.RefreshToken, time.Hour, time.Hour), "iss", time.Hour),
		APHost:        "auth.example.com",
	})
	return svc, pool, mailer
}

// ---- 起動時の管理者作成 ----

func TestEnsureAdminCreatesAccountAndProfile(t *testing.T) {
	ctx := context.Background()
	svc, pool, _ := newService(t)

	res, err := svc.EnsureAdmin(ctx, "admin@example.com", "admin-password")
	if err != nil || !res.AccountCreated || !res.ProfileCreated {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	a, err := store.NewAccounts(store.New(pool)).FindByEmail(ctx, "admin@example.com")
	if err != nil || a == nil {
		t.Fatal(err)
	}
	if !a.EmailVerified || !a.IsAdmin || a.Profile.EmployeeNum.String() != "admin" || a.Profile.LastName.String() != "admin" {
		t.Errorf("admin = %+v %+v", a, a.Profile)
	}
	if !strings.HasPrefix(string(a.PasswordHash), "$argon2id$") {
		t.Errorf("hash = %s", a.PasswordHash)
	}
	// 作った管理者でサインインできる
	if _, err := svc.SignIn(ctx, "admin@example.com", "admin-password", RequestInfo{}); err != nil {
		t.Errorf("サインインできません: %v", err)
	}
}

func TestEnsureAdminKeepsExistingPassword(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := newService(t)
	if _, err := svc.EnsureAdmin(ctx, "admin@example.com", "first-password"); err != nil {
		t.Fatal(err)
	}

	// 再起動時に別のパスワードが設定されていても、上書きしない（Python 版と同じ）
	res, err := svc.EnsureAdmin(ctx, "admin@example.com", "second-password")
	if err != nil || res.AccountCreated || res.ProfileCreated {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if _, err := svc.SignIn(ctx, "admin@example.com", "first-password", RequestInfo{}); err != nil {
		t.Errorf("元のパスワードでサインインできません: %v", err)
	}
}

func TestEnsureAdminAddsProfileToExistingAccount(t *testing.T) {
	ctx := context.Background()
	svc, pool, _ := newService(t)
	// 移したデータなどで、アカウントだけがある場合
	if _, err := pool.Exec(ctx, `INSERT INTO users (email, password_hash) VALUES ('admin@example.com', '$legacy-sha256$s$00')`); err != nil {
		t.Fatal(err)
	}

	res, err := svc.EnsureAdmin(ctx, "admin@example.com", "admin-password")
	if err != nil || res.AccountCreated || !res.ProfileCreated {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	a, _ := store.NewAccounts(store.New(pool)).FindByEmail(ctx, "admin@example.com")
	if !a.IsAdmin || a.Profile == nil || a.PasswordHash != "$legacy-sha256$s$00" {
		t.Errorf("admin = %+v", a)
	}
}

func TestEnsureAdminRejectsInvalidSettings(t *testing.T) {
	ctx := context.Background()
	svc, pool, _ := newService(t)

	// パスワードの決まり（8 文字以上）は、起動時の管理者にも同じようにかかる
	if _, err := svc.EnsureAdmin(ctx, "admin@example.com", "short"); err == nil || !strings.Contains(err.Error(), "APP_ADMIN_PASSWORD") {
		t.Errorf("短いパスワード: err = %v", err)
	}
	if _, err := svc.EnsureAdmin(ctx, "not-an-email", "admin-password"); err == nil || !strings.Contains(err.Error(), "APP_ADMIN_EMAIL") {
		t.Errorf("正しくないメールアドレス: err = %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&n); err != nil || n != 0 {
		t.Errorf("users = %d, err = %v", n, err)
	}
}

func TestEnsureAdminConcurrentStartup(t *testing.T) {
	ctx := context.Background()
	svc, pool, _ := newService(t)

	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.EnsureAdmin(ctx, "admin@example.com", "admin-password")
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&n); err != nil || n != 1 {
		t.Errorf("users = %d, err = %v", n, err)
	}
}

// ---- サインイン ----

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
	if tokens.Actor.Email != "old@example.com" || tokens.Actor.Claims["initialized"] != false {
		t.Errorf("actor = %+v", tokens.Actor)
	}
	var hash string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = 'old@example.com'").Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Errorf("保存し直されていません: %s", hash)
	}
	if _, err := svc.SignIn(ctx, "old@example.com", "legacy-pass", RequestInfo{}); err != nil {
		t.Errorf("保存し直した後: err = %v", err)
	}
}

func TestSignInLocksAfterFiveFailuresAndResetUnlocks(t *testing.T) {
	ctx := context.Background()
	svc, _, sent := newService(t)
	if _, _, err := svc.SignUp(ctx, "user@example.com", "right-password"); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 5; i++ {
		if _, err := svc.SignIn(ctx, "user@example.com", "wrong", RequestInfo{}); !errors.Is(err, ErrSignInFailed) {
			t.Fatalf("%d 回目: err = %v", i+1, err)
		}
	}
	if _, err := svc.SignIn(ctx, "user@example.com", "right-password", RequestInfo{}); !errors.Is(err, ErrSignInFailed) {
		t.Errorf("ロック後: err = %v", err)
	}
	if got := sent.subjects(); got != "3回連続でログインに失敗しました,アカウントがロックされました" {
		t.Errorf("メール: %s", got)
	}

	// パスワード再設定でロックが解除される
	if err := svc.SendPasswordResetLink(ctx, "user@example.com"); err != nil {
		t.Fatal(err)
	}
	link := sent.messages[len(sent.messages)-1].Body
	code := link[strings.Index(link, "code=")+5 : strings.Index(link, "\n※")]
	next, _, err := svc.ExchangeResetCode(ctx, code)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.ResetPassword(ctx, next, "brand-new-password"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SignIn(ctx, "user@example.com", "brand-new-password", RequestInfo{}); err != nil {
		t.Errorf("再設定後: err = %v", err)
	}
	// リンクのコードも、設定用のトークンも、一度しか使えない
	if _, _, err := svc.ExchangeResetCode(ctx, code); !errors.Is(err, ErrPasswordTokenNotFound) {
		t.Errorf("リンクの再利用: err = %v", err)
	}
	if err := svc.ResetPassword(ctx, next, "another-password"); !errors.Is(err, ErrPasswordTokenNotFound) {
		t.Errorf("トークンの再利用: err = %v", err)
	}
}

func TestResetPasswordKeepsTokenWhenPasswordIsInvalid(t *testing.T) {
	ctx := context.Background()
	svc, _, sent := newService(t)
	if _, _, err := svc.SignUp(ctx, "user@example.com", "right-password"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SendPasswordResetLink(ctx, "user@example.com"); err != nil {
		t.Fatal(err)
	}
	body := sent.messages[0].Body
	next, _, err := svc.ExchangeResetCode(ctx, body[strings.Index(body, "code=")+5:strings.Index(body, "\n※")])
	if err != nil {
		t.Fatal(err)
	}

	var ve *account.ValidationError
	if err := svc.ResetPassword(ctx, next, "short"); !errors.As(err, &ve) || ve.Fields[0].Field != "password" {
		t.Fatalf("短いパスワード: err = %v", err)
	}
	// 失敗したときは何も変わらず、同じトークンでやり直せる
	if err := svc.ResetPassword(ctx, next, "long-enough-password"); err != nil {
		t.Errorf("やり直し: err = %v", err)
	}
}

func TestCreateUserIsAtomic(t *testing.T) {
	ctx := context.Background()
	svc, pool, sent := newService(t)
	admin := &Actor{IsAdmin: true}
	in := func(email, num string) CreateUserInput {
		last, first := "山田", "太郎"
		return CreateUserInput{Email: &email, ProfileInput: account.ProfileInput{EmployeeNum: &num, LastName: &last, FirstName: &first}}
	}
	if _, err := svc.CreateUser(ctx, admin, in("a@example.com", "A001")); err != nil {
		t.Fatal(err)
	}

	// 社員番号が重複したら、アカウントも作らない
	if _, err := svc.CreateUser(ctx, admin, in("b@example.com", "A001")); !errors.Is(err, account.ErrDuplicateEmployeeNum) {
		t.Fatalf("err = %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users WHERE email = 'b@example.com'").Scan(&n); err != nil || n != 0 {
		t.Errorf("途中まで作られました: %d %v", n, err)
	}
	if got := sent.subjects(); got != "ユーザー作成のお知らせ" {
		t.Errorf("メール: %s", got)
	}
	if _, err := svc.CreateUser(ctx, &Actor{}, in("c@example.com", "A003")); !errors.Is(err, ErrNotAllowedCreateUser) {
		t.Errorf("管理者でない: err = %v", err)
	}
}

func TestRefreshKeepsUsedRefreshTokenValid(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := newService(t)
	_, tokens, err := svc.SignUp(ctx, "user@example.com", "right-password")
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
	if _, err := svc.Refresh(ctx, tokens.RefreshToken); !errors.Is(err, ErrRefreshSessionNotFound) {
		t.Errorf("サインアウト後: err = %v", err)
	}
}
