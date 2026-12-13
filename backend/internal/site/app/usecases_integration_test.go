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
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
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

// fakePageReader records which sites were fetched instead of going to the network.
type fakePageReader struct{ fetched []string }

func (reader *fakePageReader) OpenGraph(_ context.Context, site *domain.Site) (domain.OpenGraph, error) {
	reader.fetched = append(reader.fetched, site.URL().String())
	title := "t"
	return domain.OpenGraph{Title: &title}, nil
}

var admin = principaltest.User(1, true)

type usecases struct {
	add            *app.AddSiteUsecase
	remove         *app.DeleteSiteUsecase
	fetchOpenGraph *app.FetchOpenGraphUsecase
}

func (u usecases) Add(ctx context.Context, actor principal.Principal, url *string) (*domain.Site, error) {
	output, err := u.add.Run(ctx, app.AddSiteInput{Actor: actor, URL: url})
	return output.Site, err
}

func (u usecases) Delete(ctx context.Context, actor principal.Principal, id int64) error {
	return u.remove.Run(ctx, app.DeleteSiteInput{Actor: actor, SiteID: id})
}

func (u usecases) OpenGraph(ctx context.Context, url string) (domain.OpenGraph, error) {
	output, err := u.fetchOpenGraph.Run(ctx, app.FetchOpenGraphInput{URL: url})
	return output.OpenGraph, err
}

func newService(t *testing.T) (usecases, *fakePageReader) {
	t.Helper()
	service, pageReader, _ := newServiceAndLog(t)
	return service, pageReader
}

func newServiceAndLog(t *testing.T) (usecases, *fakePageReader, *audittest.Log) {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	db := database.NewDB(pool)
	pageReader, log := &fakePageReader{}, &audittest.Log{}
	sites := infra.NewPostgresSiteRepository(db, log)
	return usecases{
		add:    app.NewAddSiteUsecase(app.AddSiteDeps{SiteRepository: sites}),
		remove: app.NewDeleteSiteUsecase(app.DeleteSiteDeps{SiteRepository: sites}),
		fetchOpenGraph: app.NewFetchOpenGraphUsecase(app.FetchOpenGraphDeps{
			SiteRepository: sites, PageReaderPort: pageReader,
		}),
	}, pageReader, log
}

func TestChangesAreAudited(t *testing.T) {
	ctx := context.Background()
	service, _, log := newServiceAndLog(t)
	raw := "https://Example.COM"
	site, err := service.Add(ctx, admin, &raw)
	if err != nil {
		t.Fatal(err)
	}
	id := site.ID().Int64()
	// The HTTP layer records refusals (audit.Denial); the use case does not.
	err = service.Delete(ctx, principaltest.User(2, false), id)
	if d := new(audit.Denial); !errors.As(err, &d) || !errors.Is(err, app.ErrNotAllowedDelete) || d.Action != "sites:delete" ||
		*d.Target != (audit.Target{Type: "sites", ID: fmt.Sprint(id)}) {
		t.Errorf("err = %v, denial = %+v", err, d)
	}
	if err := service.Delete(ctx, admin, id); err != nil {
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
	service, pageReader := newService(t)
	raw := "https://Example.COM"
	site, err := service.Add(ctx, admin, &raw)
	if err != nil || site.URL().String() != "https://example.com/" {
		t.Fatalf("Add = %v, %v", site, err)
	}

	// Compared after normalization, so another spelling of the same URL is the registered site.
	if _, err := service.OpenGraph(ctx, "https://example.com:443"); err != nil {
		t.Errorf("same site: %v", err)
	}
	for _, u := range []string{"https://example.com/other", "http://example.com/", "not a url"} {
		if _, err := service.OpenGraph(ctx, u); !errors.Is(err, app.ErrNotRegistered) {
			t.Errorf("%q: %v", u, err)
		}
	}
	if fmt.Sprint(pageReader.fetched) != "[https://example.com/]" {
		t.Errorf("fetched = %v", pageReader.fetched)
	}

	if err := service.Delete(ctx, admin, site.ID().Int64()); err != nil {
		t.Fatal(err)
	}
	if _, err := service.OpenGraph(ctx, raw); !errors.Is(err, app.ErrNotRegistered) {
		t.Errorf("after delete: %v", err)
	}
}

func TestAddChecksPermissionBeforeURL(t *testing.T) {
	ctx := context.Background()
	service, _ := newService(t)
	bad := "ftp://example.com"
	if _, err := service.Add(ctx, principaltest.User(2, false), &bad); !errors.Is(err, app.ErrNotAllowedAdd) {
		t.Errorf("not admin: %v", err)
	}
	if _, err := service.Add(ctx, admin, &bad); !errors.Is(err, domain.ErrInvalidURL) {
		t.Errorf("bad URL: %v", err)
	}
	if _, err := service.Add(ctx, admin, nil); !errors.Is(err, domain.ErrInvalidURL) {
		t.Errorf("nil URL: %v", err)
	}
	if err := service.Delete(ctx, admin, 999); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("unknown site: %v", err)
	}
}
