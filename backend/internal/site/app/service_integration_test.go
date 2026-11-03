//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
	"github.com/IT-TEPPEN/auth/internal/site/app"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
	"github.com/IT-TEPPEN/auth/internal/site/infra"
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

// pages records which sites were fetched instead of going to the network.
type pages struct{ fetched []string }

func (p *pages) OpenGraph(_ context.Context, site *domain.Site) (domain.OpenGraph, error) {
	p.fetched = append(p.fetched, site.URL().String())
	title := "t"
	return domain.OpenGraph{Title: &title}, nil
}

var admin = app.Actor{AccountID: 1, IsAdmin: true}

func newService(t *testing.T) (*app.Service, *pages) {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	p := &pages{}
	return app.NewService(app.Deps{Sites: infra.NewSites(database.NewDB(pool)), Pages: p}), p
}

func TestOnlyRegisteredSitesAreFetched(t *testing.T) {
	ctx := context.Background()
	svc, p := newService(t)
	raw := "https://Example.COM"
	site, err := svc.Add(ctx, admin, &raw)
	if err != nil || site.URL().String() != "https://example.com/" {
		t.Fatalf("Add = %v, %v", site, err)
	}

	// Compared after normalization, so another spelling of the same URL is the registered site.
	if _, err := svc.OpenGraph(ctx, "https://example.com:443"); err != nil {
		t.Errorf("same site: %v", err)
	}
	for _, u := range []string{"https://example.com/other", "http://example.com/", "not a url"} {
		if _, err := svc.OpenGraph(ctx, u); !errors.Is(err, app.ErrNotRegistered) {
			t.Errorf("%q: %v", u, err)
		}
	}
	if fmt.Sprint(p.fetched) != "[https://example.com/]" {
		t.Errorf("fetched = %v", p.fetched)
	}

	if err := svc.Delete(ctx, admin, site.ID().Int64()); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.OpenGraph(ctx, raw); !errors.Is(err, app.ErrNotRegistered) {
		t.Errorf("after delete: %v", err)
	}
}

func TestAddChecksPermissionBeforeURL(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t)
	bad := "ftp://example.com"
	if _, err := svc.Add(ctx, app.Actor{AccountID: 2}, &bad); !errors.Is(err, app.ErrNotAllowedAdd) {
		t.Errorf("not admin: %v", err)
	}
	if _, err := svc.Add(ctx, admin, &bad); !errors.Is(err, domain.ErrInvalidURL) {
		t.Errorf("bad URL: %v", err)
	}
	if _, err := svc.Add(ctx, admin, nil); !errors.Is(err, domain.ErrInvalidURL) {
		t.Errorf("nil URL: %v", err)
	}
	if err := svc.Delete(ctx, admin, 999); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("unknown site: %v", err)
	}
}
