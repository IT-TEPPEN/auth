//go:build integration

package database

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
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

func TestMigrateCreatesSchema(t *testing.T) {
	ctx := context.Background()
	pool := pg.Connect(t, pg.NewDatabase(t))

	applied, err := Migrate(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	ms, _ := Migrations()
	if len(applied) != len(ms) {
		t.Errorf("適用したマイグレーション: %v", applied)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&n); err != nil {
		t.Fatalf("users テーブルがありません: %v", err)
	}
}

func TestMigrateTwiceIsNoop(t *testing.T) {
	ctx := context.Background()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	applied, err := Migrate(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	if len(applied) != 0 {
		t.Errorf("2 回目に適用したマイグレーション: %v", applied)
	}
}

func TestMigrateRejectsUnknownVersion(t *testing.T) {
	ctx := context.Background()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ('9999_future')"); err != nil {
		t.Fatal(err)
	}

	if _, err := Migrate(ctx, pool); err == nil || !strings.Contains(err.Error(), "9999_future") {
		t.Errorf("err = %v", err)
	}
}

// A version knows only the migrations up to its release; the next release adds more.
func migrationsUpTo(t *testing.T, last string) []Migration {
	t.Helper()
	ms, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	for i, m := range ms {
		if m.Version == last {
			return ms[:i+1]
		}
	}
	t.Fatalf("%s がありません", last)
	return nil
}

func TestMigrateRunsOnNewerMigrationsThatAllowRollback(t *testing.T) {
	ctx := context.Background()
	pool := pg.Connect(t, pg.NewDatabase(t))
	previous := migrationsUpTo(t, "0004_email_case_insensitive")
	next := append(append([]Migration{}, previous...),
		Migration{Version: "9001_next", SQL: "CREATE TABLE next_a (id int)", RollbackTo: "0004_email_case_insensitive"},
		Migration{Version: "9002_next", SQL: "CREATE TABLE next_b (id int)", RollbackTo: "0004_email_case_insensitive"},
	)
	if _, err := migrate(ctx, pool, next); err != nil {
		t.Fatal(err)
	}

	applied, err := migrate(ctx, pool, previous)
	if err != nil {
		t.Fatalf("1 つ前の版が起動しません: %v", err)
	}
	if len(applied) != 0 {
		t.Errorf("適用したマイグレーション: %v", applied)
	}
	// and back to the newer version
	if applied, err := migrate(ctx, pool, next); err != nil || len(applied) != 0 {
		t.Errorf("applied = %v, err = %v", applied, err)
	}
}

func TestMigrateRejectsNewerMigrationsThatDoNotAllowRollback(t *testing.T) {
	previous := migrationsUpTo(t, "0004_email_case_insensitive")
	for name, added := range map[string][]Migration{
		"no rollback-to": {{Version: "9001_next", SQL: "SELECT 1"}},
		// two releases ahead: 9002 allows going back to 9001's release only
		"two releases": {
			{Version: "9001_next", SQL: "SELECT 1", RollbackTo: "0004_email_case_insensitive"},
			{Version: "9002_after", SQL: "SELECT 1", RollbackTo: "9001_next"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			pool := pg.Connect(t, pg.NewDatabase(t))
			if _, err := migrate(ctx, pool, append(append([]Migration{}, previous...), added...)); err != nil {
				t.Fatal(err)
			}
			last := added[len(added)-1].Version
			if _, err := migrate(ctx, pool, previous); err == nil || !strings.Contains(err.Error(), last) {
				t.Errorf("err = %v", err)
			}
		})
	}
}

// Databases migrated before rollback_to existed (1.1.1 and earlier) get the column.
func TestMigrateAddsRollbackToColumn(t *testing.T) {
	ctx := context.Background()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := pool.Exec(ctx, `CREATE TABLE schema_migrations (version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now());
INSERT INTO schema_migrations (version) VALUES ('0001_initial')`); err != nil {
		t.Fatal(err)
	}
	if _, err := migrate(ctx, pool, migrationsUpTo(t, "0001_initial")); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM schema_migrations WHERE rollback_to IS NULL").Scan(&n); err != nil || n != 1 {
		t.Errorf("n = %d, err = %v", n, err)
	}
}

// 0007 makes existing owners managers, and keeps doing so for system users the previous release creates.
func TestSystemUserOwnersBecomeManagers(t *testing.T) {
	ctx := context.Background()
	pool := pg.Connect(t, pg.NewDatabase(t))
	all, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := migrate(ctx, pool, migrationsUpTo(t, "0006_user_deactivation")); err != nil {
		t.Fatal(err)
	}
	insert := func(id string) {
		t.Helper()
		if _, err := pool.Exec(ctx, "INSERT INTO system_users (id, name, owner_id, is_active) VALUES ($1, $1, 1, true)", id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, "INSERT INTO users (id, email, password_hash) VALUES (1, 'a@example.com', 'x')"); err != nil {
		t.Fatal(err)
	}
	insert("sysuser-before")
	if _, err := migrate(ctx, pool, all); err != nil {
		t.Fatal(err)
	}
	insert("sysuser-after")

	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM system_user_managers WHERE account_id = 1").Scan(&n); err != nil || n != 2 {
		t.Errorf("managers = %d, err = %v", n, err)
	}
}
