package model

import (
	"errors"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

var expenses = value.RestoreAppID("app-expense1")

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
	g, err := NewGrant(value.RestoreGrantID("grant-a1"), expenses, registered(t), request(t, "orders:read", value.SystemUser), mustAccount(t, 5), t0)
	if err != nil {
		t.Fatal(err)
	}
	return restoredGrant(g)
}

func restoredGrant(g *Grant) *Grant {
	return RestoreGrant(GrantSnapshot{
		ID: g.ID(), App: g.App(), API: g.API(), Scope: g.Scope(), Mode: g.Mode(), Status: g.Status(),
		RequestedBy: g.RequestedBy(), RequestedAt: g.RequestedAt(), DecidedBy: g.DecidedBy(), DecidedAt: g.DecidedAt(),
	})
}

func TestNewGrant(t *testing.T) {
	by := mustAccount(t, 5)
	g, err := NewGrant(value.RestoreGrantID("grant-a1"), expenses, registered(t), request(t, "orders:read", value.SystemUser), by, t0)
	if err != nil {
		t.Fatal(err)
	}
	if g.ID().String() != "grant-a1" || g.App() != expenses || g.API().String() != "api-orders01" || g.Scope().String() != "orders:read" ||
		g.Mode() != value.SystemUser || g.Status() != value.Requested || g.RequestedBy() != by || g.RequestedAt() != t0 ||
		!g.DecidedBy().IsZero() || !g.DecidedAt().IsZero() || g.Revoked() {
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
		app   value.AppID
		scope string
		by    value.AccountID
		want  error
	}{
		"no id":         {value.GrantID{}, expenses, "orders:read", by, value.ErrInvalidGrantID},
		"no app":        {value.RestoreGrantID("grant-a1"), value.AppID{}, "orders:read", by, value.ErrInvalidAppID},
		"no actor":      {value.RestoreGrantID("grant-a1"), expenses, "orders:read", value.AccountID{}, value.ErrInvalidAccountID},
		"own API":       {value.RestoreGrantID("grant-a1"), api.App(), "orders:read", by, ErrOwnAPI},
		"unknown scope": {value.RestoreGrantID("grant-a1"), expenses, "orders:delete", by, ErrNoSuchScope},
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
	if err := g.RequestAgain(asker, t1); err != nil || g.Status() != value.Approved || len(g.Events()) != 1 {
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
	if err := g.RequestAgain(asker, later); err != nil || g.Status() != value.Requested || g.RequestedBy() != asker || g.RequestedAt() != later ||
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
		"request again": g.RequestAgain(value.AccountID{}, t1),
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
