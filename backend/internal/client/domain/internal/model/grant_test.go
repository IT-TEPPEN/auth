package model

import (
	"errors"
	"slices"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

var expenses = value.RestoreAppID("app-expense1")

// expensesApp is the app that asks; approved, an administrator approved it (ADR-026 §8).
func expensesApp(approved bool) *App {
	s := AppSnapshot{ID: expenses, Name: value.RestoreAppName("経費"), Owners: []value.AccountID{value.RestoreAccountID(5)}, Version: 1}
	if approved {
		s.Approval = &Approval{Key: key1, ApprovedBy: value.RestoreAccountID(1), ApprovedAt: t0}
	}
	return RestoreApp(s)
}

func request(t *testing.T, scope string, mode value.GrantMode) value.GrantRequest {
	t.Helper()
	r, err := value.ValidateGrant(value.GrantInput{APIID: "api-orders01", Scope: scope, Mode: mode.String()})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func requested(t *testing.T) *Grant {
	t.Helper()
	g, err := NewGrant(value.RestoreGrantID("grant-a1"), expensesApp(false), registered(t), request(t, "orders:read", value.SystemUser), mustAccount(t, 5), t0)
	if err != nil {
		t.Fatal(err)
	}
	return restoredGrant(g)
}

func restoredGrant(g *Grant) *Grant {
	return RestoreGrant(GrantSnapshot{
		ID: g.ID(), App: g.App(), API: g.API(), Scope: g.Scope(), Mode: g.Mode(), Status: g.Status(),
		RequestedBy: g.RequestedBy(), RequestedAt: g.RequestedAt(), DecidedBy: g.DecidedBy(), DecidedAt: g.DecidedAt(), ApprovedBy: g.ApprovedBy(),
	})
}

func TestNewGrant(t *testing.T) {
	by := mustAccount(t, 5)
	g, err := NewGrant(value.RestoreGrantID("grant-a1"), expensesApp(false), registered(t), request(t, "orders:read", value.SystemUser), by, t0)
	if err != nil {
		t.Fatal(err)
	}
	if g.ID().String() != "grant-a1" || g.App() != expenses || g.API().String() != "api-orders01" || g.Scope().String() != "orders:read" ||
		g.Mode() != value.SystemUser || g.Status() != value.Requested || g.RequestedBy() != by || g.RequestedAt() != t0 ||
		!g.DecidedBy().IsZero() || !g.DecidedAt().IsZero() || !g.ApprovedBy().IsZero() || g.Revoked() || g.InEffect(expensesApp(false)) {
		t.Errorf("grant = %+v", g)
	}
	want := GrantFacts{ID: g.ID(), App: expenses, API: g.API(), Scope: g.Scope(), Mode: value.SystemUser}
	if events := g.Events(); len(events) != 1 || events[0] != (GrantRequested{By: by, Grant: want}) {
		t.Errorf("events = %+v", events)
	}
}

func TestNewGrantRefusals(t *testing.T) {
	api, by := registered(t), mustAccount(t, 5)
	for name, tc := range map[string]struct {
		id    value.GrantID
		app   *App
		scope string
		by    value.AccountID
		want  error
	}{
		"no id":         {value.GrantID{}, expensesApp(false), "orders:read", by, value.ErrInvalidGrantID},
		"no actor":      {value.RestoreGrantID("grant-a1"), expensesApp(false), "orders:read", value.AccountID{}, value.ErrInvalidAccountID},
		"own API":       {value.RestoreGrantID("grant-a1"), RestoreApp(AppSnapshot{ID: api.App()}), "orders:read", by, ErrOwnAPI},
		"unknown scope": {value.RestoreGrantID("grant-a1"), expensesApp(false), "orders:delete", by, ErrNoSuchScope},
	} {
		if _, err := NewGrant(tc.id, tc.app, api, request(t, tc.scope, value.Delegated), tc.by, t0); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestApproveAndRequestAgain(t *testing.T) {
	g, owner, asker := requested(t), mustAccount(t, 7), mustAccount(t, 6)
	if err := g.Approve(owner, t1); err != nil || g.Status() != value.Approved || g.DecidedBy() != owner || g.DecidedAt() != t1 {
		t.Fatalf("approve: %v, %+v", err, g)
	}
	if err := g.Approve(owner, t1); err != nil || len(g.Events()) != 1 {
		t.Errorf("approved again: %v, %+v", err, g.Events())
	}
	if err := g.RequestAgain(expensesApp(false), registered(t), asker, t1); err != nil || g.Status() != value.Approved || len(g.Events()) != 1 {
		t.Errorf("requested while approved: %v, %+v", err, g.Events())
	}
	if e, ok := g.Events()[0].(GrantApproved); !ok || e.By != owner || e.Grant.ID != g.ID() {
		t.Errorf("event = %+v", g.Events()[0])
	}
}

func TestRejectAndRequestAgain(t *testing.T) {
	g, owner, asker := requested(t), mustAccount(t, 7), mustAccount(t, 6)
	if err := g.Reject(owner, t1); err != nil || g.Status() != value.Rejected || g.DecidedBy() != owner || g.DecidedAt() != t1 {
		t.Fatalf("reject: %v, %+v", err, g)
	}
	if err := g.Reject(owner, t1); err != nil || len(g.Events()) != 1 {
		t.Errorf("rejected again: %v, %+v", err, g.Events())
	}
	later := t1.Add(1)
	if err := g.RequestAgain(expensesApp(false), registered(t), asker, later); err != nil || g.Status() != value.Requested || g.RequestedBy() != asker || g.RequestedAt() != later ||
		!g.DecidedBy().IsZero() || !g.DecidedAt().IsZero() {
		t.Fatalf("request again: %v, %+v", err, g)
	}
	if e, ok := g.Events()[1].(GrantRequested); !ok || e.By != asker || len(g.Events()) != 2 {
		t.Errorf("events = %+v", g.Events())
	}
	// A rejected request may still be approved when the owner thinks again.
	g = requested(t)
	_ = g.Reject(owner, t1)
	if err := g.Approve(owner, t1); err != nil || g.Status() != value.Approved {
		t.Errorf("approve rejected: %v, %+v", err, g)
	}
}

// A scope whose grant policy is on_request is approved as it is asked for (ADR-026 §4),
// whichever app's API it belongs to.
func TestAnOnRequestScopeIsApprovedAsItIsAskedFor(t *testing.T) {
	values, err := value.ValidateAPI(value.APIInput{
		Name: "注文", Description: "説明",
		Scopes: []value.ScopeInput{{Name: "orders:read", GrantPolicy: "on_request"}, {Name: "orders:write"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	orders, err := NewAPI(value.RestoreAPIID("api-orders01"), value.RestoreAppID("app-orders01"), values, mustAccount(t, 7), t0)
	if err != nil {
		t.Fatal(err)
	}
	by := mustAccount(t, 5)
	for _, c := range []struct {
		api      *API
		scope    string
		approved bool
	}{
		{orders, "orders:read", true}, {orders, "orders:write", false},
		{NewSelfAPI(t0), "sites:read", true}, {NewSelfAPI(t0), "own-organization:read", true},
		{NewSelfAPI(t0), "users:read", false}, {NewSelfAPI(t0), "organizations:read", false},
	} {
		r, err := value.ValidateGrant(value.GrantInput{APIID: c.api.ID().String(), Scope: c.scope, Mode: "system_user"})
		if err != nil {
			t.Fatal(err)
		}
		g, err := NewGrant(value.RestoreGrantID("grant-a1"), expensesApp(false), c.api, r, by, t0)
		if err != nil {
			t.Fatal(err)
		}
		facts := GrantFacts{ID: g.ID(), App: expenses, API: c.api.ID(), Scope: r.Scope, Mode: value.SystemUser}
		want := []Event{GrantRequested{By: by, Grant: facts}}
		wantStatus := value.Requested
		if c.approved {
			want, wantStatus = append(want, GrantApprovedByPolicy{Grant: facts, Policy: value.OnRequest}), value.Approved
		}
		if g.Status() != wantStatus || !g.DecidedBy().IsZero() || (g.DecidedAt() == t0) != c.approved || (g.ApprovedBy() == value.OnRequest) != c.approved ||
			g.InEffect(expensesApp(false)) != c.approved || !slices.Equal(g.Events(), want) {
			t.Errorf("%s: %+v", c.scope, g)
		}
	}
}

// A rejected request for a scope that came to need no approval is approved as it is asked again.
func TestARejectedGrantIsApprovedOnRequestWhenAskedAgain(t *testing.T) {
	g, by := RestoreGrant(GrantSnapshot{
		ID: value.RestoreGrantID("grant-a1"), App: expenses, API: value.SelfAPIID, Scope: value.RestoreScopeName("sites:read"),
		Mode: value.Delegated, Status: value.Rejected, RequestedBy: mustAccount(t, 5), RequestedAt: t0, DecidedBy: mustAccount(t, 1), DecidedAt: t0,
	}), mustAccount(t, 5)
	if err := g.RequestAgain(expensesApp(false), registered(t), by, t1); !errors.Is(err, ErrNoSuchScope) || g.Status() != value.Rejected {
		t.Errorf("another API: %v %+v", err, g)
	}
	if err := g.RequestAgain(RestoreApp(AppSnapshot{ID: value.RestoreAppID("app-other001")}), NewSelfAPI(t0), by, t1); !errors.Is(err, ErrNoSuchScope) {
		t.Errorf("another app: %v", err)
	}
	if err := g.RequestAgain(expensesApp(false), NewSelfAPI(t0), by, t1); err != nil || g.Status() != value.Approved || !g.DecidedBy().IsZero() || g.DecidedAt() != t1 || len(g.Events()) != 2 {
		t.Errorf("again: %v %+v", err, g)
	}
}

func TestRejectRefusesAnApprovedGrant(t *testing.T) {
	g := requested(t)
	_ = g.Approve(mustAccount(t, 7), t1)
	if err := g.Reject(mustAccount(t, 7), t1); !errors.Is(err, ErrNotRequested) || g.Status() != value.Approved {
		t.Errorf("reject approved: %v, %+v", err, g)
	}
}

func TestRevoke(t *testing.T) {
	g, by := requested(t), mustAccount(t, 7)
	_ = g.Approve(by, t1)
	if err := g.Revoke(by); err != nil || !g.Revoked() {
		t.Fatalf("revoke: %v", err)
	}
	if e, ok := g.Events()[1].(GrantRevoked); !ok || e.By != by || e.Status != value.Approved || e.Grant.Scope.String() != "orders:read" {
		t.Errorf("event = %+v", g.Events()[1])
	}
}

func TestGrantChangesNeedAnActor(t *testing.T) {
	g := requested(t)
	for name, err := range map[string]error{
		"request again": g.RequestAgain(expensesApp(false), registered(t), value.AccountID{}, t1),
		"approve":       g.Approve(value.AccountID{}, t1),
		"reject":        g.Reject(value.AccountID{}, t1),
		"revoke":        g.Revoke(value.AccountID{}),
	} {
		if !errors.Is(err, value.ErrInvalidAccountID) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if g.Status() != value.Requested || g.Revoked() || len(g.Events()) != 0 {
		t.Errorf("changed: %+v", g)
	}
}

// ordersAPI has a scope of each grant policy.
func ordersAPI(t *testing.T) *API {
	t.Helper()
	values, err := value.ValidateAPI(value.APIInput{
		Name: "注文", Description: "説明",
		Scopes: []value.ScopeInput{
			{Name: "orders:read", GrantPolicy: "on_request_by_approved_app"}, {Name: "orders:write"}, {Name: "orders:list", GrantPolicy: "on_request"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewAPI(value.RestoreAPIID("api-orders01"), value.RestoreAppID("app-orders01"), values, mustAccount(t, 7), t0)
	if err != nil {
		t.Fatal(err)
	}
	return api
}

// A scope granted on request by an approved app is approved as an approved app asks for it, and
// works only while the app stays approved (ADR-026 §4, §8); another app waits for someone to approve.
func TestAScopeIsApprovedOnRequestByAnApprovedApp(t *testing.T) {
	api, by := ordersAPI(t), mustAccount(t, 5)
	approved, unapproved := expensesApp(true), expensesApp(false)
	g, err := NewGrant(value.RestoreGrantID("grant-a1"), approved, api, request(t, "orders:read", value.Delegated), by, t0)
	if err != nil {
		t.Fatal(err)
	}
	facts := GrantFacts{ID: g.ID(), App: expenses, API: api.ID(), Scope: value.RestoreScopeName("orders:read"), Mode: value.Delegated}
	want := []Event{GrantRequested{By: by, Grant: facts}, GrantApprovedByPolicy{Grant: facts, Policy: value.OnRequestByApprovedApp}}
	if g.Status() != value.Approved || !g.DecidedBy().IsZero() || g.DecidedAt() != t0 || g.ApprovedBy() != value.OnRequestByApprovedApp ||
		!slices.Equal(g.Events(), want) {
		t.Fatalf("approved app: %+v", g)
	}
	if !g.InEffect(approved) || g.InEffect(unapproved) || g.InEffect(RestoreApp(AppSnapshot{ID: value.RestoreAppID("app-other001")})) {
		t.Errorf("in effect while approved, %v; after the approval is withdrawn, %v", g.InEffect(approved), g.InEffect(unapproved))
	}

	for _, scope := range []string{"orders:read", "orders:write"} {
		g, err := NewGrant(value.RestoreGrantID("grant-a2"), unapproved, api, request(t, scope, value.Delegated), by, t0)
		if err != nil || g.Status() != value.Requested || !g.ApprovedBy().IsZero() || len(g.Events()) != 1 {
			t.Errorf("%s by an app not approved: %v %+v", scope, err, g)
		}
	}
	if g, _ := NewGrant(value.RestoreGrantID("grant-a3"), approved, api, request(t, "orders:write", value.Delegated), by, t0); g.Status() != value.Requested {
		t.Errorf("after_approval by an approved app: %+v", g)
	}
}

// A request that waits because the app was not approved is approved as the app, approved since,
// asks again; until then asking again changes nothing.
func TestAWaitingRequestIsApprovedAsTheAppApprovedSinceAsksAgain(t *testing.T) {
	api, by := ordersAPI(t), mustAccount(t, 5)
	g, err := NewGrant(value.RestoreGrantID("grant-a1"), expensesApp(false), api, request(t, "orders:read", value.Delegated), by, t0)
	if err != nil {
		t.Fatal(err)
	}
	g = restoredGrant(g)
	if err := g.RequestAgain(expensesApp(false), api, by, t1); err != nil || g.Status() != value.Requested || g.RequestedAt() != t0 || len(g.Events()) != 0 {
		t.Fatalf("not approved yet: %v %+v", err, g)
	}
	if err := g.RequestAgain(expensesApp(true), api, by, t1); err != nil || g.Status() != value.Approved || g.RequestedAt() != t1 ||
		g.DecidedAt() != t1 || g.ApprovedBy() != value.OnRequestByApprovedApp || len(g.Events()) != 2 {
		t.Errorf("approved since: %v %+v", err, g)
	}
	// An after_approval request still waits.
	w, _ := NewGrant(value.RestoreGrantID("grant-a2"), expensesApp(false), api, request(t, "orders:write", value.Delegated), by, t0)
	w = restoredGrant(w)
	if err := w.RequestAgain(expensesApp(true), api, by, t1); err != nil || w.Status() != value.Requested || len(w.Events()) != 0 {
		t.Errorf("after_approval: %v %+v", err, w)
	}
}

// Someone approving a grant approved because the app is approved makes it theirs, in effect whether
// the app stays approved or not; a grant approved on request stays as it is.
func TestApprovingAGrantOfAnApprovedAppMakesItIndependentOfTheApproval(t *testing.T) {
	api, by, owner := ordersAPI(t), mustAccount(t, 5), mustAccount(t, 7)
	g, _ := NewGrant(value.RestoreGrantID("grant-a1"), expensesApp(true), api, request(t, "orders:read", value.Delegated), by, t0)
	g = restoredGrant(g)
	if err := g.Approve(owner, t1); err != nil || g.DecidedBy() != owner || g.DecidedAt() != t1 || !g.ApprovedBy().IsZero() ||
		!g.InEffect(expensesApp(false)) || len(g.Events()) != 1 {
		t.Errorf("approved by the owner: %v %+v", err, g)
	}
	o, _ := NewGrant(value.RestoreGrantID("grant-a2"), expensesApp(false), api, request(t, "orders:list", value.Delegated), by, t0)
	o = restoredGrant(o)
	if err := o.Approve(owner, t1); err != nil || !o.DecidedBy().IsZero() || o.ApprovedBy() != value.OnRequest || len(o.Events()) != 0 {
		t.Errorf("on request: %v %+v", err, o)
	}
}
