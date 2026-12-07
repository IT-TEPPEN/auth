//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/systemuser/app"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// A manager or an admin stops a system user and starts it again (ADR-013). Tokens are refused in the
// session context, which reads the state.
func TestSetActive(t *testing.T) {
	ctx := context.Background()
	svc, _, log := newServiceAndLog(t)
	id := create(t, svc, "batch").ID().String()

	if _, err := svc.SetActive(ctx, other, id, false); !errors.Is(err, app.ErrNotAllowedUpdate) {
		t.Errorf("not a manager: %v", err)
	}
	if d, err := svc.SetActive(ctx, owner, id, false); err != nil || d.SystemUser.IsActive() {
		t.Fatalf("deactivate: %v", err)
	}
	if _, err := svc.SetActive(ctx, owner, id, false); err != nil {
		t.Errorf("twice: %v", err)
	}
	if got, err := svc.Get(ctx, id); err != nil || got.SystemUser.IsActive() {
		t.Errorf("stored: %v", err)
	}
	if d, err := svc.SetActive(ctx, admin, id, true); err != nil || !d.SystemUser.IsActive() {
		t.Errorf("an admin reactivates: %v", err)
	}

	var got []string
	for _, e := range log.Events() {
		if e.Action == "system_users:deactivate" || e.Action == "system_users:reactivate" {
			got = append(got, fmt.Sprintf("user/%s %s %v", e.Actor.ID, e.Action, e.Details))
		}
	}
	if !slices.Equal(got, []string{
		"user/7 system_users:deactivate map[after:map[is_active:false] before:map[is_active:true]]",
		"user/9 system_users:reactivate map[after:map[is_active:true] before:map[is_active:false]]",
	}) {
		t.Errorf("audit log = %q", got)
	}

	if err := svc.Delete(ctx, owner, id); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetActive(ctx, owner, id, true); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("deleted: %v", err)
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
	svc, _, _, accounts := newServiceWithAccounts(t)
	create(t, svc, "alone")
	shared := create(t, svc, "shared")
	withInactive := create(t, svc, "with-inactive")
	stopped := create(t, svc, "stopped")
	deleted := create(t, svc, "deleted")
	if _, err := svc.AddManager(ctx, owner, shared.ID().String(), other.AccountID); err != nil {
		t.Fatal(err)
	}
	// 9 is active now and deactivated below: a manager whose account is not active does not count.
	if _, err := svc.AddManager(ctx, owner, withInactive.ID().String(), 9); err != nil {
		t.Fatal(err)
	}
	accounts.deactivate(9)
	if _, err := svc.SetActive(ctx, owner, stopped.ID().String(), false); err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, owner, deleted.ID().String()); err != nil {
		t.Fatal(err)
	}

	got, err := svc.SolelyManaged(ctx, owner.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	// Ordered by ID, which is random; compare as sets.
	solely := names(got)
	slices.Sort(solely)
	if !slices.Equal(solely, []string{"alone", "stopped", "with-inactive"}) {
		t.Errorf("solely managed by 7 = %v", solely)
	}
	if got, err := svc.SolelyManaged(ctx, other.AccountID); err != nil || len(got) != 0 {
		t.Errorf("solely managed by 8 = %v, %v", names(got), err)
	}
	// The account's own state does not matter: it may be changing in the same transaction.
	accounts.deactivate(7)
	if got, err := svc.SolelyManaged(ctx, owner.AccountID); err != nil || len(got) != 3 {
		t.Errorf("after 7 is deactivated = %v, %v", names(got), err)
	}
}
