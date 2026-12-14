//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/client/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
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

type auditEvents struct{ events []audit.Event }

func (a *auditEvents) Record(_ context.Context, e audit.Event) error {
	if err := e.Validate(); err != nil {
		return err
	}
	a.events = append(a.events, e)
	return nil
}

type apisFixture struct {
	db     *database.DB
	events *auditEvents
	now    time.Time
	apis   *infra.PostgresAPIRepository
}

func newAPIs(t *testing.T) *apisFixture {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	f := &apisFixture{db: database.NewDB(pool), events: &auditEvents{}, now: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}
	f.apis = infra.NewPostgresAPIRepository(f.db, f.events)
	return f
}

func (f *apisFixture) keep(issuerURL string, schemes domain.Schemes) error {
	u := app.NewKeepSelfAPIUsecase(app.KeepSelfAPIDeps{APIRepository: f.apis, Now: func() time.Time { return f.now }})
	return u.Run(context.Background(), app.KeepSelfAPIInput{IssuerURL: issuerURL, Schemes: schemes})
}

func (f *apisFixture) list(t *testing.T) []*domain.API {
	t.Helper()
	out, err := app.NewListAPIsUsecase(app.ListAPIsDeps{APIRepository: f.apis}).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return out.APIs
}

func (f *apisFixture) get(id string) (*domain.API, error) {
	out, err := app.NewGetAPIUsecase(app.GetAPIDeps{APIRepository: f.apis}).Run(context.Background(), app.GetAPIInput{APIID: id})
	return out.API, err
}

// describe shows an API as "id identifier vN scope=description,...".
func describe(api *domain.API) string {
	var scopes []string
	for _, scope := range api.Scopes() {
		scopes = append(scopes, scope.Name().String()+"="+scope.Description().String())
	}
	return fmt.Sprintf("%s %s v%d %s", api.ID(), api.Identifier(), api.Version(), strings.Join(scopes, ","))
}

const selfScopes = "users:read=ユーザーの一覧と詳細を読む,organizations:read=組織とメンバーを読む,sites:read=サイトを読む"

func TestKeepSelfAPIRegistersTheAuthAppsOwnAPI(t *testing.T) {
	f := newAPIs(t)
	if err := f.keep("https://auth.example", domain.HTTPSOnly); err != nil {
		t.Fatal(err)
	}
	apis := f.list(t)
	if len(apis) != 1 || describe(apis[0]) != "api-selfauth https://auth.example/api v1 "+selfScopes || apis[0].Name().String() != "認証アプリ" ||
		!apis[0].CreatedAt().Equal(f.now) {
		t.Fatalf("apis = %v", apis)
	}
	if len(f.events.events) != 1 {
		t.Fatalf("events = %+v", f.events.events)
	}
	created := f.events.events[0]
	if created.Actor != audit.SystemActor || created.Action != "apis:create" || created.Target.ID != "api-selfauth" ||
		created.Details["identifier"] != "https://auth.example/api" ||
		!slices.Equal(created.Details["scopes"].([]string), []string{"users:read", "organizations:read", "sites:read"}) {
		t.Errorf("event = %+v", created)
	}

	// Every start runs it again: nothing changes and nothing is recorded.
	f.now = f.now.Add(time.Hour)
	if err := f.keep("https://auth.example", domain.HTTPSOnly); err != nil {
		t.Fatal(err)
	}
	if apis := f.list(t); describe(apis[0]) != "api-selfauth https://auth.example/api v1 "+selfScopes || len(f.events.events) != 1 {
		t.Errorf("apis = %v, events = %+v", apis, f.events.events)
	}
}

func TestKeepSelfAPIFollowsIssuerURL(t *testing.T) {
	f := newAPIs(t)
	if err := f.keep("https://auth.example", domain.HTTPSOnly); err != nil {
		t.Fatal(err)
	}
	f.events.events = nil
	f.now = f.now.Add(time.Hour)
	if err := f.keep("https://new.example/auth", domain.HTTPSOnly); err != nil {
		t.Fatal(err)
	}
	api, err := f.get("api-selfauth")
	if err != nil {
		t.Fatal(err)
	}
	if describe(api) != "api-selfauth https://new.example/auth/api v2 "+selfScopes || !api.UpdatedAt().Equal(f.now) {
		t.Errorf("api = %s, updated %v", describe(api), api.UpdatedAt())
	}
	if len(f.events.events) != 1 {
		t.Fatalf("events = %+v", f.events.events)
	}
	updated := f.events.events[0]
	before, after := updated.Details["before"].(map[string]any), updated.Details["after"].(map[string]any)
	if updated.Actor != audit.SystemActor || updated.Action != "apis:update" || updated.Target.ID != "api-selfauth" ||
		before["identifier"] != "https://auth.example/api" || after["identifier"] != "https://new.example/auth/api" ||
		before["scopes"] != nil || after["scopes"] != nil {
		t.Errorf("event = %+v", updated)
	}
}

// A newer version may change the scopes in the code; the server that starts puts them in the table.
func TestKeepSelfAPIFollowsTheCode(t *testing.T) {
	f := newAPIs(t)
	if err := f.keep("https://auth.example", domain.HTTPSOnly); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, sql := range []string{
		`DELETE FROM api_scopes WHERE name = 'sites:read'`,
		`UPDATE api_scopes SET description = '古い説明' WHERE name = 'users:read'`,
		`INSERT INTO api_scopes (api_id, name, description, position) VALUES ('api-selfauth', 'old:scope', '', 9)`,
	} {
		if _, err := f.db.Q(ctx).Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	f.events.events = nil
	if err := f.keep("https://auth.example", domain.HTTPSOnly); err != nil {
		t.Fatal(err)
	}
	api, err := f.get("api-selfauth")
	if err != nil {
		t.Fatal(err)
	}
	if describe(api) != "api-selfauth https://auth.example/api v2 "+selfScopes {
		t.Errorf("api = %s", describe(api))
	}
	before, after := f.events.events[0].Details["before"].(map[string]any), f.events.events[0].Details["after"].(map[string]any)
	if !slices.Equal(before["scopes"].([]string), []string{"users:read", "organizations:read", "old:scope"}) ||
		!slices.Equal(after["scopes"].([]string), []string{"users:read", "organizations:read", "sites:read"}) || before["identifier"] != nil {
		t.Errorf("details = %+v", f.events.events[0].Details)
	}
}

func TestKeepSelfAPIRefusals(t *testing.T) {
	f := newAPIs(t)
	if err := f.keep("http://localhost:8000", domain.HTTPSOnly); !errors.Is(err, domain.ErrInvalidIdentifier) {
		t.Errorf("http outside development: %v", err)
	}
	if err := f.keep("http://localhost:8000", domain.HTTPOrHTTPS); err != nil {
		t.Errorf("http in development: %v", err)
	}

	// Another API already has the identifier.
	f = newAPIs(t)
	ctx := context.Background()
	if _, err := f.db.Q(ctx).Exec(ctx, `INSERT INTO apis (id, identifier, name, description, version, created_at, updated_at)
		VALUES ('api-other001', 'https://auth.example/api', 'other', '', 1, now(), now())`); err != nil {
		t.Fatal(err)
	}
	if err := f.keep("https://auth.example", domain.HTTPSOnly); !errors.Is(err, domain.ErrDuplicateIdentifier) {
		t.Errorf("duplicate identifier: %v", err)
	}
	if len(f.events.events) != 0 {
		t.Errorf("events = %+v", f.events.events)
	}
}

func TestGetAPI(t *testing.T) {
	f := newAPIs(t)
	if apis := f.list(t); len(apis) != 0 {
		t.Errorf("before registering: %v", apis)
	}
	if err := f.keep("https://auth.example", domain.HTTPSOnly); err != nil {
		t.Fatal(err)
	}
	if api, err := f.get("api-selfauth"); err != nil || !api.IsSelf() {
		t.Errorf("api = %v, err = %v", api, err)
	}
	for _, id := range []string{"api-unknown1", "selfauth", ""} {
		if _, err := f.get(id); !errors.Is(err, domain.ErrAPINotFound) {
			t.Errorf("get(%q) = %v", id, err)
		}
	}
}
