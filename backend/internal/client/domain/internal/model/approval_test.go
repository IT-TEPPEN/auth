package model

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

var (
	soon = t0.Add(time.Minute) // while a request waits
	key1 = value.RestorePublicKey(`{"kty":"OKP"}`, "thumb-1")
	key2 = value.RestorePublicKey(`{"kty":"EC"}`, "thumb-2")
	repo = value.RestoreRepositoryURL("https://git.example/expenses")
)

func registration(code string, key value.PublicKey) value.RegistrationRequest {
	return value.RegistrationRequest{
		UserCode: value.RestoreUserCode(code), DeviceCode: value.RestoreDeviceCodeHash("hash-" + code), Key: key, From: "192.0.2.1",
	}
}

func startedApp(t *testing.T, code string) *App {
	t.Helper()
	a := newTestApp(t, 7)
	if err := a.Register(registration(code, key1), t0); err != nil {
		t.Fatal(err)
	}
	return restoredApp(a)
}

func requestedApp(t *testing.T, code string) *App {
	t.Helper()
	a := startedApp(t, code)
	if err := a.RequestApproval(value.RestoreUserCode(code), repo, account(7), t0); err != nil {
		t.Fatal(err)
	}
	return restoredApp(a)
}

func restoredApp(a *App) *App {
	return RestoreApp(AppSnapshot{
		ID: a.ID(), Name: a.Name(), Description: a.Description(), Owners: a.Owners(), Approval: a.Approval(),
		Registrations: a.Registrations(), Version: a.Version(), CreatedAt: a.CreatedAt(), UpdatedAt: a.UpdatedAt(),
	})
}

func TestAnAdministratorApprovesAnAppWithTheKeyItAskedWith(t *testing.T) {
	a, admin := requestedApp(t, "BCDF-GHJK"), account(1)
	if a.Approval() != nil {
		t.Fatal("approved before")
	}
	if err := a.Approve(value.RestoreUserCode("BCDF-GHJK"), admin, soon); err != nil {
		t.Fatal(err)
	}
	if got := a.Approval(); got == nil || *got != (Approval{Key: key1, Repository: repo, ApprovedBy: admin, ApprovedAt: soon}) || !a.UpdatedAt().Equal(soon) || a.Version() != 1 {
		t.Errorf("approval = %+v, app = %+v", got, a)
	}
	if !slices.Equal(a.Events(), []Event{AppApproved{By: admin, App: a.ID(), Key: key1, From: "192.0.2.1", Repository: repo}}) {
		t.Errorf("events = %+v", a.Events())
	}
	if r, ok := a.RegistrationOf(value.RestoreUserCode("BCDF-GHJK")); !ok || r.Status != value.RegistrationApproved || r.DecidedBy != admin || !r.DecidedAt.Equal(soon) {
		t.Errorf("registration = %+v", r)
	}
	if err := a.Approve(value.RestoreUserCode("BCDF-GHJK"), admin, soon); !errors.Is(err, ErrRegistrationDecided) {
		t.Errorf("approve twice: %v", err)
	}
}

// An app that lost its key asks again; the approval takes the new key in place of the old.
func TestApprovingAgainReplacesTheKey(t *testing.T) {
	a, admin := requestedApp(t, "BCDF-GHJK"), account(1)
	_ = a.Approve(value.RestoreUserCode("BCDF-GHJK"), admin, t0)
	if err := a.Register(registration("LMNP-QRST", key2), t0); err != nil {
		t.Fatal(err)
	}
	if err := a.RequestApproval(value.RestoreUserCode("LMNP-QRST"), repo, account(7), t0); err != nil {
		t.Fatal(err)
	}
	a = restoredApp(a)
	if err := a.Approve(value.RestoreUserCode("LMNP-QRST"), account(2), soon); err != nil {
		t.Fatal(err)
	}
	if got := a.Approval(); got.Key != key2 || got.ApprovedBy != account(2) {
		t.Errorf("approval = %+v", got)
	}
	if e := a.Events()[0].(AppApproved); e.Key != key2 || e.Replaced != key1 {
		t.Errorf("event = %+v", e)
	}
}

func TestRejectingARequestLeavesTheApproval(t *testing.T) {
	a, admin := requestedApp(t, "BCDF-GHJK"), account(1)
	if err := a.RejectRegistration(value.RestoreUserCode("BCDF-GHJK"), admin, soon); err != nil {
		t.Fatal(err)
	}
	if a.Approval() != nil || !slices.Equal(a.Events(), []Event{AppRegistrationRejected{By: admin, App: a.ID(), Key: key1, From: "192.0.2.1"}}) {
		t.Errorf("approval = %+v, events = %+v", a.Approval(), a.Events())
	}
	if err := a.Approve(value.RestoreUserCode("BCDF-GHJK"), admin, soon); !errors.Is(err, ErrRegistrationDecided) {
		t.Errorf("approve rejected: %v", err)
	}
}

func TestDecidingRefusals(t *testing.T) {
	a := requestedApp(t, "BCDF-GHJK")
	expired := t0.Add(value.ApprovalRequestLifetime)
	for name, err := range map[string]error{
		"unknown code": a.Approve(value.RestoreUserCode("LMNP-QRST"), account(1), soon),
		"nobody":       a.Approve(value.RestoreUserCode("BCDF-GHJK"), value.AccountID{}, soon),
		"expired":      a.RejectRegistration(value.RestoreUserCode("BCDF-GHJK"), account(1), expired),
	} {
		want := map[string]error{"unknown code": ErrRegistrationNotFound, "nobody": value.ErrInvalidAccountID, "expired": ErrRegistrationExpired}[name]
		if !errors.Is(err, want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if a.Approval() != nil || len(a.Events()) != 0 {
		t.Errorf("app = %+v", a)
	}
	// Just before it expires, it is still waiting.
	if err := a.Approve(value.RestoreUserCode("BCDF-GHJK"), account(1), expired.Add(-time.Nanosecond)); err != nil {
		t.Errorf("before expiry: %v", err)
	}
}

func TestWithdrawingTakesTheKeyAway(t *testing.T) {
	a, admin := requestedApp(t, "BCDF-GHJK"), account(1)
	if err := a.WithdrawApproval(admin, soon); !errors.Is(err, ErrNotApproved) {
		t.Errorf("not approved: %v", err)
	}
	_ = a.Approve(value.RestoreUserCode("BCDF-GHJK"), admin, t0)
	a = restoredApp(a)
	if err := a.WithdrawApproval(admin, soon); err != nil {
		t.Fatal(err)
	}
	if a.Approval() != nil || !a.UpdatedAt().Equal(soon) || !slices.Equal(a.Events(), []Event{AppApprovalWithdrawn{By: admin, App: a.ID(), Key: key1}}) {
		t.Errorf("app = %+v, events = %+v", a, a.Events())
	}
}

// Anyone may ask without signing in, so an app waits for a few requests at a time. Expired ones go
// with the next request.
func TestAnAppWaitsForAFewRequests(t *testing.T) {
	a := newTestApp(t, 7)
	for i := range MaxWaitingRegistrations {
		if err := a.Register(registration(fmt.Sprintf("BCDF-GHJ%c", "KLMNP"[i]), key1), t0); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.Register(registration("QRST-VWXZ", key1), t0); !errors.Is(err, ErrTooManyRegistrations) {
		t.Errorf("one more: %v", err)
	}
	// One an owner requested the approval with waits for the administrator, not for an owner.
	_ = a.RequestApproval(value.RestoreUserCode("BCDF-GHJK"), repo, account(7), t0)
	if err := a.Register(registration("QRST-VWXZ", key1), t0); err != nil {
		t.Errorf("after a request: %v", err)
	}
	later := t0.Add(value.RegistrationLifetime)
	if err := a.Register(registration("ZZZZ-ZZZZ", key1), later); err != nil || len(a.Registrations()) != 2 {
		t.Errorf("after expiry: %v %+v", err, a.Registrations())
	}
	if err := a.Register(value.RegistrationRequest{UserCode: value.RestoreUserCode("BCDF-BCDF")}, later); !errors.Is(err, value.ErrInvalidPublicKey) {
		t.Errorf("no key: %v", err)
	}
}

// The app asks how its request stands (RFC 8628 §3.5).
func TestPoll(t *testing.T) {
	a := startedApp(t, "BCDF-GHJK")
	hash := value.RestoreDeviceCodeHash("hash-BCDF-GHJK")
	at := t0.Add(time.Second)
	if status, err := a.Poll(hash, at); err != nil || status != value.RegistrationStarted {
		t.Errorf("first: %v %v", status, err)
	}
	if _, err := a.Poll(hash, at.Add(value.RegistrationInterval-time.Nanosecond)); !errors.Is(err, ErrSlowDown) {
		t.Errorf("too soon: %v", err)
	}
	_ = a.RequestApproval(value.RestoreUserCode("BCDF-GHJK"), repo, account(7), at)
	at = t0.Add(value.ApprovalRequestLifetime) // it waits longer once requested
	if status, err := a.Poll(hash, at); err != nil || status != value.RegistrationRequested {
		t.Errorf("requested: %v %v", status, err)
	}
	_ = a.Approve(value.RestoreUserCode("BCDF-GHJK"), account(1), at)
	at = at.Add(value.RegistrationInterval)
	if status, err := a.Poll(hash, at); err != nil || status != value.RegistrationApproved {
		t.Errorf("approved: %v %v", status, err)
	}
	if r, _ := a.RegistrationByDeviceCode(hash); !r.PolledAt.Equal(at) {
		t.Errorf("polled at = %v", r.PolledAt)
	}
	// The answer stays after the request would have expired.
	if status, err := a.Poll(hash, at.Add(value.ApprovalRequestLifetime)); err != nil || status != value.RegistrationApproved {
		t.Errorf("approved, later: %v %v", status, err)
	}
	if _, err := a.Poll(value.RestoreDeviceCodeHash("other"), at); !errors.Is(err, ErrRegistrationNotFound) {
		t.Errorf("unknown: %v", err)
	}

	for name, app := range map[string]*App{"started": startedApp(t, "LMNP-QRST"), "requested": requestedApp(t, "LMNP-QRST")} {
		if _, err := app.Poll(value.RestoreDeviceCodeHash("hash-LMNP-QRST"), t0.Add(value.ApprovalRequestLifetime)); !errors.Is(err, ErrRegistrationExpired) {
			t.Errorf("%s, expired: %v", name, err)
		}
	}
}

// Anyone may start a registration, so only an owner's word makes it a request (ADR-026 §8).
func TestAnOwnerRequestsTheApproval(t *testing.T) {
	code, owner := value.RestoreUserCode("BCDF-GHJK"), account(7)
	a := startedApp(t, "BCDF-GHJK")
	expired := t0.Add(value.RegistrationLifetime)
	for name, got := range map[string]struct{ err, want error }{
		"approve before":   {a.Approve(code, account(1), soon), ErrRegistrationNotRequested},
		"reject before":    {a.RejectRegistration(code, account(1), soon), ErrRegistrationNotRequested},
		"not an owner":     {a.RequestApproval(code, repo, account(1), soon), ErrNotOwner},
		"unknown code":     {a.RequestApproval(value.RestoreUserCode("LMNP-QRST"), repo, owner, soon), ErrRegistrationNotFound},
		"after it expired": {a.RequestApproval(code, repo, owner, expired), ErrRegistrationExpired},
	} {
		if !errors.Is(got.err, got.want) {
			t.Errorf("%s: %v", name, got.err)
		}
	}
	if err := a.RequestApproval(code, repo, owner, soon); err != nil {
		t.Fatal(err)
	}
	r, _ := a.RegistrationOf(code)
	if r.Status != value.RegistrationRequested || r.Repository != repo || r.RequestedBy != owner || !r.RequestedAt.Equal(soon) ||
		!r.ExpiresAt.Equal(soon.Add(value.ApprovalRequestLifetime)) || !r.AwaitsDecision(expired) || r.AwaitsDecision(r.ExpiresAt) {
		t.Errorf("requested = %+v", r)
	}
	if !slices.Equal(a.Events(), []Event{AppApprovalRequested{By: owner, App: a.ID(), Key: key1, From: "192.0.2.1", Repository: repo}}) {
		t.Errorf("events = %+v", a.Events())
	}
	if err := a.RequestApproval(code, repo, owner, soon); !errors.Is(err, ErrRegistrationRequested) {
		t.Errorf("twice: %v", err)
	}
	_ = a.RejectRegistration(code, account(1), soon)
	if err := a.RequestApproval(code, repo, owner, soon); !errors.Is(err, ErrRegistrationDecided) {
		t.Errorf("after the decision: %v", err)
	}
}

// Decided registrations stay, so that the app gets its answer; one waiting for the decision goes.
func TestANewRequestTakesThePlaceOfTheOneWaiting(t *testing.T) {
	a := newTestApp(t, 7)
	for i, code := range []string{"BCDF-GHJK", "BCDF-GHJL", "BCDF-GHJM"} {
		_ = a.Register(registration(code, key1), t0)
		if err := a.RequestApproval(value.RestoreUserCode(code), repo, account(7), t0); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			_ = a.RejectRegistration(value.RestoreUserCode(code), account(1), t0)
		}
	}
	var codes []string
	for _, r := range a.Registrations() {
		codes = append(codes, r.UserCode.String())
	}
	if !slices.Equal(codes, []string{"BCDF-GHJK", "BCDF-GHJM"}) {
		t.Errorf("registrations = %v", codes)
	}
}
