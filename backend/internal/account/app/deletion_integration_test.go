//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
)

// Deleting keeps the record and the ID, and frees the email and the employee number (ADR-013 3).
func TestDeleteUser(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	adminID := signedUpUser(t, f, "admin@example.com", "A001")
	admin := principaltest.User(adminID, true)
	userID := signedUpUser(t, f, "user@example.com", "A002")
	if _, err := f.svc.SetAdmin(ctx, admin, userID, true); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.SendPasswordResetLink(ctx, "user@example.com"); err != nil {
		t.Fatal(err)
	}
	f.audit.events = nil

	u, err := f.svc.Delete(ctx, admin, userID, false)
	if err != nil {
		t.Fatal(err)
	}
	if u.Account.Status() != domain.StatusDeleted || u.Account.IsAdmin() || u.Account.Email().String() != "user@example.com" {
		t.Errorf("deleted user = %+v", u.Account)
	}
	if !slices.Equal(f.sessions.accounts, []int64{userID}) || !slices.Equal(f.systems.unmanaged, []int64{userID}) ||
		!slices.Equal(f.groups.removed, []int64{userID}) {
		t.Errorf("sessions %v, system user managers %v, groups %v", f.sessions.accounts, f.systems.unmanaged, f.groups.removed)
	}
	if n := f.count(t, "password_tokens"); n != 0 {
		t.Errorf("password links left: %d", n)
	}
	if got := f.audit.summary(); len(got) != 1 || got[0] != fmt.Sprintf("user/%d users:delete users/%d success", adminID, userID) {
		t.Errorf("audit log = %q", got)
	}
	if got := fmt.Sprint(f.audit.events[0].Details); got != "map[after:map[status:deleted] before:map[status:active] revoked_sessions:2]" {
		t.Errorf("details = %s", got)
	}

	// It cannot sign in, and lists leave it out unless asked; the detail stays.
	if _, err := f.svc.SignIn(ctx, "user@example.com", "right-password", app.Origin{}); !errors.Is(err, app.ErrSignInFailed) {
		t.Errorf("sign-in: %v", err)
	}
	if got := listedIDs(t, f, app.ListUsersInput{}); !slices.Equal(got, []int64{adminID}) {
		t.Errorf("list = %v", got)
	}
	if got := listedIDs(t, f, app.ListUsersInput{Status: "deleted"}); !slices.Equal(got, []int64{userID}) {
		t.Errorf("deleted list = %v", got)
	}
	if got, err := f.svc.User(ctx, userID); err != nil || got.Account.Status() != domain.StatusDeleted {
		t.Errorf("detail: %v", err)
	}

	// Deleting again changes nothing; other changes are refused.
	recorded := len(f.audit.events)
	if _, err := f.svc.Delete(ctx, admin, userID, false); err != nil || len(f.audit.events) != recorded {
		t.Errorf("twice: %v, %q", err, f.audit.summary())
	}
	if _, err := f.svc.SetActive(ctx, admin, userID, true, false); !errors.Is(err, app.ErrUserDeleted) {
		t.Errorf("reactivate: %v", err)
	}
	if _, err := f.svc.SetAdmin(ctx, admin, userID, true); !errors.Is(err, app.ErrUserDeleted) {
		t.Errorf("admin: %v", err)
	}

	// The same person can be created again, with a new ID.
	again := signedUpUser(t, f, "USER@example.com", "A002")
	if again == userID {
		t.Error("the ID was reused")
	}
	if _, err := f.svc.SignIn(ctx, "user@example.com", "right-password", app.Origin{}); err != nil {
		t.Errorf("the new account signs in: %v", err)
	}
}

func TestDeleteIsRefused(t *testing.T) {
	ctx := context.Background()
	f := newFixtureWithAdmin(t, "admin@example.com")
	adminID := signedUpUser(t, f, "admin@example.com", "A001")
	admin := principaltest.User(adminID, true)
	otherAdminID := signedUpUser(t, f, "other@example.com", "A002")
	userID := signedUpUser(t, f, "user@example.com", "A003")

	for name, c := range map[string]struct {
		actor principal.Principal
		id    int64
		want  error
	}{
		"not an admin":      {principaltest.User(userID, false), otherAdminID, app.ErrNotAllowedDelete},
		"self":              {admin, adminID, app.ErrCantDeleteSelf},
		"the startup admin": {principaltest.User(otherAdminID, true), adminID, app.ErrCantDeleteAdmin},
		"unknown":           {admin, 999, app.ErrUserNotFound},
	} {
		if _, err := f.svc.Delete(ctx, c.actor, c.id, false); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// Deleting the only active manager of system users is refused unless forced, which deletes them too
// (ADR-013 6). Unlike deactivating, stopped system users count: they would stay unmanaged for good.
func TestDeletingTheOnlyManagerOfSystemUsers(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	adminID := signedUpUser(t, f, "admin@example.com", "A001")
	admin := principaltest.User(adminID, true)
	userID := signedUpUser(t, f, "user@example.com", "A002")
	refs := []app.SystemUserRef{{ID: "sysuser-running", Name: "batch", Active: true}, {ID: "sysuser-stopped", Name: "old"}}
	f.systems.solely[userID] = refs
	f.audit.events = nil

	_, err := f.svc.Delete(ctx, admin, userID, false)
	var unmanaged *app.LeavesUnmanagedError
	if !errors.As(err, &unmanaged) || !slices.Equal(unmanaged.SystemUsers, refs) {
		t.Fatalf("err = %v", err)
	}
	if u, _ := f.svc.User(ctx, userID); u.Account.Status() != domain.StatusActive || len(f.audit.events) != 0 {
		t.Errorf("断ったのに変わりました: %s %q", u.Account.Status(), f.audit.summary())
	}

	if _, err := f.svc.Delete(ctx, admin, userID, true); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.systems.deleted, []string{"sysuser-running", "sysuser-stopped"}) {
		t.Errorf("deleted system users = %v", f.systems.deleted)
	}
	if got := fmt.Sprint(f.audit.events[0].Details["deleted_system_users"]); got != "[sysuser-running sysuser-stopped]" {
		t.Errorf("details = %v", f.audit.events[0].Details)
	}
}

func TestDeleteRollsBackWhenASystemUserFails(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	adminID := signedUpUser(t, f, "admin@example.com", "A001")
	userID := signedUpUser(t, f, "user@example.com", "A002")
	f.systems.solely[userID] = []app.SystemUserRef{{ID: "sysuser-running", Name: "batch", Active: true}}
	f.systems.err = errors.New("system user store is down")

	if _, err := f.svc.Delete(ctx, principaltest.User(adminID, true), userID, true); !errors.Is(err, f.systems.err) {
		t.Fatalf("err = %v", err)
	}
	if u, _ := f.svc.User(ctx, userID); u.Account.Status() != domain.StatusActive {
		t.Errorf("システムユーザーを消せなかったのに削除されました")
	}
}

// Deleting the only manager of groups is refused with them named; forced, the user leaves every group
// and the groups stay for an admin to give them a manager (ADR-022 §3).
func TestDeletingTheOnlyManagerOfGroups(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	adminID := signedUpUser(t, f, "admin@example.com", "A001")
	admin := principaltest.User(adminID, true)
	userID := signedUpUser(t, f, "user@example.com", "A002")
	group := app.GroupRef{ID: "group-sales001", Name: "営業部"}
	f.groups.solely[userID] = []app.GroupRef{group}

	_, err := f.svc.Delete(ctx, admin, userID, false)
	var unmanaged *app.LeavesUnmanagedError
	if !errors.As(err, &unmanaged) || !errors.Is(err, app.ErrLeavesGroupsUnmanaged) || !slices.Equal(unmanaged.Groups, []app.GroupRef{group}) {
		t.Fatalf("err = %v", err)
	}
	if u, _ := f.svc.User(ctx, userID); u.Account.Status() != domain.StatusActive || len(f.groups.removed) != 0 || len(f.groups.unmanaged) != 0 {
		t.Errorf("断ったのに変わりました: %s, groups left %v", u.Account.Status(), f.groups.removed)
	}

	if _, err := f.svc.Delete(ctx, admin, userID, true); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.groups.removed, []int64{userID}) || !slices.Equal(f.groups.unmanaged, []string{group.ID}) {
		t.Errorf("groups left = %v, groups without a manager %v", f.groups.removed, f.groups.unmanaged)
	}
}
