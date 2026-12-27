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
)

// keyAssertions reads an assertion "<app ID> <key name>" as signed by that key.
type keyAssertions struct{}

func keyNamed(name string) domain.PublicKey {
	return domain.RestorePublicKey(`{"kty":"test","name":"`+name+`"}`, "thumbprint-"+name)
}

func (keyAssertions) KeyOf(_ context.Context, assertion string, appID domain.AppID) (domain.PublicKey, error) {
	issuer, name, ok := strings.Cut(assertion, " ")
	if !ok || issuer != appID.String() {
		return domain.PublicKey{}, app.ErrInvalidClientAssertion
	}
	return keyNamed(name), nil
}

func (k keyAssertions) Check(ctx context.Context, assertion string, appID domain.AppID, key domain.PublicKey) error {
	got, err := k.KeyOf(ctx, assertion, appID)
	if err != nil {
		return err
	}
	if got != key {
		return app.ErrInvalidClientAssertion
	}
	return nil
}

var approvalAdmin = principaltest.User(1, true)

func (f *appsFixture) registerKey(appID, key string) (app.RegisterKeyOutput, error) {
	return app.NewRegisterKeyUsecase(app.RegisterKeyDeps{AppRepository: f.apps, ClientAssertionPort: keyAssertions{}, Now: f.clock}).
		Run(context.Background(), app.RegisterKeyInput{ClientID: appID, Assertion: appID + " " + key, From: "192.0.2.1"})
}

func (f *appsFixture) poll(appID, deviceCode, key string) error {
	return app.NewPollRegistrationUsecase(app.PollRegistrationDeps{AppRepository: f.apps, ClientAssertionPort: keyAssertions{}, Now: f.clock}).
		Run(context.Background(), app.PollRegistrationInput{ClientID: appID, DeviceCode: deviceCode, Assertion: appID + " " + key})
}

const repository = "https://git.example/expenses"

func (f *appsFixture) requestApproval(actor principal.Principal, code string) error {
	_, err := app.NewRequestApprovalUsecase(app.RequestApprovalDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.RequestApprovalInput{Actor: actor, UserCode: code, RepositoryURL: repository})
	return err
}

// approvalRequests are the user codes an administrator can decide on.
func (f *appsFixture) approvalRequests(actor principal.Principal) (string, error) {
	out, err := app.NewListApprovalRequestsUsecase(app.ListApprovalRequestsDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.ListApprovalRequestsInput{Actor: actor})
	codes := []string{}
	for _, r := range out.Requests {
		codes = append(codes, r.App.Name().String()+" "+r.Registration.UserCode.String())
	}
	return strings.Join(codes, ","), err
}

func (f *appsFixture) approveApp(actor principal.Principal, code string) (*domain.App, error) {
	out, err := app.NewApproveAppUsecase(app.ApproveAppDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.ApproveAppInput{Actor: actor, UserCode: code})
	return out.App, err
}

func (f *appsFixture) rejectRegistration(actor principal.Principal, code string) error {
	_, err := app.NewRejectRegistrationUsecase(app.RejectRegistrationDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.RejectRegistrationInput{Actor: actor, UserCode: code})
	return err
}

func (f *appsFixture) registration(actor principal.Principal, code string) (domain.Registration, error) {
	out, err := app.NewGetRegistrationUsecase(app.GetRegistrationDeps{AppRepository: f.apps}).
		Run(context.Background(), app.GetRegistrationInput{Actor: actor, UserCode: code})
	return out.Registration, err
}

func (f *appsFixture) withdraw(actor principal.Principal, appID string) error {
	return app.NewWithdrawApprovalUsecase(app.WithdrawApprovalDeps{AppRepository: f.apps, Now: f.clock}).
		Run(context.Background(), app.WithdrawApprovalInput{Actor: actor, AppID: appID})
}

func (f *appsFixture) recordedApproval() string {
	out := []string{}
	for _, e := range f.events.events {
		if !strings.HasPrefix(e.Action, "apps:") || e.Action == "apps:create" {
			continue
		}
		out = append(out, fmt.Sprintf("%s %s %v %v %v", e.Action, e.Result, e.Details["key_thumbprint"], e.Details["from"], e.Details["replaced_key_thumbprint"]))
	}
	return strings.Join(out, ",")
}

// An app starts with a key, an owner requests the approval by the code, an administrator approves it,
// and the app learns it by polling with the same key (ADR-026 §8). Asking again replaces the key; withdrawing removes it.
func TestAnAppIsApprovedByTheCode(t *testing.T) {
	f := newApps(t)
	owner := principaltest.User(21, false)
	id := f.create(t, owner, "経費").ID().String()

	asked, err := f.registerKey(id, "first")
	if err != nil {
		t.Fatal(err)
	}
	code := asked.UserCode.String()
	if len(code) != 9 || code[4] != '-' || len(asked.DeviceCode) != 43 {
		t.Errorf("asked = %+v", asked)
	}
	if err := f.poll(id, asked.DeviceCode, "first"); !errors.Is(err, app.ErrRegistrationPending) {
		t.Errorf("pending: %v", err)
	}
	f.now = f.now.Add(time.Second)
	if err := f.poll(id, asked.DeviceCode, "first"); !errors.Is(err, domain.ErrSlowDown) {
		t.Errorf("too soon: %v", err)
	}
	// A poll answered slow_down counts too, so polling stays slow.
	f.now = f.now.Add(domain.RegistrationInterval - time.Second/2)
	if err := f.poll(id, asked.DeviceCode, "first"); !errors.Is(err, domain.ErrSlowDown) {
		t.Errorf("still too soon: %v", err)
	}
	if err := f.poll(id, asked.DeviceCode, "other"); !errors.Is(err, app.ErrInvalidClientAssertion) {
		t.Errorf("another key: %v", err)
	}
	if err := f.poll(f.create(t, owner, "在庫").ID().String(), asked.DeviceCode, "first"); !errors.Is(err, domain.ErrRegistrationNotFound) {
		t.Errorf("another app: %v", err)
	}

	// Its owners and administrators read it, by the code in any case and with or without the hyphen.
	lower := strings.ToLower(strings.ReplaceAll(code, "-", ""))
	var denial *audit.Denial
	stranger := principaltest.User(22, false)
	if _, err := f.registration(stranger, lower); !errors.Is(err, app.ErrNotAllowedReadRegistration) ||
		!errors.As(err, &denial) || denial.Action != "apps:read_registration" || denial.Target.ID != id {
		t.Errorf("stranger reads: %v", err)
	}
	if read, err := f.registration(owner, lower); err != nil || read.Status != domain.RegistrationStarted {
		t.Errorf("owner reads: %+v %v", read, err)
	}

	// An administrator decides nothing until an owner requests it, and only an owner does.
	if _, err := f.approveApp(approvalAdmin, code); !errors.Is(err, domain.ErrRegistrationNotRequested) {
		t.Errorf("before the request: %v", err)
	}
	if got, err := f.approvalRequests(approvalAdmin); err != nil || got != "" {
		t.Errorf("listed before the request: %q %v", got, err)
	}
	if err := f.requestApproval(approvalAdmin, code); !errors.Is(err, app.ErrNotAllowedRequestApproval) ||
		!errors.As(err, &denial) || denial.Action != "apps:request_approval" || denial.Target.ID != id {
		t.Errorf("administrator requests: %v", err)
	}
	if err := f.requestApproval(owner, lower); err != nil {
		t.Fatal(err)
	}
	if got, err := f.approvalRequests(approvalAdmin); err != nil || got != "経費 "+code {
		t.Errorf("listed: %q %v", got, err)
	}
	if _, err := f.approvalRequests(owner); !errors.Is(err, app.ErrNotAllowedReadRegistration) {
		t.Errorf("owner lists: %v", err)
	}
	if _, err := f.approveApp(owner, code); !errors.Is(err, app.ErrNotAllowedApproveApp) {
		t.Errorf("owner approves: %v", err)
	}
	if _, err := f.registration(approvalAdmin, "BBBB-BBBB"); !errors.Is(err, domain.ErrRegistrationNotFound) {
		t.Errorf("unknown code: %v", err)
	}
	read, err := f.registration(approvalAdmin, lower)
	if err != nil || read.Status != domain.RegistrationRequested || read.Key != keyNamed("first") || read.From != "192.0.2.1" ||
		read.Repository.String() != repository || read.RequestedBy.Int64() != 21 || !read.ExpiresAt.Equal(read.RequestedAt.Add(domain.ApprovalRequestLifetime)) {
		t.Fatalf("read = %+v %v", read, err)
	}

	f.now = f.now.Add(10 * time.Second)
	approved, err := f.approveApp(approvalAdmin, code)
	if err != nil || approved.Approval() == nil || approved.Approval().Key != keyNamed("first") || approved.Approval().ApprovedBy.Int64() != 1 ||
		approved.Approval().Repository.String() != repository {
		t.Fatalf("approved = %+v %v", approved, err)
	}
	if _, err := f.approveApp(approvalAdmin, code); !errors.Is(err, domain.ErrRegistrationDecided) {
		t.Errorf("again: %v", err)
	}
	if err := f.poll(id, asked.DeviceCode, "first"); err != nil {
		t.Errorf("approved: %v", err)
	}
	if got, _ := f.get(owner, id); got.Approval() == nil || got.Approval().Key != keyNamed("first") || got.Approval().Repository.String() != repository {
		t.Errorf("stored = %+v", got.Approval())
	}

	// A new key replaces the old one once approved; a rejected request leaves the approval as it is.
	f.now = f.now.Add(time.Minute)
	third, err := f.registerKey(id, "third")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.requestApproval(owner, third.UserCode.String()); err != nil {
		t.Fatal(err)
	}
	if err := f.rejectRegistration(approvalAdmin, third.UserCode.String()); err != nil {
		t.Fatal(err)
	}
	if err := f.poll(id, third.DeviceCode, "third"); !errors.Is(err, app.ErrRegistrationRejected) {
		t.Errorf("rejected: %v", err)
	}
	second, err := f.registerKey(id, "second")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.requestApproval(owner, second.UserCode.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := f.approveApp(approvalAdmin, second.UserCode.String()); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.get(owner, id); got.Approval().Key != keyNamed("second") {
		t.Errorf("replaced = %+v", got.Approval())
	}

	// A request past its lifetime is not decided.
	late, err := f.registerKey(id, "late")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.requestApproval(owner, late.UserCode.String()); err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(domain.ApprovalRequestLifetime)
	if got, err := f.approvalRequests(approvalAdmin); err != nil || got != "" {
		t.Errorf("late list: %q %v", got, err)
	}
	if _, err := f.approveApp(approvalAdmin, late.UserCode.String()); !errors.Is(err, domain.ErrRegistrationExpired) {
		t.Errorf("late approve: %v", err)
	}
	if err := f.poll(id, late.DeviceCode, "late"); !errors.Is(err, domain.ErrRegistrationExpired) {
		t.Errorf("late poll: %v", err)
	}

	if err := f.withdraw(owner, id); !errors.Is(err, app.ErrNotAllowedApproveApp) {
		t.Errorf("owner withdraws: %v", err)
	}
	if err := f.withdraw(approvalAdmin, id); err != nil {
		t.Fatal(err)
	}
	if err := f.withdraw(approvalAdmin, id); !errors.Is(err, domain.ErrNotApproved) {
		t.Errorf("withdraw again: %v", err)
	}
	if got, _ := f.get(owner, id); got.Approval() != nil {
		t.Errorf("withdrawn = %+v", got.Approval())
	}

	want := "apps:request_approval success thumbprint-first 192.0.2.1 <nil>," +
		"apps:approve success thumbprint-first 192.0.2.1 <nil>," +
		"apps:request_approval success thumbprint-third 192.0.2.1 <nil>," +
		"apps:reject_registration success thumbprint-third 192.0.2.1 <nil>," +
		"apps:request_approval success thumbprint-second 192.0.2.1 <nil>," +
		"apps:approve success thumbprint-second 192.0.2.1 thumbprint-first," +
		"apps:request_approval success thumbprint-late 192.0.2.1 <nil>," +
		"apps:withdraw_approval success thumbprint-second <nil> <nil>"
	if got := f.recordedApproval(); got != want {
		t.Errorf("audit = %s\nwant %s", got, want)
	}
}

// An app has at most domain.MaxWaitingRegistrations registrations waiting for an owner; expired ones make room.
func TestWaitingRegistrationsAreBounded(t *testing.T) {
	f := newApps(t)
	id := f.create(t, principaltest.User(21, false), "経費").ID().String()
	for i := range domain.MaxWaitingRegistrations {
		if _, err := f.registerKey(id, fmt.Sprint("key", i)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.registerKey(id, "more"); !errors.Is(err, domain.ErrTooManyRegistrations) {
		t.Errorf("more: %v", err)
	}
	f.now = f.now.Add(domain.RegistrationLifetime)
	if _, err := f.registerKey(id, "more"); err != nil {
		t.Errorf("after expiry: %v", err)
	}
	if _, err := f.registerKey("app-unknown1", "x"); !errors.Is(err, domain.ErrAppNotFound) {
		t.Errorf("unknown app: %v", err)
	}
	if _, err := f.registerKey("bad id", "x"); !errors.Is(err, domain.ErrAppNotFound) {
		t.Errorf("bad id: %v", err)
	}
}
