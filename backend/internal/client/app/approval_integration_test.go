//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// appKeys has the key named "published" under every URL but one ending in /down, and reads a pasted
// key by its name.
type appKeys struct {
	beforeAnswer func() // while the auth app waits for the app
}

func keyNamed(name string) domain.PublicKey {
	return domain.RestorePublicKey(`{"kty":"test","name":"`+name+`"}`, "thumbprint-"+name)
}

func (k appKeys) FetchFrom(_ context.Context, url domain.AppURL) (domain.PublicKey, error) {
	if strings.HasSuffix(url.String(), "/down") {
		return domain.PublicKey{}, app.ErrAppKeyNotFetched
	}
	if k.beforeAnswer != nil {
		k.beforeAnswer()
	}
	return keyNamed("published"), nil
}

func (appKeys) Read(_ context.Context, pasted string) (domain.PublicKey, error) {
	if pasted == "bad" {
		return domain.PublicKey{}, domain.ErrInvalidPublicKey
	}
	return keyNamed(pasted), nil
}

// keyAssertions reads an assertion "<app ID> <key name>" as signed by that key.
type keyAssertions struct{}

func (keyAssertions) KeyOf(_ context.Context, assertion string, appID domain.AppID) (domain.PublicKey, error) {
	issuer, name, ok := strings.Cut(assertion, " ")
	if !ok || issuer != appID.String() {
		return domain.PublicKey{}, app.ErrInvalidClientAssertion
	}
	return keyNamed(name), nil
}

var approvalAdmin = principaltest.User(1, true)

const repository = "https://git.example/expenses"

func (f *appsFixture) createAt(t *testing.T, actor principal.Principal, name, url string) string {
	t.Helper()
	out, err := app.NewCreateAppUsecase(app.CreateAppDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.CreateAppInput{Actor: actor, Name: name, URL: url})
	if err != nil {
		t.Fatal(err)
	}
	return out.App.ID().String()
}

func (f *appsFixture) requestApprovalWith(keys appKeys, actor principal.Principal, appID, pasted string) (*domain.App, error) {
	out, err := app.NewRequestApprovalUsecase(app.RequestApprovalDeps{AppRepository: f.apps, AppKeyPort: keys, Now: f.clock}).
		Run(context.Background(), app.RequestApprovalInput{Actor: actor, AppID: appID, RepositoryURL: repository, PublicKey: pasted})
	return out.App, err
}

func (f *appsFixture) requestApproval(actor principal.Principal, appID, pasted string) (*domain.App, error) {
	return f.requestApprovalWith(appKeys{}, actor, appID, pasted)
}

// mustRequest returns the ID of the request.
func (f *appsFixture) mustRequest(t *testing.T, actor principal.Principal, appID, pasted string) string {
	t.Helper()
	a, err := f.requestApproval(actor, appID, pasted)
	if err != nil {
		t.Fatal(err)
	}
	return a.ApprovalRequest().ID.String()
}

// approvalRequests are the names of the apps an administrator can decide on.
func (f *appsFixture) approvalRequests(actor principal.Principal) (string, error) {
	out, err := app.NewListApprovalRequestsUsecase(app.ListApprovalRequestsDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.ListApprovalRequestsInput{Actor: actor})
	names := []string{}
	for _, a := range out.Apps {
		names = append(names, a.Name().String())
	}
	return strings.Join(names, ","), err
}

func (f *appsFixture) approveApp(actor principal.Principal, appID, requestID string) (*domain.App, error) {
	out, err := app.NewApproveAppUsecase(app.ApproveAppDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.ApproveAppInput{Actor: actor, AppID: appID, RequestID: requestID})
	return out.App, err
}

func (f *appsFixture) rejectApproval(actor principal.Principal, appID, requestID string) error {
	_, err := app.NewRejectApprovalUsecase(app.RejectApprovalDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.RejectApprovalInput{Actor: actor, AppID: appID, RequestID: requestID})
	return err
}

func (f *appsFixture) keyStatus(appID, key string) (string, error) {
	out, err := app.NewGetKeyStatusUsecase(app.GetKeyStatusDeps{AppRepository: f.apps, ClientAssertionPort: keyAssertions{}, Now: f.clock}).
		Run(context.Background(), app.GetKeyStatusInput{ClientID: appID, Assertion: appID + " " + key})
	return out.Status.String(), err
}

func (f *appsFixture) expectStatus(t *testing.T, appID, key, want string) {
	t.Helper()
	if got, err := f.keyStatus(appID, key); err != nil || got != want {
		t.Errorf("%s = %q %v, want %s", key, got, err, want)
	}
}

func (f *appsFixture) withdraw(actor principal.Principal, appID string) error {
	return app.NewWithdrawApprovalUsecase(app.WithdrawApprovalDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.WithdrawApprovalInput{Actor: actor, AppID: appID})
}

func (f *appsFixture) recordedApproval() string {
	out := []string{}
	for _, e := range f.events.events {
		if !strings.HasPrefix(e.Action, "apps:") || e.Action == "apps:create" || e.Action == "apps:update" {
			continue
		}
		out = append(out, fmt.Sprintf("%s %s %v %v %v", e.Action, e.Result, e.Details["key_thumbprint"], e.Details["app_url"], e.Details["replaced_key_thumbprint"]))
	}
	return strings.Join(out, ",")
}

// An owner requests the approval, an administrator decides, and the app learns it by asking with its
// key (ADR-026 §8). A new key replaces the old once approved; withdrawing removes it.
func TestAnAppIsApproved(t *testing.T) {
	f := newApps(t)
	owner := principaltest.User(21, false)
	id := f.createAt(t, owner, "経費", "https://expenses.example")

	f.expectStatus(t, id, "published", "unknown")
	for _, unknown := range []string{"app-unknown1", "bad id"} {
		if _, err := f.keyStatus(unknown, "published"); !errors.Is(err, domain.ErrAppNotFound) {
			t.Errorf("status of %s: %v", unknown, err)
		}
		if _, err := f.requestApproval(owner, unknown, ""); !errors.Is(err, domain.ErrAppNotFound) {
			t.Errorf("request of %s: %v", unknown, err)
		}
	}

	// Only an owner requests it, not even an administrator.
	var denial *audit.Denial
	if _, err := f.requestApproval(approvalAdmin, id, ""); !errors.Is(err, app.ErrNotAllowedRequestApproval) ||
		!errors.As(err, &denial) || denial.Action != "apps:request_approval" || denial.Target.ID != id {
		t.Errorf("administrator requests: %v", err)
	}
	first := f.mustRequest(t, owner, id, "")
	stored, _ := f.get(owner, id)
	if r := stored.ApprovalRequest(); r == nil || r.ID.String() != first || r.Key != keyNamed("published") || r.URL.String() != "https://expenses.example" ||
		r.Repository.String() != repository || r.RequestedBy.Int64() != 21 || !r.ExpiresAt.Equal(f.now.Add(domain.ApprovalRequestLifetime)) {
		t.Fatalf("stored = %+v", r)
	}
	f.expectStatus(t, id, "published", "requested")
	if got, err := f.approvalRequests(approvalAdmin); err != nil || got != "経費" {
		t.Errorf("listed: %q %v", got, err)
	}
	if _, err := f.approvalRequests(owner); !errors.Is(err, app.ErrNotAllowedReadApprovalRequests) {
		t.Errorf("owner lists: %v", err)
	}
	if _, err := f.approveApp(owner, id, first); !errors.Is(err, app.ErrNotAllowedApproveApp) {
		t.Errorf("owner approves: %v", err)
	}
	if err := f.rejectApproval(owner, id, first); !errors.Is(err, app.ErrNotAllowedApproveApp) {
		t.Errorf("owner rejects: %v", err)
	}

	f.now = f.now.Add(time.Minute)
	if _, err := f.approveApp(approvalAdmin, id, first); err != nil {
		t.Fatal(err)
	}
	stored, _ = f.get(owner, id)
	if a := stored.Approval(); a == nil || a.Key != keyNamed("published") || a.URL.String() != "https://expenses.example" || a.Repository.String() != repository ||
		a.ApprovedBy.Int64() != 1 || !a.ApprovedAt.Equal(f.now) || stored.ApprovalRequest() != nil {
		t.Fatalf("approved = %+v", stored)
	}
	if _, err := f.approveApp(approvalAdmin, id, first); !errors.Is(err, domain.ErrApprovalRequestNotFound) {
		t.Errorf("again: %v", err)
	}
	f.now = f.now.Add(2 * domain.ApprovalRequestLifetime)
	f.expectStatus(t, id, "published", "approved")

	if err := f.withdraw(owner, id); !errors.Is(err, app.ErrNotAllowedApproveApp) {
		t.Errorf("owner withdraws: %v", err)
	}
	if err := f.withdraw(approvalAdmin, id); err != nil {
		t.Fatal(err)
	}
	if err := f.withdraw(approvalAdmin, id); !errors.Is(err, domain.ErrNotApproved) {
		t.Errorf("withdraw again: %v", err)
	}
	f.expectStatus(t, id, "published", "unknown")

	want := "apps:request_approval success thumbprint-published https://expenses.example <nil>," +
		"apps:approve success thumbprint-published https://expenses.example <nil>," +
		"apps:withdraw_approval success thumbprint-published <nil> <nil>"
	if got := f.recordedApproval(); got != want {
		t.Errorf("audit = %s\nwant %s", got, want)
	}
}

// The owner of an app without a URL pastes the key.
func TestPastedKeys(t *testing.T) {
	f := newApps(t)
	owner := principaltest.User(21, false)
	id := f.createAt(t, owner, "集計", "")
	for _, pasted := range []string{"", "bad"} {
		var invalid *validation.Error
		if _, err := f.requestApproval(owner, id, pasted); !errors.As(err, &invalid) {
			t.Errorf("pasted %q: %v", pasted, err)
		}
	}
	first := f.mustRequest(t, owner, id, "first")
	if _, err := f.approveApp(approvalAdmin, id, first); err != nil {
		t.Fatal(err)
	}
	if _, err := f.requestApproval(owner, id, "first"); !errors.Is(err, domain.ErrKeyAlreadyApproved) {
		t.Errorf("the approved key: %v", err)
	}

	// A rejected request leaves the approval, and the next one takes its place.
	if err := f.rejectApproval(approvalAdmin, id, f.mustRequest(t, owner, id, "second")); err != nil {
		t.Fatal(err)
	}
	if got, err := f.approvalRequests(approvalAdmin); err != nil || got != "" {
		t.Errorf("listed after the rejection: %q %v", got, err)
	}
	f.expectStatus(t, id, "first", "approved")
	f.expectStatus(t, id, "second", "rejected")
	replaced := f.mustRequest(t, owner, id, "third")
	fourth := f.mustRequest(t, owner, id, "fourth")
	if _, err := f.approveApp(approvalAdmin, id, replaced); !errors.Is(err, domain.ErrApprovalRequestNotFound) {
		t.Errorf("approve the replaced one: %v", err)
	}
	f.expectStatus(t, id, "third", "unknown")
	if _, err := f.approveApp(approvalAdmin, id, fourth); err != nil {
		t.Fatal(err)
	}
	f.expectStatus(t, id, "first", "unknown")
	f.expectStatus(t, id, "fourth", "approved")

	late := f.mustRequest(t, owner, id, "late")
	f.now = f.now.Add(domain.ApprovalRequestLifetime)
	if got, err := f.approvalRequests(approvalAdmin); err != nil || got != "" {
		t.Errorf("late list: %q %v", got, err)
	}
	if _, err := f.approveApp(approvalAdmin, id, late); !errors.Is(err, domain.ErrApprovalRequestExpired) {
		t.Errorf("late approve: %v", err)
	}
	f.expectStatus(t, id, "late", "expired")

	want := "apps:request_approval success thumbprint-first  <nil>," +
		"apps:approve success thumbprint-first  <nil>," +
		"apps:request_approval success thumbprint-second  <nil>," +
		"apps:reject_approval success thumbprint-second  <nil>," +
		"apps:request_approval success thumbprint-third  <nil>," +
		"apps:request_approval success thumbprint-fourth  <nil>," +
		"apps:approve success thumbprint-fourth  thumbprint-first," +
		"apps:request_approval success thumbprint-late  <nil>"
	if got := f.recordedApproval(); got != want {
		t.Errorf("audit = %s\nwant %s", got, want)
	}
}

func TestTheKeyIsOfTheURLTheAppHas(t *testing.T) {
	f := newApps(t)
	owner := principaltest.User(21, false)
	id := f.createAt(t, owner, "経費", "https://expenses.example")
	move := func(url string) {
		t.Helper()
		a, _ := f.get(owner, id)
		if _, err := f.change(owner, id, a.Version(), app.ChangeAppInput{URL: &url}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.requestApproval(owner, id, "pasted"); !errors.Is(err, app.ErrPastedKeyOfAppWithURL) {
		t.Errorf("pasted: %v", err)
	}
	moving := appKeys{beforeAnswer: func() { move("https://moved.example") }}
	if _, err := f.requestApprovalWith(moving, owner, id, ""); !errors.Is(err, domain.ErrAppVersionConflict) {
		t.Errorf("moved while fetching: %v", err)
	}
	waiting := f.mustRequest(t, owner, id, "")
	move("https://moved.example/down")
	if _, err := f.approveApp(approvalAdmin, id, waiting); !errors.Is(err, domain.ErrApprovalRequestNotFound) {
		t.Errorf("approve after the change: %v", err)
	}
	if _, err := f.requestApproval(owner, id, ""); !errors.Is(err, app.ErrAppKeyNotFetched) {
		t.Errorf("no key there: %v", err)
	}
	if a, _ := f.get(owner, id); a.ApprovalRequest() != nil {
		t.Errorf("request = %+v", a.ApprovalRequest())
	}
}
