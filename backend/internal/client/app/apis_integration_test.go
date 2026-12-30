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
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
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

func (f *apisFixture) keep() error { return f.keepAPI(domain.SelfAPIID) }

func (f *apisFixture) keepAPI(api domain.APIID) error {
	u := app.NewKeepSelfAPIInternalUsecase(app.KeepSelfAPIInternalDeps{APIRepository: f.apis, Now: func() time.Time { return f.now }})
	return u.Run(context.Background(), app.KeepSelfAPIInternalInput{APIID: api.String()})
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
		s := scope.Name().String() + "=" + scope.Description().String()
		if scope.GrantPolicy() == domain.OnRequest {
			s += "(on_request)"
		}
		scopes = append(scopes, s)
	}
	return fmt.Sprintf("%s %s v%d %s", api.ID(), api.Identifier(issuerURL), api.Version(), strings.Join(scopes, ","))
}

// issuerURL is the ISSUER_URL of these tests.
var issuerURL = func() domain.IssuerURL {
	u, err := domain.NewIssuerURL(issuer, domain.HTTPSOnly)
	if err != nil {
		panic(err)
	}
	return u
}()

const selfScopes = "users:read=ユーザーの一覧と詳細を読む,organizations:read=組織とメンバーを読む,sites:read=サイトを読む(on_request),own-organization:read=自分の所属組織と、そのメンバーを読む(on_request)"

func TestKeepSelfAPIRegistersTheAuthAppsOwnAPI(t *testing.T) {
	f := newAPIs(t)
	if err := f.keep(); err != nil {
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
		created.Details["identifier"] != nil ||
		!slices.Equal(created.Details["scopes"].([]string), []string{"users:read", "organizations:read", "sites:read", "own-organization:read"}) ||
		!slices.Equal(created.Details["on_request_scopes"].([]string), []string{"sites:read", "own-organization:read"}) {
		t.Errorf("event = %+v", created)
	}

	// Every start runs it again: nothing changes and nothing is recorded.
	f.now = f.now.Add(time.Hour)
	if err := f.keep(); err != nil {
		t.Fatal(err)
	}
	if apis := f.list(t); describe(apis[0]) != "api-selfauth https://auth.example/api v1 "+selfScopes || len(f.events.events) != 1 {
		t.Errorf("apis = %v, events = %+v", apis, f.events.events)
	}
}

// With SECRETS_ENABLED, the server also keeps the secrets service's API, beside the other.
func TestKeepSelfAPIRegistersTheSecretsServicesAPI(t *testing.T) {
	f := newAPIs(t)
	if err := f.keep(); err != nil {
		t.Fatal(err)
	}
	if err := f.keepAPI(domain.SecretsAPIID); err != nil {
		t.Fatal(err)
	}
	// in the order of their IDs
	apis := f.list(t)
	if len(apis) != 2 || describe(apis[0]) != "api-secrets https://auth.example/apis/api-secrets v1 secrets:read=自分のグループの項目と、共有された項目を取り出す" || apis[0].Name().String() != "秘密の保管" {
		t.Fatalf("apis = %v", apis)
	}
	created := f.events.events[1]
	if created.Actor != audit.SystemActor || created.Action != "apis:create" || created.Target.ID != "api-secrets" ||
		!slices.Equal(created.Details["on_request_by_approved_app_scopes"].([]string), []string{"secrets:read"}) {
		t.Errorf("event = %+v", created)
	}
	other, _ := domain.NewAPIID("api-other001")
	if err := f.keepAPI(other); !errors.Is(err, domain.ErrNotSelfAPI) {
		t.Errorf("an API of an app: %v", err)
	}
}

// A newer version may change the scopes in the code; the server that starts puts them in the table.
func TestKeepSelfAPIFollowsTheCode(t *testing.T) {
	f := newAPIs(t)
	if err := f.keep(); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, sql := range []string{
		`DELETE FROM api_scopes WHERE name = 'sites:read'`,
		`UPDATE api_scopes SET description = '古い説明', grant_policy = 'on_request' WHERE name = 'users:read'`,
		`INSERT INTO api_scopes (api_id, name, description, grant_policy, position) VALUES ('api-selfauth', 'old:scope', '', 'after_approval', 9)`,
	} {
		if _, err := f.db.Q(ctx).Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	f.events.events = nil
	if err := f.keep(); err != nil {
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
	if !slices.Equal(before["scopes"].([]string), []string{"users:read", "organizations:read", "own-organization:read", "old:scope"}) ||
		!slices.Equal(after["scopes"].([]string), []string{"users:read", "organizations:read", "sites:read", "own-organization:read"}) || before["identifier"] != nil ||
		!slices.Equal(before["on_request_scopes"].([]string), []string{"users:read", "own-organization:read"}) ||
		!slices.Equal(after["on_request_scopes"].([]string), []string{"sites:read", "own-organization:read"}) {
		t.Errorf("details = %+v", f.events.events[0].Details)
	}
}

func TestGetAPI(t *testing.T) {
	f := newAPIs(t)
	if apis := f.list(t); len(apis) != 0 {
		t.Errorf("before registering: %v", apis)
	}
	if err := f.keep(); err != nil {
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
		Run(context.Background(), app.CreateAppInput{Actor: apiOwner, Name: name})
	if err != nil {
		t.Fatal(err)
	}
	return out.App.ID().String()
}

func (f *apisFixture) register(actor principal.Principal, appID string, in app.RegisterAPIInput) (*domain.API, error) {
	u := app.NewRegisterAPIUsecase(app.RegisterAPIDeps{APIRepository: f.apis, AppRepository: f.apps, Now: func() time.Time { return f.now }})
	in.Actor, in.AppID = actor, appID
	out, err := u.Run(context.Background(), in)
	return out.API, err
}

var ordersAPI = app.RegisterAPIInput{
	Name: "注文", Description: "注文の API",
	Scopes: []app.ScopeInput{{Name: "orders:read", Description: "読む"}, {Name: "orders:write"}},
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
		created.Details["app_id"] != appID || created.Details["identifier"] != nil ||
		!slices.Equal(created.Details["scopes"].([]string), []string{"orders:read", "orders:write"}) ||
		!slices.Equal(created.Details["on_request_scopes"].([]string), []string{}) {
		t.Errorf("event = %+v", created)
	}
	// Administrators too, to restore apps left without an owner.
	if _, err := f.register(apiAdmin, f.newApp(t, "在庫"), app.RegisterAPIInput{Name: "在庫"}); err != nil {
		t.Errorf("admin: %v", err)
	}
}

func TestRegisterAPIRefusals(t *testing.T) {
	f := newAPIs(t)
	if err := f.keep(); err != nil {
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
	if _, err := f.register(apiNotOwner, other, app.RegisterAPIInput{Name: "在庫"}); !errors.Is(err, app.ErrNotAllowedRegisterAPI) ||
		!errors.As(err, &denial) || denial.Action != "apis:create" || denial.Target != nil || denial.Details["app_id"] != other {
		t.Errorf("not an owner: %v", err)
	}
	var invalid *validation.Error
	if _, err := f.register(apiNotOwner, "app-unknown1", app.RegisterAPIInput{}); !errors.As(err, &invalid) {
		t.Errorf("an input error comes before the rest: %v", err)
	}
	for _, unknown := range []string{"app-unknown1", "api-selfauth", ""} {
		if _, err := f.register(apiOwner, unknown, app.RegisterAPIInput{Name: "a"}); !errors.Is(err, domain.ErrAppNotFound) {
			t.Errorf("%q: %v", unknown, err)
		}
	}
	if _, err := f.register(apiOwner, appID, app.RegisterAPIInput{Name: "二つ目"}); !errors.Is(err, domain.ErrAppHasAPI) {
		t.Errorf("a second API: %v", err)
	}
	if apis := f.list(t); len(apis) != 2 || len(f.events.events) != 0 {
		t.Errorf("apis = %d, events = %+v", len(apis), f.events.events)
	}
}

func (f *apisFixture) change(actor principal.Principal, id string, version int64, identifier *string, change app.ChangeAPIInput) (*domain.API, error) {
	u := app.NewChangeAPIUsecase(app.ChangeAPIDeps{APIRepository: f.apis, AppRepository: f.apps, IssuerURL: issuerURL, Now: func() time.Time { return f.now }})
	change.Actor, change.APIID, change.Version, change.Identifier = actor, id, version, identifier
	out, err := u.Run(context.Background(), change)
	return out.API, err
}

func TestChangeAPI(t *testing.T) {
	f := newAPIs(t)
	orders, err := f.register(apiOwner, f.newApp(t, "注文"), ordersAPI)
	if err != nil {
		t.Fatal(err)
	}
	id := orders.ID().String()
	identifier := orders.Identifier(issuerURL).String()
	f.events.events = nil
	f.now = f.now.Add(time.Hour)

	name, description := "受注", ""
	scopes := []app.ScopeInput{{Name: "orders:write", Description: "書く"}, {Name: "orders:cancel"}}
	changed, err := f.change(apiOwner, id, 1, nil, app.ChangeAPIInput{Name: &name, Description: &description, Scopes: &scopes})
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
	if _, err := f.change(apiOwner, id, 2, &identifier, app.ChangeAPIInput{Name: &name}); err != nil {
		t.Fatal(err)
	}
	if stored, _ := f.get(id); stored.Version() != 2 || len(f.events.events) != 1 {
		t.Errorf("version = %d, events = %+v", stored.Version(), f.events.events)
	}

	// A description of a scope alone is a change; the audit record names no scope. Administrators
	// change it too.
	scopes[1].Description = "取り消す"
	if _, err := f.change(apiAdmin, id, 2, nil, app.ChangeAPIInput{Scopes: &scopes}); err != nil {
		t.Fatal(err)
	}
	if stored, _ := f.get(id); describe(stored) != id+" "+identifier+" v3 orders:write=書く,orders:cancel=取り消す" ||
		len(f.events.events) != 2 || len(f.events.events[1].Details["before"].(map[string]any)) != 0 {
		t.Errorf("stored = %s, events = %+v", describe(stored), f.events.events)
	}
}

func TestChangeAPIRefusals(t *testing.T) {
	f := newAPIs(t)
	if err := f.keep(); err != nil {
		t.Fatal(err)
	}
	orders, err := f.register(apiOwner, f.newApp(t, "注文"), ordersAPI)
	if err != nil {
		t.Fatal(err)
	}
	id := orders.ID().String()
	f.events.events = nil
	name, empty, other := "a", "", "https://other.example"
	change := app.ChangeAPIInput{Name: &name}

	var denial *audit.Denial
	if _, err := f.change(apiNotOwner, id, 1, nil, change); !errors.Is(err, app.ErrNotAllowedChangeAPI) ||
		!errors.As(err, &denial) || denial.Action != "apis:update" || denial.Target.ID != id {
		t.Errorf("not an owner: %v", err)
	}
	var invalid *validation.Error
	if _, err := f.change(apiNotOwner, id, 1, nil, app.ChangeAPIInput{Name: &empty}); !errors.As(err, &invalid) {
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

func (f *apisFixture) approveReceiver(actor principal.Principal, id string, types ...string) (*domain.API, error) {
	u := app.NewApproveTokenGrantReceiverUsecase(app.ApproveTokenGrantReceiverDeps{APIRepository: f.apis, Now: func() time.Time { return f.now }})
	out, err := u.Run(context.Background(), app.ApproveTokenGrantReceiverInput{Actor: actor, APIID: id, AuthorizationDetailsTypes: types})
	return out.API, err
}

func (f *apisFixture) withdrawReceiver(actor principal.Principal, id string) error {
	u := app.NewWithdrawTokenGrantReceiverUsecase(app.WithdrawTokenGrantReceiverDeps{APIRepository: f.apis, Now: func() time.Time { return f.now }})
	return u.Run(context.Background(), app.WithdrawTokenGrantReceiverInput{Actor: actor, APIID: id})
}

func TestAdministratorsApproveTokenGrantReceivers(t *testing.T) {
	f := newAPIs(t)
	registered, err := f.register(apiOwner, f.newApp(t, "gitlab-mcp"), ordersAPI)
	if err != nil {
		t.Fatal(err)
	}
	id := registered.ID().String()
	f.events.events = nil
	receiver := func() *domain.TokenGrantReceiver {
		t.Helper()
		api, err := f.get(id)
		if err != nil {
			t.Fatal(err)
		}
		return api.TokenGrantReceiver()
	}
	if receiver() != nil {
		t.Error("a new API is approved")
	}
	for range 2 { // the second changes nothing
		if _, err := f.approveReceiver(apiAdmin, id, "gitlab_mcp", "gitlab_mcp_read"); err != nil {
			t.Fatal(err)
		}
	}
	// What the owner changes later leaves the approval as it is.
	name := "GitLab"
	if _, err := f.change(apiOwner, id, 1, nil, app.ChangeAPIInput{Name: &name}); err != nil {
		t.Fatal(err)
	}
	if got := receiver(); got == nil || !slices.Equal(domain.AuthorizationDetailsTypeStrings(got.Types), []string{"gitlab_mcp", "gitlab_mcp_read"}) ||
		got.ApprovedBy.Int64() != 1 || !got.ApprovedAt.Equal(f.now) {
		t.Errorf("receiver = %+v", got)
	}
	for range 2 {
		if err := f.withdrawReceiver(apiAdmin, id); err != nil {
			t.Fatal(err)
		}
	}
	if receiver() != nil {
		t.Error("still approved after the withdrawal")
	}
	var actions []string
	for _, e := range f.events.events {
		actions = append(actions, e.Action)
	}
	if !slices.Equal(actions, []string{"apis:approve_token_grant_receiver", "apis:update", "apis:withdraw_token_grant_receiver"}) {
		t.Fatalf("actions = %v", actions)
	}
	if e := f.events.events[0]; e.Actor != audit.UserActor(1) || e.Target.ID != id ||
		!slices.Equal(e.Details["authorization_details_types"].([]string), []string{"gitlab_mcp", "gitlab_mcp_read"}) {
		t.Errorf("event = %+v", e)
	}
}

func TestApproveTokenGrantReceiverRefusals(t *testing.T) {
	f := newAPIs(t)
	if err := f.keep(); err != nil {
		t.Fatal(err)
	}
	registered, err := f.register(apiOwner, f.newApp(t, "gitlab-mcp"), ordersAPI)
	if err != nil {
		t.Fatal(err)
	}
	id := registered.ID().String()
	f.events.events = nil

	// Being the owner is not enough.
	var denial *audit.Denial
	if _, err := f.approveReceiver(apiOwner, id, "gitlab_mcp"); !errors.Is(err, app.ErrNotAllowedApproveTokenGrantReceiver) ||
		!errors.As(err, &denial) || denial.Action != "apis:approve_token_grant_receiver" || denial.Target.ID != id {
		t.Errorf("the owner approves: %v", err)
	}
	if err := f.withdrawReceiver(apiOwner, id); !errors.Is(err, app.ErrNotAllowedApproveTokenGrantReceiver) ||
		!errors.As(err, &denial) || denial.Action != "apis:withdraw_token_grant_receiver" {
		t.Errorf("the owner withdraws: %v", err)
	}
	if _, err := f.approveReceiver(apiAdmin, domain.SelfAPIID.String(), "gitlab_mcp"); !errors.Is(err, domain.ErrSelfAPIImmutable) {
		t.Errorf("the auth app's own API: %v", err)
	}
	if _, err := f.approveReceiver(apiAdmin, "api-unknown1", "gitlab_mcp"); !errors.Is(err, domain.ErrAPINotFound) {
		t.Errorf("unknown: %v", err)
	}
	for name, types := range map[string][]string{
		"none": nil, "format": {"GitLab"}, "duplicate": {"a", "a"}, "too many": strings.Split("a,b,c,d,e,f,g,h,i,j,k", ","),
	} {
		var invalid *validation.Error
		if _, err := f.approveReceiver(apiAdmin, id, types...); !errors.As(err, &invalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(f.events.events) != 0 {
		t.Errorf("events = %+v", f.events.events)
	}
}
