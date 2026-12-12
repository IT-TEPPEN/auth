//go:build integration

package infra_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
	"github.com/IT-TEPPEN/auth/internal/systemuser/infra"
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

// A write this code does not make, such as one by the previous release during a deploy, is a conflict too.
func TestSaveDetectsAnyWriteSinceFind(t *testing.T) {
	ctx := context.Background()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES (7, 'a@example.com', 'x')`); err != nil {
		t.Fatal(err)
	}
	repository := infra.NewPostgresSystemUserRepository(database.NewDB(pool))
	id, err := repository.NextID(ctx)
	if err != nil {
		t.Fatal(err)
	}
	name, _ := domain.NewName("batch")
	owner, _ := domain.NewAccountID(7)
	now := time.Now()
	created, err := domain.NewSystemUser(id, name, owner, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.Save(ctx, created); err != nil {
		t.Fatal(err)
	}

	found, err := repository.Find(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE system_users SET is_active = false WHERE id = $1`, id.String()); err != nil {
		t.Fatal(err)
	}
	renamed, _ := domain.NewName("renamed")
	if err := found.Rename(renamed, now); err != nil {
		t.Fatal(err)
	}
	if err := repository.Save(ctx, found); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("Save after another write: %v", err)
	}

	again, err := repository.Find(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if err := again.Rename(renamed, now); err != nil {
		t.Fatal(err)
	}
	if err := repository.Save(ctx, again); err != nil {
		t.Errorf("Save after reading again: %v", err)
	}
}
