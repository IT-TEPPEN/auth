//go:build integration

package bootstrap

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/infrastructure/database"
	"github.com/IT-TEPPEN/auth/internal/infrastructure/password"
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

func newDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

type admin struct {
	id                       int64
	hash                     string
	verified, isAdmin        bool
	employeeNum, last, first string
}

func loadAdmin(t *testing.T, pool *pgxpool.Pool, email string) admin {
	t.Helper()
	var a admin
	err := pool.QueryRow(context.Background(), `
SELECT u.id, u.password_hash, u.email_verified, u.is_admin, p.employee_num, p.last_name, p.first_name
  FROM users u JOIN user_profiles p ON p.user_id = u.id WHERE u.email = $1`, email).
		Scan(&a.id, &a.hash, &a.verified, &a.isAdmin, &a.employeeNum, &a.last, &a.first)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestEnsureAdminCreatesAccountAndProfile(t *testing.T) {
	ctx := context.Background()
	pool := newDB(t)

	res, err := EnsureAdmin(ctx, pool, "admin@example.com", "admin-password")
	if err != nil {
		t.Fatal(err)
	}
	if !res.AccountCreated || !res.ProfileCreated {
		t.Errorf("result = %+v", res)
	}
	a := loadAdmin(t, pool, "admin@example.com")
	if !a.verified || !a.isAdmin || a.employeeNum != "admin" || a.last != "admin" || a.first != "admin" {
		t.Errorf("admin = %+v", a)
	}
	if !strings.HasPrefix(a.hash, "$argon2id$") {
		t.Errorf("hash = %s", a.hash)
	}
	if ok, _, err := password.Verify(a.hash, "admin-password"); !ok || err != nil {
		t.Errorf("パスワードを照合できません: ok=%v err=%v", ok, err)
	}
}

func TestEnsureAdminIsIdempotentAndKeepsPassword(t *testing.T) {
	ctx := context.Background()
	pool := newDB(t)
	if _, err := EnsureAdmin(ctx, pool, "admin@example.com", "first"); err != nil {
		t.Fatal(err)
	}
	before := loadAdmin(t, pool, "admin@example.com")

	// 再起動時に別のパスワードが設定されていても、上書きしない（Python 版と同じ）
	res, err := EnsureAdmin(ctx, pool, "admin@example.com", "second")
	if err != nil {
		t.Fatal(err)
	}
	if res.AccountCreated || res.ProfileCreated {
		t.Errorf("result = %+v", res)
	}
	if after := loadAdmin(t, pool, "admin@example.com"); after != before {
		t.Errorf("変わりました: before=%+v after=%+v", before, after)
	}
}

func TestEnsureAdminAddsProfileToExistingAccount(t *testing.T) {
	ctx := context.Background()
	pool := newDB(t)
	// 移行したデータなどで、アカウントだけがある場合
	var id int64
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, email_verified, password_hash)
		VALUES ('admin@example.com', false, '$legacy-sha256$s$00') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}

	res, err := EnsureAdmin(ctx, pool, "admin@example.com", "admin-password")
	if err != nil {
		t.Fatal(err)
	}
	if res.AccountCreated || !res.ProfileCreated {
		t.Errorf("result = %+v", res)
	}
	a := loadAdmin(t, pool, "admin@example.com")
	if a.id != id || !a.isAdmin || a.hash != "$legacy-sha256$s$00" || a.verified {
		t.Errorf("admin = %+v", a)
	}
}

func TestEnsureAdminConcurrentStartup(t *testing.T) {
	ctx := context.Background()
	pool := newDB(t)

	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := EnsureAdmin(ctx, pool, "admin@example.com", "admin-password")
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

func TestEnsureAdminRequiresPasswordForNewAccount(t *testing.T) {
	if _, err := EnsureAdmin(context.Background(), newDB(t), "admin@example.com", ""); err == nil {
		t.Error("パスワードなしで作れました")
	}
}

func TestEnsureAdminSkipsWithoutEmail(t *testing.T) {
	res, err := EnsureAdmin(context.Background(), newDB(t), "", "")
	if err != nil || res.AccountCreated || res.ProfileCreated {
		t.Errorf("res=%+v err=%v", res, err)
	}
}
