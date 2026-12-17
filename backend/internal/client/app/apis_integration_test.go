//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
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
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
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
	apps   *infra.PostgresAppRepository
}

func newAPIs(t *testing.T) *apisFixture {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	f := &apisFixture{db: database.NewDB(pool), events: &auditEvents{}, now: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}
	f.apis = infra.NewPostgresAPIRepository(f.db, f.events)
	f.apps = infra.NewPostgresAppRepository(f.db, f.events)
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
	var violation *domain.Violation
	if err := f.keep("http://localhost:8000", domain.HTTPSOnly); !errors.As(err, &violation) || violation.Kind != domain.KindInvalidFormat {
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

var (
	apiOwner    = principaltest.User(7, false)
	apiNotOwner = principaltest.User(8, false)
	apiAdmin    = principaltest.User(1, true)
)

const issuer = "https://auth.example"

// newApp makes an app that apiOwner owns.
func (f *apisFixture) newApp(t *testing.T, name string) string {
	t.Helper()
	out, err := app.NewCreateAppUsecase(app.CreateAppDeps{AppRepository: f.apps}).
		Run(context.Background(), app.CreateAppInput{Actor: apiOwner, App: domain.AppInput{Name: name}})
	if err != nil {
		t.Fatal(err)
	}
	return out.App.ID().String()
}

func (f *apisFixture) register(actor principal.Principal, appID string, in domain.APIInput) (*domain.API, error) {
	u := app.NewRegisterAPIUsecase(app.RegisterAPIDeps{APIRepository: f.apis, AppRepository: f.apps, Now: func() time.Time { return f.now }})
	out, err := u.Run(context.Background(), app.RegisterAPIInput{Actor: actor, AppID: appID, API: in, IssuerURL: issuer, Schemes: domain.HTTPSOnly})
	return out.API, err
}

var ordersAPI = domain.APIInput{
	Name: "注文", Description: "注文の API",
	Scopes: []domain.ScopeInput{{Name: "orders:read", Description: "読む"}, {Name: "orders:write"}},
}

func TestOwnersRegisterTheirAppsAPI(t *testing.T) {
	f := newAPIs(t)
	appID := f.newApp(t, "注文")
	f.events.events = nil
	registered, err := f.register(apiOwner, appID, ordersAPI)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := f.get(registered.ID().String())
	if err != nil {
		t.Fatal(err)
	}
	id := stored.ID().String()
	if !strings.HasPrefix(id, "api-") || stored.IsSelf() || stored.App().String() != appID ||
		describe(stored) != id+" https://auth.example/apis/"+id+" v1 orders:read=読む,orders:write=" ||
		stored.Name().String() != "注文" || stored.Description().String() != "注文の API" || !stored.CreatedAt().Equal(f.now) {
		t.Errorf("stored = %s", describe(stored))
	}
	if len(f.events.events) != 1 {
		t.Fatalf("events = %+v", f.events.events)
	}
	created := f.events.events[0]
	if created.Actor != audit.UserActor(7) || created.Action != "apis:create" || created.Target.ID != id ||
		created.Details["app_id"] != appID || created.Details["identifier"] != "https://auth.example/apis/"+id ||
		!slices.Equal(created.Details["scopes"].([]string), []string{"orders:read", "orders:write"}) {
		t.Errorf("event = %+v", created)
	}
	// Administrators too, to restore apps left without an owner.
	if _, err := f.register(apiAdmin, f.newApp(t, "在庫"), domain.APIInput{Name: "在庫"}); err != nil {
		t.Errorf("admin: %v", err)
	}
}

func TestRegisterAPIRefusals(t *testing.T) {
	f := newAPIs(t)
	if err := f.keep(issuer, domain.HTTPSOnly); err != nil {
		t.Fatal(err)
	}
	appID := f.newApp(t, "注文")
	if _, err := f.register(apiOwner, appID, ordersAPI); err != nil {
		t.Fatal(err)
	}
	f.events.events = nil

	var denial *audit.Denial
	other := f.newApp(t, "在庫")
	f.events.events = nil
	if _, err := f.register(apiNotOwner, other, domain.APIInput{Name: "在庫"}); !errors.Is(err, app.ErrNotAllowedRegisterAPI) ||
		!errors.As(err, &denial) || denial.Action != "apis:create" || denial.Target != nil || denial.Details["app_id"] != other {
		t.Errorf("not an owner: %v", err)
	}
	var invalid *domain.ValidationError
	if _, err := f.register(apiNotOwner, "app-unknown1", domain.APIInput{}); !errors.As(err, &invalid) {
		t.Errorf("an input error comes before the rest: %v", err)
	}
	for _, unknown := range []string{"app-unknown1", "api-selfauth", ""} {
		if _, err := f.register(apiOwner, unknown, domain.APIInput{Name: "a"}); !errors.Is(err, domain.ErrAppNotFound) {
			t.Errorf("%q: %v", unknown, err)
		}
	}
	if _, err := f.register(apiOwner, appID, domain.APIInput{Name: "二つ目"}); !errors.Is(err, domain.ErrAppHasAPI) {
		t.Errorf("a second API: %v", err)
	}
	u := app.NewRegisterAPIUsecase(app.RegisterAPIDeps{APIRepository: f.apis, AppRepository: f.apps})
	if _, err := u.Run(context.Background(), app.RegisterAPIInput{Actor: apiOwner, AppID: other, API: domain.APIInput{Name: "a"}, Schemes: domain.HTTPSOnly}); !errors.Is(err, app.ErrNoIssuerURL) {
		t.Errorf("without ISSUER_URL: %v", err)
	}
	if apis := f.list(t); len(apis) != 2 || len(f.events.events) != 0 {
		t.Errorf("apis = %d, events = %+v", len(apis), f.events.events)
	}
}

func (f *apisFixture) change(actor principal.Principal, id string, version int64, identifier *string, change domain.APIChangeInput) (*domain.API, error) {
	u := app.NewChangeAPIUsecase(app.ChangeAPIDeps{APIRepository: f.apis, AppRepository: f.apps, Now: func() time.Time { return f.now }})
	out, err := u.Run(context.Background(), app.ChangeAPIInput{
		Actor: actor, APIID: id, Version: version, Identifier: identifier, Change: change,
	})
	return out.API, err
}

func TestChangeAPI(t *testing.T) {
	f := newAPIs(t)
	orders, err := f.register(apiOwner, f.newApp(t, "注文"), ordersAPI)
	if err != nil {
		t.Fatal(err)
	}
	id := orders.ID().String()
	identifier := orders.Identifier().String()
	f.events.events = nil
	f.now = f.now.Add(time.Hour)

	name, description := "受注", ""
	scopes := []domain.ScopeInput{{Name: "orders:write", Description: "書く"}, {Name: "orders:cancel"}}
	changed, err := f.change(apiOwner, id, 1, nil, domain.APIChangeInput{Name: &name, Description: &description, Scopes: &scopes})
	if err != nil {
		t.Fatal(err)
	}
	stored, err := f.get(id)
	if err != nil {
		t.Fatal(err)
	}
	want := id + " " + identifier + " v2 orders:write=書く,orders:cancel="
	if describe(changed) != want || describe(stored) != want || stored.Name().String() != "受注" || stored.Description().String() != "" ||
		!stored.UpdatedAt().Equal(f.now) {
		t.Errorf("changed = %s, stored = %s", describe(changed), describe(stored))
	}
	if len(f.events.events) != 1 {
		t.Fatalf("events = %+v", f.events.events)
	}
	updated := f.events.events[0]
	before, after := updated.Details["before"].(map[string]any), updated.Details["after"].(map[string]any)
	if updated.Actor != audit.UserActor(7) || updated.Action != "apis:update" || updated.Target.ID != id ||
		before["name"] != "注文" || after["name"] != "受注" || before["description"] != "注文の API" || after["description"] != "" ||
		!slices.Equal(before["scopes"].([]string), []string{"orders:read", "orders:write"}) ||
		!slices.Equal(after["scopes"].([]string), []string{"orders:write", "orders:cancel"}) {
		t.Errorf("event = %+v", updated)
	}

	// Sending back what was read changes nothing and records nothing.
	if _, err := f.change(apiOwner, id, 2, &identifier, domain.APIChangeInput{Name: &name}); err != nil {
		t.Fatal(err)
	}
	if stored, _ := f.get(id); stored.Version() != 2 || len(f.events.events) != 1 {
		t.Errorf("version = %d, events = %+v", stored.Version(), f.events.events)
	}

	// A description of a scope alone is a change; the audit record names no scope. Administrators
	// change it too.
	scopes[1].Description = "取り消す"
	if _, err := f.change(apiAdmin, id, 2, nil, domain.APIChangeInput{Scopes: &scopes}); err != nil {
		t.Fatal(err)
	}
	if stored, _ := f.get(id); describe(stored) != id+" "+identifier+" v3 orders:write=書く,orders:cancel=取り消す" ||
		len(f.events.events) != 2 || len(f.events.events[1].Details["before"].(map[string]any)) != 0 {
		t.Errorf("stored = %s, events = %+v", describe(stored), f.events.events)
	}
}

func TestChangeAPIRefusals(t *testing.T) {
	f := newAPIs(t)
	if err := f.keep(issuer, domain.HTTPSOnly); err != nil {
		t.Fatal(err)
	}
	orders, err := f.register(apiOwner, f.newApp(t, "注文"), ordersAPI)
	if err != nil {
		t.Fatal(err)
	}
	id := orders.ID().String()
	f.events.events = nil
	name, empty, other := "a", "", "https://other.example"
	change := domain.APIChangeInput{Name: &name}

	var denial *audit.Denial
	if _, err := f.change(apiNotOwner, id, 1, nil, change); !errors.Is(err, app.ErrNotAllowedChangeAPI) ||
		!errors.As(err, &denial) || denial.Action != "apis:update" || denial.Target.ID != id {
		t.Errorf("not an owner: %v", err)
	}
	var invalid *domain.ValidationError
	if _, err := f.change(apiNotOwner, id, 1, nil, domain.APIChangeInput{Name: &empty}); !errors.As(err, &invalid) {
		t.Errorf("an input error comes before the permission: %v", err)
	}
	for label, tc := range map[string]struct {
		actor      principal.Principal
		id         string
		version    int64
		identifier *string
		want       error
	}{
		"old version":   {apiOwner, id, 0, nil, domain.ErrVersionConflict},
		"identifier":    {apiOwner, id, 1, &other, domain.ErrIdentifierImmutable},
		"self, admin":   {apiAdmin, "api-selfauth", 1, nil, domain.ErrSelfAPIImmutable},
		"self, user":    {apiNotOwner, "api-selfauth", 1, nil, domain.ErrSelfAPIImmutable},
		"unknown":       {apiNotOwner, "api-unknown1", 1, nil, domain.ErrAPINotFound},
		"not an api id": {apiOwner, "orders", 1, nil, domain.ErrAPINotFound},
	} {
		if _, err := f.change(tc.actor, tc.id, tc.version, tc.identifier, change); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", label, err)
		}
	}
	if stored, _ := f.get(id); describe(stored) != describe(orders) || stored.Name().String() != "注文" || len(f.events.events) != 0 {
		t.Errorf("stored = %s, events = %+v", describe(stored), f.events.events)
	}
}

func (f *apisFixture) reissue(issuerURL string, schemes domain.Schemes) error {
	u := app.NewReissueIdentifiersUsecase(app.ReissueIdentifiersDeps{APIRepository: f.apis, Now: func() time.Time { return f.now }})
	return u.Run(context.Background(), app.ReissueIdentifiersInput{IssuerURL: issuerURL, Schemes: schemes})
}

func TestReissueIdentifiersFollowsIssuerURL(t *testing.T) {
	f := newAPIs(t)
	if err := f.keep(issuer, domain.HTTPSOnly); err != nil {
		t.Fatal(err)
	}
	orders, err := f.register(apiOwner, f.newApp(t, "注文"), ordersAPI)
	if err != nil {
		t.Fatal(err)
	}
	stock, err := f.register(apiOwner, f.newApp(t, "在庫"), domain.APIInput{Name: "在庫"})
	if err != nil {
		t.Fatal(err)
	}
	f.events.events = nil
	f.now = f.now.Add(time.Hour)
	if err := f.reissue("https://new.example/auth", domain.HTTPSOnly); err != nil {
		t.Fatal(err)
	}
	for _, registered := range []*domain.API{orders, stock} {
		id := registered.ID().String()
		api, err := f.get(id)
		if err != nil {
			t.Fatal(err)
		}
		if api.Identifier().String() != "https://new.example/auth/apis/"+id || api.Version() != 2 || !api.UpdatedAt().Equal(f.now) {
			t.Errorf("api = %s, updated %v", describe(api), api.UpdatedAt())
		}
	}
	// The auth app's own API is KeepSelfAPI's.
	if self, err := f.get("api-selfauth"); err != nil || self.Identifier().String() != issuer+"/api" {
		t.Errorf("self = %v, %v", self, err)
	}
	if len(f.events.events) != 2 {
		t.Fatalf("events = %+v", f.events.events)
	}
	// List orders APIs made at the same time in no particular order.
	slices.SortFunc(f.events.events, func(a, b audit.Event) int { return strings.Compare(a.Target.ID, b.Target.ID) })
	if orders.ID().String() > stock.ID().String() {
		orders, stock = stock, orders
	}
	for i, registered := range []*domain.API{orders, stock} {
		id := registered.ID().String()
		e := f.events.events[i]
		if e.Actor != audit.SystemActor || e.Action != "apis:update" || e.Target.ID != id ||
			!reflect.DeepEqual(e.Details, map[string]any{
				"before": map[string]any{"identifier": issuer + "/apis/" + id},
				"after":  map[string]any{"identifier": "https://new.example/auth/apis/" + id},
			}) {
			t.Errorf("event %d = %+v", i, e)
		}
	}

	// Every start runs it again: nothing changes and nothing is recorded.
	if err := f.reissue("https://new.example/auth", domain.HTTPSOnly); err != nil || len(f.events.events) != 2 {
		t.Errorf("again: %v, events = %+v", err, f.events.events)
	}
}

func TestReissueIdentifiersRefusesAnIdentifierTheSettingsDoNotAllow(t *testing.T) {
	f := newAPIs(t)
	registered, err := f.register(apiOwner, f.newApp(t, "注文"), ordersAPI)
	if err != nil {
		t.Fatal(err)
	}
	f.events.events = nil
	var violation *domain.Violation
	if err := f.reissue("http://auth.example", domain.HTTPSOnly); !errors.As(err, &violation) || violation.Kind != domain.KindInvalidFormat {
		t.Errorf("err = %v", err)
	}
	if api, err := f.get(registered.ID().String()); err != nil || api.Identifier() != registered.Identifier() || len(f.events.events) != 0 {
		t.Errorf("api = %v, %v, events = %+v", api, err, f.events.events)
	}
}
