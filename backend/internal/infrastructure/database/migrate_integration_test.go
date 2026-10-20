//go:build integration

package database

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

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
