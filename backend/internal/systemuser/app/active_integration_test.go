//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/systemuser/app"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// The account context stops, or deletes, a system user left without a manager, whatever its version
// (ADR-013 6), recorded as done by the admin.
func TestUnmanagedSystemUsersAreStoppedOrDeleted(t *testing.T) {
	ctx := context.Background()
	usecases, _, log := newUsecasesAndLog(t)
	id := create(t, usecases, "batch").ID().String()
	stop := app.DeactivateUnmanagedSystemUserInternalInput{ActorID: admin.AccountID(), SystemUserID: id}
	remove := app.DeleteUnmanagedSystemUserInternalInput{ActorID: admin.AccountID(), SystemUserID: id}
	before := len(log.Events())

	for range 2 { // the second changes nothing
		if err := usecases.DeactivateUnmanagedSystemUserInternalUsecase.Run(ctx, stop); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := usecases.GetSystemUserUsecase.Run(ctx, app.GetSystemUserInput{Actor: admin, SystemUserID: id}); err != nil || got.SystemUser.IsActive() {
		t.Errorf("stored: %v", err)
	}
	if err := usecases.DeleteUnmanagedSystemUserInternalUsecase.Run(ctx, remove); err != nil {
		t.Fatal(err)
	}
	if err := usecases.DeactivateUnmanagedSystemUserInternalUsecase.Run(ctx, stop); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("stop a deleted one: %v", err)
	}
	if err := usecases.DeleteUnmanagedSystemUserInternalUsecase.Run(ctx, remove); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("delete a deleted one: %v", err)
	}

	var got []string
	for _, e := range log.Events()[before:] {
		got = append(got, fmt.Sprintf("user/%s %s", e.Actor.ID, e.Action))
	}
	if !slices.Equal(got, []string{"user/9 system_users:deactivate", "user/9 system_users:delete"}) {
		t.Errorf("audit log = %q", got)
	}
}

func names(users []*domain.SystemUser) []string {
	var out []string
	for _, u := range users {
		out = append(out, u.Name().String())
	}
	return out
}

// SolelyManaged finds the system users that would have no active manager without the account (ADR-013 6).
func TestSolelyManaged(t *testing.T) {
	ctx := context.Background()
	usecases, c, _, accountStatus, _ := newUsecasesWithAccounts(t)
	later := func(name string) *domain.SystemUser {
		c.Add(time.Second)
		return create(t, usecases, name)
	}
	later("alone")
	shared := later("shared")
	withInactive := later("with-inactive")
	stopped := later("stopped")
	deleted := later("deleted")
	if _, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: owner, SystemUserID: shared.ID().String(), AccountID: other.AccountID()}); err != nil {
		t.Fatal(err)
	}
	// 9 is active now and deactivated below: a manager whose account is not active does not count.
	if _, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: owner, SystemUserID: withInactive.ID().String(), AccountID: 9}); err != nil {
		t.Fatal(err)
	}
	accountStatus.deactivate(9)
	if err := usecases.DeactivateUnmanagedSystemUserInternalUsecase.Run(ctx, app.DeactivateUnmanagedSystemUserInternalInput{ActorID: admin.AccountID(), SystemUserID: stopped.ID().String()}); err != nil {
		t.Fatal(err)
	}
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: deleted.ID().String()}); err != nil {
		t.Fatal(err)
	}

	listed, err := usecases.ListSolelyManagedSystemUsersInternalUsecase.Run(ctx, app.ListSolelyManagedSystemUsersInternalInput{AccountID: owner.AccountID()})
	if err != nil {
		t.Fatal(err)
	}
	solely := names(listed.SystemUsers)
	if !slices.Equal(solely, []string{"alone", "with-inactive", "stopped"}) {
		t.Errorf("solely managed by 7 = %v", solely)
	}
	if listed, err := usecases.ListSolelyManagedSystemUsersInternalUsecase.Run(ctx, app.ListSolelyManagedSystemUsersInternalInput{AccountID: other.AccountID()}); err != nil || len(listed.SystemUsers) != 0 {
		t.Errorf("solely managed by 8 = %v, %v", names(listed.SystemUsers), err)
	}
	// The account's own state does not matter: it may be changing in the same transaction.
	accountStatus.deactivate(7)
	if listed, err := usecases.ListSolelyManagedSystemUsersInternalUsecase.Run(ctx, app.ListSolelyManagedSystemUsersInternalInput{AccountID: owner.AccountID()}); err != nil || len(listed.SystemUsers) != 3 {
		t.Errorf("after 7 is deactivated = %v, %v", names(listed.SystemUsers), err)
	}
}

func TestRemoveManagerEverywhere(t *testing.T) {
	ctx := context.Background()
	usecases, _, log := newUsecasesAndLog(t)
	shared := create(t, usecases, "shared").ID().String()
	deleted := create(t, usecases, "deleted").ID().String()
	create(t, usecases, "not-managed-by-8")
	for _, id := range []string{shared, deleted} {
		if _, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: owner, SystemUserID: id, AccountID: other.AccountID()}); err != nil {
			t.Fatal(err)
		}
	}
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: deleted}); err != nil {
		t.Fatal(err)
	}
	before := len(log.Events())

	removed, err := usecases.RemoveManagerFromAllSystemUsersInternalUsecase.Run(ctx, app.RemoveManagerFromAllSystemUsersInternalInput{ActorID: admin.AccountID(), AccountID: other.AccountID()})
	if err != nil || !slices.Equal(removed.SystemUserIDs, []string{shared}) {
		t.Fatalf("removed from %v: %v", removed.SystemUserIDs, err)
	}
	if got, _ := usecases.GetSystemUserUsecase.Run(ctx, app.GetSystemUserInput{Actor: admin, SystemUserID: shared}); !slices.Equal(managerIDs(got.SystemUser), []int64{7}) {
		t.Errorf("managers of shared = %v", managerIDs(got.SystemUser))
	}
	// A deleted system user keeps its managers as a record.
	if got, _ := usecases.GetSystemUserUsecase.Run(ctx, app.GetSystemUserInput{Actor: admin, SystemUserID: deleted}); !slices.Equal(managerIDs(got.SystemUser), []int64{7, 8}) {
		t.Errorf("managers of deleted = %v", managerIDs(got.SystemUser))
	}
	if added := log.Events()[before:]; len(added) != 1 || added[0].Action != "system_users:remove_manager" {
		t.Errorf("audit = %v", added)
	}
}
