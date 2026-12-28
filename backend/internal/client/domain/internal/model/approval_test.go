package model

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

var (
	soon   = t0.Add(time.Minute) // while a request waits
	key1   = value.RestorePublicKey(`{"kty":"OKP"}`, "thumb-1")
	key2   = value.RestorePublicKey(`{"kty":"EC"}`, "thumb-2")
	repo   = value.RestoreRepositoryURL("https://git.example/expenses")
	first  = value.RestoreApprovalRequestID("apr-first")
	second = value.RestoreApprovalRequestID("apr-second")
	admin  = account(1)
	owner  = account(7)
)

// approvalOf is a request with a key taken from the URL the app has.
func approvalOf(a *App, id value.ApprovalRequestID, key value.PublicKey) value.ApprovalRequestValues {
	return value.ApprovalRequestValues{ID: id, Key: key, URL: a.URL(), Repository: repo}
}

func requestedWith(t *testing.T, a *App, id value.ApprovalRequestID, key value.PublicKey) *App {
	t.Helper()
	if err := a.RequestApproval(approvalOf(a, id, key), owner, t0); err != nil {
		t.Fatal(err)
	}
	return restoredApp(a)
}

func requestedApp(t *testing.T) *App {
	t.Helper()
	return requestedWith(t, newTestApp(t, 7), first, key1)
}

func approvedTestApp(t *testing.T) *App {
	t.Helper()
	a := requestedApp(t)
	if err := a.Approve(first, admin, t0); err != nil {
		t.Fatal(err)
	}
	return restoredApp(a)
}

func restoredApp(a *App) *App {
	return RestoreApp(AppSnapshot{
		ID: a.ID(), Name: a.Name(), Description: a.Description(), URL: a.URL(), Owners: a.Owners(), Approval: a.Approval(),
		ApprovalRequest: a.ApprovalRequest(), Version: a.Version(), CreatedAt: a.CreatedAt(), UpdatedAt: a.UpdatedAt(),
	})
}

func TestAnOwnerRequestsTheApproval(t *testing.T) {
	a := newTestApp(t, 7)
	elsewhere := approvalOf(a, first, key1)
	elsewhere.URL = value.RestoreAppURL("https://elsewhere.example")
	for name, got := range map[string]struct{ err, want error }{
		"not an owner":         {a.RequestApproval(approvalOf(a, first, key1), admin, t0), ErrNotOwner},
		"no ID":                {a.RequestApproval(approvalOf(a, value.ApprovalRequestID{}, key1), owner, t0), value.ErrInvalidApprovalRequestID},
		"no key":               {a.RequestApproval(approvalOf(a, first, value.PublicKey{}), owner, t0), value.ErrInvalidPublicKey},
		"a key of another URL": {a.RequestApproval(elsewhere, owner, t0), ErrAppVersionConflict},
	} {
		if !errors.Is(got.err, got.want) {
			t.Errorf("%s: %v", name, got.err)
		}
	}
	if a.ApprovalRequest() != nil {
		t.Fatalf("request = %+v", a.ApprovalRequest())
	}
	if err := a.RequestApproval(approvalOf(a, first, key1), owner, t0); err != nil {
		t.Fatal(err)
	}
	expires := t0.Add(value.ApprovalRequestLifetime)
	r := a.ApprovalRequest()
	if *r != (ApprovalRequest{ID: first, Key: key1, URL: a.URL(), Repository: repo, RequestedBy: owner, RequestedAt: t0, ExpiresAt: expires}) ||
		!r.AwaitsDecision(expires.Add(-time.Nanosecond)) || r.AwaitsDecision(expires) || a.Approval() != nil {
		t.Errorf("request = %+v", r)
	}
	if !slices.Contains(a.Events(), Event(AppApprovalRequested{By: owner, App: a.ID(), Key: key1, URL: a.URL(), Repository: repo})) {
		t.Errorf("events = %+v", a.Events())
	}
}

func TestANewRequestTakesThePlaceOfTheLast(t *testing.T) {
	a := requestedWith(t, requestedApp(t), second, key2)
	if err := a.Approve(first, admin, soon); !errors.Is(err, ErrApprovalRequestNotFound) {
		t.Errorf("approve the replaced one: %v", err)
	}
	if err := a.Approve(second, admin, soon); err != nil || a.Approval().Key != key2 {
		t.Errorf("approve the new one: %v", err)
	}
}

func TestAnAdministratorApprovesAnAppWithTheRequestedKey(t *testing.T) {
	a := requestedApp(t)
	if err := a.Approve(first, admin, soon); err != nil {
		t.Fatal(err)
	}
	if got := a.Approval(); got == nil || *got != (Approval{Key: key1, URL: a.URL(), Repository: repo, ApprovedBy: admin, ApprovedAt: soon}) || !a.UpdatedAt().Equal(soon) || a.Version() != 1 {
		t.Errorf("approval = %+v, app = %+v", got, a)
	}
	if !slices.Equal(a.Events(), []Event{AppApproved{By: admin, App: a.ID(), Key: key1, URL: a.URL(), Repository: repo}}) {
		t.Errorf("events = %+v", a.Events())
	}
	if err := a.Approve(first, admin, soon); a.ApprovalRequest() != nil || !errors.Is(err, ErrApprovalRequestNotFound) {
		t.Errorf("approve twice: %v", err)
	}
}

// An app that lost its key asks again; the approval takes the new key in place of the old.
func TestApprovingAgainReplacesTheKey(t *testing.T) {
	a := approvedTestApp(t)
	if err := a.RequestApproval(approvalOf(a, second, key1), owner, t0); !errors.Is(err, ErrKeyAlreadyApproved) {
		t.Errorf("the approved key again: %v", err)
	}
	a = requestedWith(t, a, second, key2)
	if a.KeyStatus(key1, soon) != value.KeyApproved || a.KeyStatus(key2, soon) != value.KeyRequested {
		t.Error("the old key does not hold until the new one is approved")
	}
	if err := a.Approve(second, account(2), soon); err != nil {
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
	a := requestedWith(t, approvedTestApp(t), second, key2)
	if err := a.RejectApproval(second, admin, soon); err != nil {
		t.Fatal(err)
	}
	if a.Approval() == nil || !slices.Equal(a.Events(), []Event{AppApprovalRejected{By: admin, App: a.ID(), Key: key2, URL: a.URL(), Repository: repo}}) {
		t.Errorf("approval = %+v, events = %+v", a.Approval(), a.Events())
	}
	a = restoredApp(a)
	if r := a.ApprovalRequest(); !r.Rejected() || r.RejectedBy != admin || !r.RejectedAt.Equal(soon) {
		t.Errorf("request = %+v", r)
	}
	if err := a.Approve(second, admin, soon); !errors.Is(err, ErrApprovalRequestRejected) {
		t.Errorf("approve rejected: %v", err)
	}
}

func TestDecidingRefusals(t *testing.T) {
	a := requestedApp(t)
	expired := t0.Add(value.ApprovalRequestLifetime)
	for name, got := range map[string]struct{ err, want error }{
		"unknown request": {a.Approve(second, admin, soon), ErrApprovalRequestNotFound},
		"nobody":          {a.Approve(first, value.AccountID{}, soon), value.ErrInvalidAccountID},
		"expired":         {a.RejectApproval(first, admin, expired), ErrApprovalRequestExpired},
		"no request":      {newTestApp(t, 7).Approve(first, admin, soon), ErrApprovalRequestNotFound},
	} {
		if !errors.Is(got.err, got.want) {
			t.Errorf("%s: %v", name, got.err)
		}
	}
	if a.Approval() != nil || len(a.Events()) != 0 {
		t.Errorf("app = %+v", a)
	}
}

func TestWithdrawingTakesTheKeyAway(t *testing.T) {
	if err := requestedApp(t).WithdrawApproval(admin, soon); !errors.Is(err, ErrNotApproved) {
		t.Errorf("not approved: %v", err)
	}
	a := approvedTestApp(t)
	if err := a.WithdrawApproval(admin, soon); err != nil {
		t.Fatal(err)
	}
	if a.Approval() != nil || !a.UpdatedAt().Equal(soon) || !slices.Equal(a.Events(), []Event{AppApprovalWithdrawn{By: admin, App: a.ID(), Key: key1}}) {
		t.Errorf("app = %+v, events = %+v", a, a.Events())
	}
	if got := a.KeyStatus(key1, soon); got != value.KeyUnknown {
		t.Errorf("status = %v", got)
	}
}

// The administrator would otherwise see a URL the key was not taken from.
func TestChangingTheURLCancelsARequestThatWaits(t *testing.T) {
	change := func(a *App, url string) *App {
		t.Helper()
		to := value.RestoreAppURL(url)
		if err := a.Change(owner, a.Version(), value.AppChange{URL: &to}, soon); err != nil {
			t.Fatal(err)
		}
		return a
	}
	if a := change(requestedWith(t, approvedTestApp(t), second, key2), "https://moved.example"); a.ApprovalRequest() != nil || a.Approval() == nil {
		t.Errorf("request = %+v, approval = %+v", a.ApprovalRequest(), a.Approval())
	}
	a := requestedApp(t)
	name := value.RestoreAppName("別の名前")
	if err := a.Change(owner, a.Version(), value.AppChange{Name: &name}, soon); err != nil || a.ApprovalRequest() == nil {
		t.Errorf("a new name: %v, request = %+v", err, a.ApprovalRequest())
	}
	_ = a.RejectApproval(first, admin, soon)
	if a = change(a, "https://moved.example"); a.ApprovalRequest() == nil {
		t.Error("the rejection is gone")
	}
}

func TestKeyStatus(t *testing.T) {
	requested, rejected := requestedApp(t), requestedApp(t)
	_ = rejected.RejectApproval(first, admin, soon)
	expired := t0.Add(value.ApprovalRequestLifetime)
	for name, got := range map[string]struct{ status, want value.KeyStatus }{
		"no request":           {newTestApp(t, 7).KeyStatus(key1, soon), value.KeyUnknown},
		"another key":          {requested.KeyStatus(key2, soon), value.KeyUnknown},
		"requested":            {requested.KeyStatus(key1, soon), value.KeyRequested},
		"expired":              {requested.KeyStatus(key1, expired), value.KeyExpired},
		"rejected":             {rejected.KeyStatus(key1, expired), value.KeyRejected},
		"approved, much later": {approvedTestApp(t).KeyStatus(key1, t0.AddDate(1, 0, 0)), value.KeyApproved},
	} {
		if got.status != got.want {
			t.Errorf("%s: %v", name, got.status)
		}
	}
}

// An approved app signs anyone in; any other app, only the people who allowed it the scopes.
func TestAppsSignInWithApprovalOrConsent(t *testing.T) {
	id, err := value.NewConsentID(value.RestoreAppID("app_1"), mustAccount(t, 7))
	if err != nil {
		t.Fatal(err)
	}
	none, given := NoConsent(id), NoConsent(id)
	given.Give(scopeNames(t, "openid", "profile"), soon)
	scopes := scopeNames(t, "openid", "profile")
	if !approvedTestApp(t).MaySignIn(none, scopes, soon) {
		t.Error("approved")
	}
	if requestedApp(t).MaySignIn(none, scopes, soon) || requestedApp(t).MaySignIn(given, scopeNames(t, "openid", "email"), soon) {
		t.Error("not approved, not allowed")
	}
	if !requestedApp(t).MaySignIn(given, scopes, soon) {
		t.Error("not approved, allowed")
	}
	withdrawn := approvedTestApp(t)
	if err := withdrawn.WithdrawApproval(admin, soon); err != nil || withdrawn.MaySignIn(none, scopes, soon) {
		t.Errorf("withdrawn: %v", err)
	}
}

// offline_access needs an approved app and the person's consent, both (ADR-027 §6).
func TestOfflineAccessNeedsApprovalAndConsent(t *testing.T) {
	id, err := value.NewConsentID(value.RestoreAppID("app_1"), mustAccount(t, 7))
	if err != nil {
		t.Fatal(err)
	}
	scopes := scopeNames(t, "openid", "offline_access")
	none, given := NoConsent(id), NoConsent(id)
	given.Give(scopes, soon)
	if approvedTestApp(t).MaySignIn(none, scopes, soon) {
		t.Error("approved without consent")
	}
	if requestedApp(t).MaySignIn(given, scopes, soon) {
		t.Error("consent without approval")
	}
	if !approvedTestApp(t).MaySignIn(given, scopes, soon) {
		t.Error("both")
	}
	if approvedTestApp(t).MaySignIn(given, scopes, soon.Add(OfflineAccessLifetime)) {
		t.Error("after a year")
	}
}
