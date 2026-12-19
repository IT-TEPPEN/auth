//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
)

// signedUpUser signs up and registers a profile, so that the user appears in lists and can sign in.
func signedUpUser(t *testing.T, f fixture, email, employeeNum string) int64 {
	t.Helper()
	ctx := context.Background()
	a, err := f.svc.SignUp(ctx, email, "right-password")
	if err != nil {
		t.Fatal(err)
	}
	last, first := "山田", "太郎"
	in := app.ProfileInput{EmployeeNum: &employeeNum, LastName: &last, FirstName: &first}
	if _, err := f.svc.RegisterProfile(ctx, principaltest.User(a.ID().Int64(), false), in); err != nil {
		t.Fatal(err)
	}
	return a.ID().Int64()
}

func listedIDs(t *testing.T, f fixture, q app.ListUsersInput) []int64 {
	t.Helper()
	users, err := f.svc.Users(context.Background(), q)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, u := range users {
		ids = append(ids, u.Account.ID().Int64())
	}
	return ids
}

func TestDeactivateAndReactivate(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	adminID := signedUpUser(t, f, "admin@example.com", "A001")
	admin := principaltest.User(adminID, true)
	userID := signedUpUser(t, f, "user@example.com", "A002")
	f.audit.events = nil

	u, err := f.svc.SetActive(ctx, admin, userID, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if u.Account.Status() != domain.StatusDeactivated {
		t.Errorf("status = %s", u.Account.Status())
	}
	if !slices.Equal(f.sessions.accounts, []int64{userID}) {
		t.Errorf("取り消したセッションの持ち主 = %v", f.sessions.accounts)
	}

	// A deactivated user cannot sign in, and the answer is the same as for a wrong password.
	if _, err := f.svc.SignIn(ctx, "user@example.com", "right-password", app.Origin{}); !errors.Is(err, app.ErrSignInFailed) {
		t.Errorf("無効でのサインイン: err = %v", err)
	}

	// Lists show active users only unless asked; the detail shows the status.
	if got := listedIDs(t, f, app.ListUsersInput{}); !slices.Equal(got, []int64{adminID}) {
		t.Errorf("一覧 = %v", got)
	}
	if got := listedIDs(t, f, app.ListUsersInput{Status: "deactivated"}); !slices.Equal(got, []int64{userID}) {
		t.Errorf("無効の一覧 = %v", got)
	}
	if _, err := f.svc.Users(ctx, app.ListUsersInput{Status: "removed"}); !errors.Is(err, app.ErrInvalidAccountStatus) {
		t.Errorf("知らない状態: err = %v", err)
	}
	if got, err := f.svc.User(ctx, userID); err != nil || got.Account.Status() != domain.StatusDeactivated {
		t.Errorf("詳細: %v, %v", got.Account, err)
	}

	// Repeating changes nothing: no second revocation, no second record.
	if _, err := f.svc.SetActive(ctx, admin, userID, false, false); err != nil {
		t.Fatal(err)
	}
	if len(f.sessions.accounts) != 1 {
		t.Errorf("繰り返しでもセッションを取り消しました: %v", f.sessions.accounts)
	}

	if _, err := f.svc.SetActive(ctx, admin, userID, true, false); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.SignIn(ctx, "user@example.com", "right-password", app.Origin{}); err != nil {
		t.Errorf("有効に戻したあとのサインイン: err = %v", err)
	}
	if got := listedIDs(t, f, app.ListUsersInput{}); !slices.Equal(got, []int64{adminID, userID}) {
		t.Errorf("戻したあとの一覧 = %v", got)
	}

	admin1, user := fmt.Sprint(adminID), fmt.Sprint(userID)
	want := []string{
		"user/" + admin1 + " users:deactivate users/" + user + " success",
		"anonymous auth:sign_in users/" + user + " failure account_deactivated",
		"user/" + admin1 + " users:reactivate users/" + user + " success",
		"user/" + user + " auth:sign_in users/" + user + " success",
	}
	if got := f.audit.summary(); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("audit log:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	d := f.audit.events[0].Details
	if fmt.Sprint(d["before"], d["after"], d["revoked_sessions"]) != "map[status:active] map[status:deactivated] 2" {
		t.Errorf("details = %v", d)
	}
}

func TestSetActiveIsRefused(t *testing.T) {
	ctx := context.Background()
	f := newFixtureWithAdmin(t, "Root@example.com")
	if _, err := f.svc.EnsureAdmin(ctx, "root@example.com", "root-password"); err != nil {
		t.Fatal(err)
	}
	root, err := f.accounts.FindByEmail(ctx, "root@example.com")
	if err != nil {
		t.Fatal(err)
	}
	adminID := signedUpUser(t, f, "admin@example.com", "A001")
	admin := principaltest.User(adminID, true)
	userID := signedUpUser(t, f, "user@example.com", "A002")

	for name, c := range map[string]struct {
		actor principal.Principal
		id    int64
		want  error
	}{
		"管理者でない":    {principaltest.User(userID, false), adminID, app.ErrNotAllowedSetActive},
		"自分":        {admin, adminID, app.ErrCantSetOwnActive},
		"起動時の管理者":   {admin, root.ID().Int64(), app.ErrCantDeactivateAdmin},
		"ユーザー情報がない": {admin, 9999, app.ErrUserNotFound},
	} {
		if _, err := f.svc.SetActive(ctx, c.actor, c.id, false, false); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	if len(f.sessions.accounts) != 0 {
		t.Errorf("断ったのにセッションを取り消しました: %v", f.sessions.accounts)
	}
}

// Deactivation and the revocation of sessions succeed or fail together.
func TestDeactivateRollsBackWhenRevocationFails(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	adminID := signedUpUser(t, f, "admin@example.com", "A001")
	userID := signedUpUser(t, f, "user@example.com", "A002")
	f.audit.events = nil
	f.sessions.err = errors.New("session store is down")

	if _, err := f.svc.SetActive(ctx, principaltest.User(adminID, true), userID, false, false); !errors.Is(err, f.sessions.err) {
		t.Fatalf("err = %v", err)
	}
	u, err := f.svc.User(ctx, userID)
	if err != nil || u.Account.Status() != domain.StatusActive {
		t.Errorf("取り消せなかったのに無効になりました: %v, %v", u.Account, err)
	}
	if len(f.audit.events) != 0 {
		t.Errorf("audit log: %v", f.audit.summary())
	}
}

func TestDeactivatedUserCannotResetPassword(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	adminID := signedUpUser(t, f, "admin@example.com", "A001")
	admin := principaltest.User(adminID, true)
	userID := signedUpUser(t, f, "user@example.com", "A002")

	// A link sent before the deactivation stops working.
	if err := f.svc.SendPasswordResetLink(ctx, "user@example.com"); err != nil {
		t.Fatal(err)
	}
	code := f.mail.linkCode(t)
	next, _, err := f.svc.ExchangeResetCode(ctx, code)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.SendPasswordResetLink(ctx, "user@example.com"); err != nil {
		t.Fatal(err)
	}
	unused := f.mail.linkCode(t)

	if _, err := f.svc.SetActive(ctx, admin, userID, false, false); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.ResetPassword(ctx, next, "brand-new-password"); !errors.Is(err, app.ErrPasswordTokenNotFound) {
		t.Errorf("再設定: err = %v", err)
	}
	if _, _, err := f.svc.ExchangeResetCode(ctx, unused); !errors.Is(err, app.ErrPasswordTokenNotFound) {
		t.Errorf("リンク: err = %v", err)
	}

	// Asking again answers as for an active account but sends nothing.
	sent := len(f.mail.messages)
	if err := f.svc.SendPasswordResetLink(ctx, "user@example.com"); err != nil {
		t.Errorf("err = %v", err)
	}
	if len(f.mail.messages) != sent {
		t.Errorf("無効のアカウントにメールを送りました: %s", f.mail.subjects())
	}
	last := f.audit.events[len(f.audit.events)-1]
	if got, want := f.audit.summary()[len(f.audit.events)-1], "anonymous users:request_password_reset users/"+fmt.Sprint(userID)+" failure account_deactivated"; got != want {
		t.Errorf("audit log = %q, want %q", got, want)
	}
	if fmt.Sprint(last.Details) != "map[email:user@example.com]" {
		t.Errorf("details = %v", last.Details)
	}
}

// Deactivating the only active manager of system users is refused, naming them, unless forced (ADR-013 6).
func TestDeactivatingTheOnlyManagerOfSystemUsers(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	adminID := signedUpUser(t, f, "admin@example.com", "A001")
	admin := principaltest.User(adminID, true)
	userID := signedUpUser(t, f, "user@example.com", "A002")
	running := app.SystemUserRef{ID: "sysuser-running", Name: "batch", Active: true}
	// Already stopped: nothing to do, so it does not block the deactivation.
	stopped := app.SystemUserRef{ID: "sysuser-stopped", Name: "old", Active: false}
	f.systems.solely[userID] = []app.SystemUserRef{running, stopped}
	f.audit.events = nil

	_, err := f.svc.SetActive(ctx, admin, userID, false, false)
	var unmanaged *app.LeavesUnmanagedError
	if !errors.As(err, &unmanaged) || !errors.Is(err, app.ErrLeavesSystemUsersUnmanaged) ||
		!slices.Equal(unmanaged.SystemUsers, []app.SystemUserRef{running}) {
		t.Fatalf("err = %v", err)
	}
	if u, _ := f.svc.User(ctx, userID); u.Account.Status() != domain.StatusActive {
		t.Errorf("断ったのに無効になりました")
	}
	if len(f.sessions.accounts) != 0 || len(f.audit.events) != 0 {
		t.Errorf("sessions %v, audit %v", f.sessions.accounts, f.audit.summary())
	}

	u, err := f.svc.SetActive(ctx, admin, userID, false, true)
	if err != nil || u.Account.Status() != domain.StatusDeactivated {
		t.Fatalf("強制: %v, %v", u.Account, err)
	}
	if !slices.Equal(f.systems.deactivated, []string{"sysuser-running"}) {
		t.Errorf("止めたシステムユーザー = %v", f.systems.deactivated)
	}
	if got := fmt.Sprint(f.audit.events[0].Details["deactivated_system_users"]); got != "[sysuser-running]" {
		t.Errorf("details = %v", f.audit.events[0].Details)
	}
}

// The user and its system users are deactivated together or not at all.
func TestForcedDeactivationRollsBackWhenASystemUserFails(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	adminID := signedUpUser(t, f, "admin@example.com", "A001")
	userID := signedUpUser(t, f, "user@example.com", "A002")
	f.systems.solely[userID] = []app.SystemUserRef{{ID: "sysuser-running", Name: "batch", Active: true}}
	f.systems.err = errors.New("system user store is down")

	if _, err := f.svc.SetActive(ctx, principaltest.User(adminID, true), userID, false, true); !errors.Is(err, f.systems.err) {
		t.Fatalf("err = %v", err)
	}
	if u, _ := f.svc.User(ctx, userID); u.Account.Status() != domain.StatusActive {
		t.Errorf("システムユーザーを止められなかったのに無効になりました")
	}
}

// Groups the user alone manages are named in the same refusal as the system users (ADR-022 §3).
// Forced, the groups stay as they are: the user stays their member and manager, not counted while
// deactivated.
func TestDeactivatingTheOnlyManagerOfGroups(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	adminID := signedUpUser(t, f, "admin@example.com", "A001")
	admin := principaltest.User(adminID, true)
	userID := signedUpUser(t, f, "user@example.com", "A002")
	running := app.SystemUserRef{ID: "sysuser-running", Name: "batch", Active: true}
	group := app.GroupRef{ID: "group-sales001", Name: "営業部"}
	f.groups.solely[userID] = []app.GroupRef{group}

	_, err := f.svc.SetActive(ctx, admin, userID, false, false)
	var unmanaged *app.LeavesUnmanagedError
	if !errors.As(err, &unmanaged) || !errors.Is(err, app.ErrLeavesGroupsUnmanaged) || errors.Is(err, app.ErrLeavesSystemUsersUnmanaged) ||
		!slices.Equal(unmanaged.Groups, []app.GroupRef{group}) {
		t.Fatalf("groups only: err = %v", err)
	}

	f.systems.solely[userID] = []app.SystemUserRef{running}
	_, err = f.svc.SetActive(ctx, admin, userID, false, false)
	if !errors.As(err, &unmanaged) || !errors.Is(err, app.ErrLeavesSystemUsersUnmanaged) ||
		!slices.Equal(unmanaged.SystemUsers, []app.SystemUserRef{running}) || !slices.Equal(unmanaged.Groups, []app.GroupRef{group}) {
		t.Fatalf("both: err = %v", err)
	}
	if u, _ := f.svc.User(ctx, userID); u.Account.Status() != domain.StatusActive || len(f.groups.unmanaged) != 0 {
		t.Errorf("断ったのに無効になりました")
	}

	u, err := f.svc.SetActive(ctx, admin, userID, false, true)
	if err != nil || u.Account.Status() != domain.StatusDeactivated {
		t.Fatalf("強制: %v, %v", u.Account, err)
	}
	if !slices.Equal(f.systems.deactivated, []string{"sysuser-running"}) || len(f.groups.removed) != 0 ||
		!slices.Equal(f.groups.unmanaged, []string{group.ID}) {
		t.Errorf("system users %v, groups left %v, groups without a manager %v", f.systems.deactivated, f.groups.removed, f.groups.unmanaged)
	}
}
