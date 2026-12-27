//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/client/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
)

var (
	clientOwner = principaltest.User(21, false) // owns the app that uses the scopes
	serverOwner = principaltest.User(22, false) // owns the app whose API has the scopes
	bystander   = principaltest.User(23, false)
	grantAdmin  = principaltest.User(1, true)
)

type grantsFixture struct {
	*apisFixture
	grants *infra.PostgresGrantRepository
	client string // the app that uses the scopes
	server string // the app whose API has the scopes
	orders string // the API of the server app
}

func newGrants(t *testing.T) *grantsFixture {
	t.Helper()
	f := &grantsFixture{apisFixture: newAPIs(t)}
	f.grants = infra.NewPostgresGrantRepository(f.db, f.events)
	if err := f.keep(); err != nil {
		t.Fatal(err)
	}
	f.client = f.appOf(t, clientOwner, "経費")
	f.server = f.appOf(t, serverOwner, "注文")
	orders, err := f.register(serverOwner, f.server, ordersAPI)
	if err != nil {
		t.Fatal(err)
	}
	f.orders = orders.ID().String()
	f.events.events = nil
	return f
}

func (f *grantsFixture) appOf(t *testing.T, owner principal.Principal, name string) string {
	t.Helper()
	out, err := app.NewCreateAppUsecase(app.CreateAppDeps{AppRepository: f.apps}).
		Run(context.Background(), app.CreateAppInput{Actor: owner, App: domain.AppInput{Name: name}})
	if err != nil {
		t.Fatal(err)
	}
	return out.App.ID().String()
}

func (f *grantsFixture) clock() time.Time { return f.now }

func (f *grantsFixture) request(actor principal.Principal, appID, api, scope, mode string) (app.RequestGrantOutput, error) {
	return app.NewRequestGrantUsecase(app.RequestGrantDeps{GrantRepository: f.grants, APIRepository: f.apis, AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.RequestGrantInput{Actor: actor, AppID: appID, Grant: domain.GrantInput{APIID: api, Scope: scope, Mode: mode}})
}

func (f *grantsFixture) approve(actor principal.Principal, id string) (*domain.Grant, error) {
	out, err := app.NewApproveGrantUsecase(app.ApproveGrantDeps{GrantRepository: f.grants, APIRepository: f.apis, AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.ApproveGrantInput{Actor: actor, GrantID: id})
	return out.Grant, err
}

func (f *grantsFixture) reject(actor principal.Principal, id string) (*domain.Grant, error) {
	out, err := app.NewRejectGrantUsecase(app.RejectGrantDeps{GrantRepository: f.grants, APIRepository: f.apis, AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.RejectGrantInput{Actor: actor, GrantID: id})
	return out.Grant, err
}

func (f *grantsFixture) revoke(actor principal.Principal, id string) error {
	return app.NewRevokeGrantUsecase(app.RevokeGrantDeps{GrantRepository: f.grants, APIRepository: f.apis, AppRepository: f.apps}).
		Run(context.Background(), app.RevokeGrantInput{Actor: actor, GrantID: id})
}

func (f *grantsFixture) ofApp(actor principal.Principal, appID string) (string, error) {
	out, err := app.NewListGrantsOfAppUsecase(app.ListGrantsOfAppDeps{GrantRepository: f.grants, AppRepository: f.apps}).
		Run(context.Background(), app.ListGrantsOfAppInput{Actor: actor, AppID: appID})
	return describeGrants(out.Grants), err
}

func (f *grantsFixture) ofAPI(actor principal.Principal, apiID string) (string, error) {
	out, err := app.NewListGrantsOfAPIUsecase(app.ListGrantsOfAPIDeps{GrantRepository: f.grants, APIRepository: f.apis, AppRepository: f.apps}).
		Run(context.Background(), app.ListGrantsOfAPIInput{Actor: actor, APIID: apiID})
	for _, g := range out.Grants {
		if out.Apps[g.App()] == nil {
			return "", fmt.Errorf("no app for %s", g.ID())
		}
	}
	return describeGrants(out.Grants), err
}

func describeGrants(grants []*domain.Grant) string {
	out := []string{}
	for _, g := range grants {
		out = append(out, fmt.Sprintf("%s %s %s", g.Scope(), g.Mode(), g.Status()))
	}
	return strings.Join(out, ",")
}

func (f *grantsFixture) recorded() string {
	out := []string{}
	for _, e := range f.events.events {
		out = append(out, fmt.Sprintf("%s %s %v %v", e.Action, e.Result, e.Details["scope"], e.Details["status"]))
	}
	return strings.Join(out, ",")
}

func TestOwnersAgreeOnAGrant(t *testing.T) {
	f := newGrants(t)
	asked, err := f.request(clientOwner, f.client, f.orders, "orders:read", "delegated")
	if err != nil || !asked.Created || asked.App.ID().String() != f.client {
		t.Fatalf("request: %+v %v", asked, err)
	}
	g := asked.Grant
	id := g.ID().String()
	if !strings.HasPrefix(id, "grant-") || g.Status() != domain.Requested || g.RequestedBy().Int64() != 21 ||
		!g.RequestedAt().Equal(f.now) || !g.DecidedBy().IsZero() {
		t.Errorf("asked = %+v", g)
	}
	// The same request again and the other mode.
	if again, err := f.request(clientOwner, f.client, f.orders, "orders:read", "delegated"); err != nil || again.Created || again.Grant.ID() != g.ID() {
		t.Errorf("again: %+v %v", again, err)
	}
	f.now = f.now.Add(time.Minute)
	if _, err := f.request(grantAdmin, f.client, f.orders, "orders:read", "system_user"); err != nil {
		t.Fatal(err)
	}
	for _, reader := range []principal.Principal{clientOwner, grantAdmin} {
		if got, err := f.ofApp(reader, f.client); err != nil || got != "orders:read delegated requested,orders:read system_user requested" {
			t.Errorf("of app: %s %v", got, err)
		}
	}
	if got, err := f.ofAPI(serverOwner, f.orders); err != nil || got != "orders:read delegated requested,orders:read system_user requested" {
		t.Errorf("of API: %s %v", got, err)
	}

	f.now = f.now.Add(time.Hour)
	approved, err := f.approve(serverOwner, id)
	if err != nil || approved.Status() != domain.Approved || approved.DecidedBy().Int64() != 22 || !approved.DecidedAt().Equal(f.now) {
		t.Fatalf("approve: %+v %v", approved, err)
	}
	if _, err := f.approve(serverOwner, id); err != nil {
		t.Errorf("approve twice: %v", err)
	}
	if _, err := f.reject(serverOwner, id); !errors.Is(err, domain.ErrNotRequested) {
		t.Errorf("reject an approved grant: %v", err)
	}
	if again, err := f.request(clientOwner, f.client, f.orders, "orders:read", "delegated"); err != nil || again.Grant.Status() != domain.Approved {
		t.Errorf("request an approved grant: %+v %v", again, err)
	}
	if err := f.revoke(clientOwner, id); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.ofApp(clientOwner, f.client); got != "orders:read system_user requested" {
		t.Errorf("after revoke: %s", got)
	}
	if _, err := f.approve(serverOwner, id); !errors.Is(err, domain.ErrGrantNotFound) {
		t.Errorf("approve a revoked grant: %v", err)
	}
	want := "grants:request success orders:read <nil>,grants:request success orders:read <nil>," +
		"grants:approve success orders:read <nil>,grants:revoke success orders:read approved"
	if got := f.recorded(); got != want {
		t.Errorf("audit = %s\nwant %s", got, want)
	}
	revoked := f.events.events[3]
	if revoked.Actor != audit.UserActor(21) || revoked.Target.Type != "grants" || revoked.Target.ID != id ||
		revoked.Details["app_id"] != f.client || revoked.Details["api_id"] != f.orders || revoked.Details["mode"] != "delegated" {
		t.Errorf("revoke event = %+v", revoked)
	}
}

func TestARejectedGrantIsAskedAgain(t *testing.T) {
	f := newGrants(t)
	asked, err := f.request(clientOwner, f.client, f.orders, "orders:write", "delegated")
	if err != nil {
		t.Fatal(err)
	}
	id := asked.Grant.ID().String()
	if g, err := f.reject(grantAdmin, id); err != nil || g.Status() != domain.Rejected || g.DecidedBy().Int64() != 1 {
		t.Fatalf("reject: %+v %v", g, err)
	}
	f.now = f.now.Add(time.Hour)
	again, err := f.request(clientOwner, f.client, f.orders, "orders:write", "delegated")
	if err != nil || again.Created || again.Grant.Status() != domain.Requested || !again.Grant.RequestedAt().Equal(f.now) || !again.Grant.DecidedBy().IsZero() {
		t.Fatalf("again: %+v %v", again.Grant, err)
	}
	if _, err := f.reject(serverOwner, id); err != nil {
		t.Fatal(err)
	}
	if g, err := f.approve(serverOwner, id); err != nil || g.Status() != domain.Approved {
		t.Errorf("approve a rejected grant: %+v %v", g, err)
	}
	want := "grants:request success orders:write <nil>,grants:reject success orders:write <nil>,grants:request success orders:write <nil>," +
		"grants:reject success orders:write <nil>,grants:approve success orders:write <nil>"
	if got := f.recorded(); got != want {
		t.Errorf("audit = %s\nwant %s", got, want)
	}
}

func TestOnlyAdministratorsDecideOnTheAuthAppsOwnAPI(t *testing.T) {
	f := newGrants(t)
	asked, err := f.request(clientOwner, f.client, "api-selfauth", "users:read", "delegated")
	if err != nil {
		t.Fatal(err)
	}
	id := asked.Grant.ID().String()
	for _, actor := range []principal.Principal{clientOwner, serverOwner} {
		if _, err := f.approve(actor, id); !errors.Is(err, app.ErrNotAllowedDecideGrant) || !deniedAs(err, "grants:approve") {
			t.Errorf("approve: %v", err)
		}
		if _, err := f.ofAPI(actor, "api-selfauth"); !errors.Is(err, app.ErrNotAllowedReadGrants) {
			t.Errorf("of API: %v", err)
		}
	}
	if got, err := f.ofAPI(grantAdmin, "api-selfauth"); err != nil || got != "users:read delegated requested" {
		t.Errorf("of API: %s %v", got, err)
	}
	if g, err := f.approve(grantAdmin, id); err != nil || g.Status() != domain.Approved {
		t.Errorf("admin: %+v %v", g, err)
	}
}

func TestGrantRefusals(t *testing.T) {
	f := newGrants(t)
	var invalid *domain.ValidationError
	if _, err := f.request(bystander, "app-unknown1", "orders", "Orders", "both"); !errors.As(err, &invalid) || len(invalid.Fields) != 3 {
		t.Errorf("an input error comes before the rest: %v", err)
	}
	if _, err := f.request(clientOwner, "app-unknown1", f.orders, "orders:read", "delegated"); !errors.Is(err, domain.ErrAppNotFound) {
		t.Errorf("unknown app: %v", err)
	}
	var denial *audit.Denial
	if _, err := f.request(bystander, f.client, f.orders, "orders:read", "delegated"); !errors.Is(err, app.ErrNotAllowedRequestGrant) ||
		!errors.As(err, &denial) || denial.Action != "grants:request" || denial.Target.ID != f.client || denial.Details["scope"] != "orders:read" {
		t.Errorf("not an owner: %v", err)
	}
	for _, refusal := range []struct {
		api, scope string
		want       error
	}{
		{"api-unknown1", "orders:read", domain.ErrAPINotFound},
		{f.orders, "orders:delete", domain.ErrNoSuchScope},
	} {
		if _, err := f.request(clientOwner, f.client, refusal.api, refusal.scope, "delegated"); !errors.Is(err, refusal.want) {
			t.Errorf("%s %s: %v", refusal.api, refusal.scope, err)
		}
	}
	if _, err := f.request(serverOwner, f.server, f.orders, "orders:read", "delegated"); !errors.Is(err, domain.ErrOwnAPI) {
		t.Errorf("own API: %v", err)
	}

	asked, err := f.request(clientOwner, f.client, f.orders, "orders:read", "delegated")
	if err != nil {
		t.Fatal(err)
	}
	id := asked.Grant.ID().String()
	if _, err := f.approve(clientOwner, id); !errors.Is(err, app.ErrNotAllowedDecideGrant) {
		t.Errorf("the app asking approves: %v", err)
	}
	if _, err := f.reject(bystander, id); !errors.Is(err, app.ErrNotAllowedDecideGrant) || !deniedAs(err, "grants:reject") {
		t.Errorf("reject: %v", err)
	}
	if err := f.revoke(bystander, id); !errors.Is(err, app.ErrNotAllowedRevokeGrant) || !deniedAs(err, "grants:revoke") {
		t.Errorf("revoke: %v", err)
	}
	if _, err := f.ofApp(bystander, f.client); !errors.Is(err, app.ErrNotAllowedReadGrants) || !deniedAs(err, "grants:read") {
		t.Errorf("of app: %v", err)
	}
	if _, err := f.ofAPI(clientOwner, f.orders); !errors.Is(err, app.ErrNotAllowedReadGrants) {
		t.Errorf("of API: %v", err)
	}
	for _, unknown := range []string{"grant-unknown1", "x"} {
		if _, err := f.approve(grantAdmin, unknown); !errors.Is(err, domain.ErrGrantNotFound) {
			t.Errorf("approve %q: %v", unknown, err)
		}
		if err := f.revoke(grantAdmin, unknown); !errors.Is(err, domain.ErrGrantNotFound) {
			t.Errorf("revoke %q: %v", unknown, err)
		}
	}
	// The API's side takes a grant back too.
	if err := f.revoke(serverOwner, id); err != nil {
		t.Errorf("revoke by the API's owner: %v", err)
	}
}

// A scope with a grant or a request is not removed from its API (ADR-026 §3): the owners revoke it first.
func TestAScopeInUseStays(t *testing.T) {
	f := newGrants(t)
	asked, err := f.request(clientOwner, f.client, f.orders, "orders:write", "delegated")
	if err != nil {
		t.Fatal(err)
	}
	onlyRead := &[]domain.ScopeInput{{Name: "orders:read"}}
	if _, err := f.change(serverOwner, f.orders, 1, nil, domain.APIChangeInput{Scopes: onlyRead}); !errors.Is(err, domain.ErrScopeInUse) {
		t.Fatalf("remove a scope in use: %v", err)
	}
	// Its description still changes.
	scopes := &[]domain.ScopeInput{{Name: "orders:read"}, {Name: "orders:write", Description: "書く"}}
	if _, err := f.change(serverOwner, f.orders, 1, nil, domain.APIChangeInput{Scopes: scopes}); err != nil {
		t.Fatal(err)
	}
	if err := f.revoke(serverOwner, asked.Grant.ID().String()); err != nil {
		t.Fatal(err)
	}
	if changed, err := f.change(serverOwner, f.orders, 2, nil, domain.APIChangeInput{Scopes: onlyRead}); err != nil || describe(changed) != f.orders+" https://auth.example/apis/"+f.orders+" v3 orders:read=" {
		t.Errorf("after revoke: %s %v", describe(changed), err)
	}
}

// The auth app's own API approves the scopes in a person's own range on request; nobody decided, and
// the system approved them in the audit log (ADR-026 §3).
func TestTheAuthAppsOwnAPIApprovesSomeScopesOnRequest(t *testing.T) {
	f := newGrants(t)
	for _, scope := range []string{"sites:read", "own-organization:read"} {
		f.now = f.now.Add(time.Minute)
		asked, err := f.request(clientOwner, f.client, "api-selfauth", scope, "system_user")
		if err != nil || !asked.Created || asked.Grant.Status() != domain.Approved || !asked.Grant.DecidedBy().IsZero() || !asked.Grant.DecidedAt().Equal(f.now) {
			t.Errorf("%s: %+v %v", scope, asked.Grant, err)
		}
	}
	f.now = f.now.Add(time.Minute)
	if asked, err := f.request(clientOwner, f.client, "api-selfauth", "users:read", "delegated"); err != nil || asked.Grant.Status() != domain.Requested {
		t.Errorf("users:read: %+v %v", asked.Grant, err)
	}
	if got, err := f.ofApp(clientOwner, f.client); err != nil ||
		got != "sites:read system_user approved,own-organization:read system_user approved,users:read delegated requested" {
		t.Errorf("of app: %s %v", got, err)
	}
	want := "grants:request success sites:read <nil>,grants:approve success sites:read <nil>," +
		"grants:request success own-organization:read <nil>,grants:approve success own-organization:read <nil>," +
		"grants:request success users:read <nil>"
	if got := f.recorded(); got != want {
		t.Errorf("audit = %s\nwant %s", got, want)
	}
	if approved := f.events.events[1]; approved.Actor != audit.SystemActor || approved.Target.Type != "grants" || approved.Details["mode"] != "system_user" {
		t.Errorf("approval = %+v", approved)
	}
}

// An owner chooses the grant policy of each scope of their app's API. A change leaves the requests
// already made as they are, and approves the next ones on request (ADR-026 §4).
func TestOwnersChooseAScopeThatIsApprovedOnRequest(t *testing.T) {
	f := newGrants(t)
	before, err := f.request(clientOwner, f.client, f.orders, "orders:write", "delegated")
	if err != nil {
		t.Fatal(err)
	}
	scopes := &[]domain.ScopeInput{{Name: "orders:read"}, {Name: "orders:write", GrantPolicy: "on_request"}}
	if _, err := f.change(serverOwner, f.orders, 1, nil, domain.APIChangeInput{Scopes: scopes}); err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(time.Minute)
	after, err := f.request(clientOwner, f.client, f.orders, "orders:write", "system_user")
	if err != nil || after.Grant.Status() != domain.Approved || !after.Grant.DecidedBy().IsZero() || !after.Grant.DecidedAt().Equal(f.now) {
		t.Errorf("after: %+v %v", after.Grant, err)
	}
	if got, err := f.ofApp(clientOwner, f.client); err != nil || got != "orders:write delegated requested,orders:write system_user approved" {
		t.Errorf("of app: %s %v (before %s)", got, err, before.Grant.ID())
	}
	want := "grants:request success orders:write <nil>,apis:update success <nil> <nil>," +
		"grants:request success orders:write <nil>,grants:approve success orders:write <nil>"
	if got := f.recorded(); got != want {
		t.Errorf("audit = %s\nwant %s", got, want)
	}
	changed := f.events.events[1].Details
	if b, a := changed["before"].(map[string]any), changed["after"].(map[string]any); !slices.Equal(b["on_request_scopes"].([]string), []string{}) ||
		!slices.Equal(a["on_request_scopes"].([]string), []string{"orders:write"}) || b["scopes"] != nil {
		t.Errorf("apis:update = %+v", changed)
	}
}

// approveClient has an administrator approve the client app with a new key (ADR-026 §8).
func (f *grantsFixture) approveClient(t *testing.T) {
	t.Helper()
	asked, err := app.NewRegisterKeyUsecase(app.RegisterKeyDeps{AppRepository: f.apps, ClientAssertionPort: keyAssertions{}, Now: f.clock}).
		Run(context.Background(), app.RegisterKeyInput{ClientID: f.client, Assertion: f.client + " key", From: "192.0.2.1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.NewRequestApprovalUsecase(app.RequestApprovalDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.RequestApprovalInput{Actor: clientOwner, UserCode: asked.UserCode.String(), RepositoryURL: repository}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.NewApproveAppUsecase(app.ApproveAppDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.ApproveAppInput{Actor: grantAdmin, UserCode: asked.UserCode.String()}); err != nil {
		t.Fatal(err)
	}
}

// inEffect lists the grants of the client app as its owner sees them, with whether each is in
// effect, sorted.
func (f *grantsFixture) inEffect(t *testing.T) string {
	t.Helper()
	out, err := app.NewListGrantsOfAppUsecase(app.ListGrantsOfAppDeps{GrantRepository: f.grants, AppRepository: f.apps}).
		Run(context.Background(), app.ListGrantsOfAppInput{Actor: clientOwner, AppID: f.client})
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, g := range out.Grants {
		got = append(got, fmt.Sprintf("%s %s %s %v", g.Scope(), g.Status(), g.ApprovedBy(), g.InEffect(out.App)))
	}
	slices.Sort(got)
	return strings.Join(got, ",")
}

// A scope granted on request by an approved app is approved as an approved app asks for it, and
// stops working while the app's approval is withdrawn, without a change to the grant (ADR-026 §4,
// §8). A request made before the app was approved is approved as it is asked again.
func TestApprovedAppsGetAScopeOnRequest(t *testing.T) {
	f := newGrants(t)
	scopes := &[]domain.ScopeInput{{Name: "orders:read", GrantPolicy: "on_request_by_approved_app"}, {Name: "orders:write"}}
	if _, err := f.change(serverOwner, f.orders, 1, nil, domain.APIChangeInput{Scopes: scopes}); err != nil {
		t.Fatal(err)
	}
	changed := f.events.events[0].Details
	if a := changed["after"].(map[string]any); !slices.Equal(a["on_request_by_approved_app_scopes"].([]string), []string{"orders:read"}) || a["on_request_scopes"] != nil {
		t.Errorf("apis:update = %+v", changed)
	}
	waiting, err := f.request(clientOwner, f.client, f.orders, "orders:read", "delegated")
	if err != nil || waiting.Grant.Status() != domain.Requested {
		t.Fatalf("before the approval: %+v %v", waiting.Grant, err)
	}
	f.approveClient(t)
	f.events.events = nil
	f.now = f.now.Add(time.Minute)
	if _, err := f.request(clientOwner, f.client, f.orders, "orders:read", "system_user"); err != nil {
		t.Fatal(err)
	}
	if again, err := f.request(clientOwner, f.client, f.orders, "orders:read", "delegated"); err != nil || again.Created ||
		again.Grant.ID() != waiting.Grant.ID() || !again.Grant.RequestedAt().Equal(f.now) {
		t.Errorf("asked again: %+v %v", again.Grant, err)
	}
	if _, err := f.request(clientOwner, f.client, f.orders, "orders:write", "delegated"); err != nil {
		t.Fatal(err)
	}
	want := "orders:read approved on_request_by_approved_app true,orders:read approved on_request_by_approved_app true,orders:write requested  false"
	if got := f.inEffect(t); got != want {
		t.Errorf("approved app:\n got %s\nwant %s", got, want)
	}
	recorded := []string{}
	for _, e := range f.events.events {
		recorded = append(recorded, fmt.Sprintf("%s %s %v %v", e.Action, e.Actor.Type, e.Details["scope"], e.Details["grant_policy"]))
	}
	wantAudit := "grants:request user orders:read <nil>,grants:approve system orders:read on_request_by_approved_app," +
		"grants:request user orders:read <nil>,grants:approve system orders:read on_request_by_approved_app,grants:request user orders:write <nil>"
	if got := strings.Join(recorded, ","); got != wantAudit {
		t.Errorf("audit:\n got %s\nwant %s", got, wantAudit)
	}

	if err := app.NewWithdrawApprovalUsecase(app.WithdrawApprovalDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.WithdrawApprovalInput{Actor: grantAdmin, AppID: f.client}); err != nil {
		t.Fatal(err)
	}
	want = "orders:read approved on_request_by_approved_app false,orders:read approved on_request_by_approved_app false,orders:write requested  false"
	if got := f.inEffect(t); got != want {
		t.Errorf("approval withdrawn:\n got %s\nwant %s", got, want)
	}
	// The API's owner approving it makes it work without the app's approval.
	if _, err := f.approve(serverOwner, waiting.Grant.ID().String()); err != nil {
		t.Fatal(err)
	}
	f.approveClient(t)
	want = "orders:read approved  true,orders:read approved on_request_by_approved_app true,orders:write requested  false"
	if got := f.inEffect(t); got != want {
		t.Errorf("approved again:\n got %s\nwant %s", got, want)
	}
}
