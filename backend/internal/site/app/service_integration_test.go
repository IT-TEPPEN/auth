//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/audit/audittest"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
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

var admin = principaltest.User(1, true)

func newService(t *testing.T) (*app.Service, *pages) {
	t.Helper()
	svc, p, _ := newServiceAndLog(t)
	return svc, p
}

func newServiceAndLog(t *testing.T) (*app.Service, *pages, *audittest.Log) {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	db := database.NewDB(pool)
	p, log := &pages{}, &audittest.Log{}
	return app.NewService(app.Deps{Tx: db, Audit: log, Sites: infra.NewSites(db), Pages: p}), p, log
}

func TestChangesAreAudited(t *testing.T) {
	ctx := context.Background()
	svc, _, log := newServiceAndLog(t)
	raw := "https://Example.COM"
	site, err := svc.Add(ctx, admin, &raw)
	if err != nil {
		t.Fatal(err)
	}
	id := site.ID().Int64()
	// The HTTP layer records refusals (audit.Denial); the use case does not.
	err = svc.Delete(ctx, principaltest.User(2, false), id)
	if d := new(audit.Denial); !errors.As(err, &d) || !errors.Is(err, app.ErrNotAllowedDelete) || d.Action != "sites:delete" ||
		*d.Target != (audit.Target{Type: "sites", ID: fmt.Sprint(id)}) {
		t.Errorf("err = %v, denial = %+v", err, d)
	}
	if err := svc.Delete(ctx, admin, id); err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("user/1 sites:create sites/%d success\nuser/1 sites:delete sites/%d success", id, id)
	if got := log.Summary(); got != want {
		t.Errorf("audit log:\n%s\nwant:\n%s", got, want)
	}
	if got, want := log.Details(), "map[url:https://example.com/]\nmap[url:https://example.com/]"; got != want {
		t.Errorf("details:\n%s\nwant:\n%s", got, want)
	}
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
	if _, err := svc.Add(ctx, principaltest.User(2, false), &bad); !errors.Is(err, app.ErrNotAllowedAdd) {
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
