//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

func managerIDs(u *domain.SystemUser) []int64 {
	var out []int64
	for _, m := range u.Managers() {
		out = append(out, m.Int64())
	}
	return out
}

// A manager other than the owner may change the system user (ADR-013).
func TestManagersMayChange(t *testing.T) {
	ctx := context.Background()
	service, _ := newService(t)
	id := create(t, service, "batch").ID().String()

	if _, err := service.Rename(ctx, other, id, "x"); !errors.Is(err, app.ErrNotAllowedUpdate) {
		t.Fatalf("before becoming a manager: %v", err)
	}
	d, err := service.AddManager(ctx, owner, id, other.AccountID())
	if err != nil {
		t.Fatal(err)
	}
	if got := managerIDs(d.SystemUser); !slices.Equal(got, []int64{7, 8}) {
		t.Errorf("managers = %v", got)
	}
	if _, err := service.Rename(ctx, other, id, "renamed"); err != nil {
		t.Errorf("a manager renames: %v", err)
	}

	// The owner removes themselves; owner_id stays and the owner can no longer change it.
	d, err = service.RemoveManager(ctx, owner, id, owner.AccountID())
	if err != nil {
		t.Fatal(err)
	}
	if got := managerIDs(d.SystemUser); !slices.Equal(got, []int64{8}) || d.SystemUser.Owner().Int64() != 7 {
		t.Errorf("after the owner leaves: managers %v, owner %v", got, d.SystemUser.Owner())
	}
	if _, err := service.Rename(ctx, owner, id, "again"); !errors.Is(err, app.ErrNotAllowedUpdate) {
		t.Errorf("the former manager renames: %v", err)
	}

	// Read back from the database.
	got, err := service.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if ids := managerIDs(got.SystemUser); !slices.Equal(ids, []int64{8}) {
		t.Errorf("stored managers = %v", ids)
	}
}

func TestManagerChangesAreRefused(t *testing.T) {
	ctx := context.Background()
	service, _ := newService(t)
	id := create(t, service, "batch").ID().String()

	cases := []struct {
		name string
		do   func() error
		want error
	}{
		{"not a manager adds", func() error { _, err := service.AddManager(ctx, other, id, other.AccountID()); return err }, app.ErrNotAllowedUpdate},
		{"unknown account", func() error { _, err := service.AddManager(ctx, owner, id, 99); return err }, app.ErrManagerNotFound},
		{"deactivated account", func() error { _, err := service.AddManager(ctx, owner, id, 10); return err }, app.ErrManagerNotFound},
		{"invalid account", func() error { _, err := service.AddManager(ctx, owner, id, 0); return err }, app.ErrManagerNotFound},
		{"last manager", func() error { _, err := service.RemoveManager(ctx, owner, id, owner.AccountID()); return err }, domain.ErrLastManager},
		{"not a manager is removed", func() error { _, err := service.RemoveManager(ctx, owner, id, other.AccountID()); return err }, domain.ErrNotManager},
		{"unknown system user", func() error {
			_, err := service.AddManager(ctx, admin, "sysuser-nothere", other.AccountID())
			return err
		}, app.ErrNotFound},
	}
	for _, c := range cases {
		if err := c.do(); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
	}
}

// Only deactivated managers would be left: no one could manage the system user (ADR-013).
func TestRemovingTheLastActiveManagerIsRefused(t *testing.T) {
	ctx := context.Background()
	service, _, _, accountStatus := newServiceWithAccounts(t)
	id := create(t, service, "batch").ID().String()
	if _, err := service.AddManager(ctx, owner, id, other.AccountID()); err != nil {
		t.Fatal(err)
	}
	accountStatus.deactivate(other.AccountID())

	if _, err := service.RemoveManager(ctx, owner, id, owner.AccountID()); !errors.Is(err, app.ErrNoActiveManagerLeft) {
		t.Errorf("removing the only active manager: %v", err)
	}
	// The deactivated manager may be removed: an active one stays.
	d, err := service.RemoveManager(ctx, owner, id, other.AccountID())
	if err != nil {
		t.Fatal(err)
	}
	if got := managerIDs(d.SystemUser); !slices.Equal(got, []int64{7}) {
		t.Errorf("managers = %v", got)
	}
}

func TestManagerChangesAreAudited(t *testing.T) {
	ctx := context.Background()
	service, _, log := newServiceAndLog(t)
	id := create(t, service, "batch").ID().String()

	if _, err := service.AddManager(ctx, owner, id, other.AccountID()); err != nil {
		t.Fatal(err)
	}
	if _, err := service.AddManager(ctx, owner, id, other.AccountID()); err != nil { // unchanged: not recorded
		t.Fatal(err)
	}
	if _, err := service.RemoveManager(ctx, admin, id, other.AccountID()); err != nil {
		t.Fatal(err)
	}

	// Refusals are recorded by the HTTP layer from the audit.Denial.
	_, err := service.AddManager(ctx, other, id, other.AccountID())
	d := new(audit.Denial)
	if !errors.As(err, &d) || d.Action != "system_users:add_manager" || d.Target.ID != id || d.Details["account_id"] != int64(8) {
		t.Errorf("denial = %+v (%v)", d, err)
	}

	want := fmt.Sprintf(`user/7 system_users:create system_users/%[1]s success
user/7 system_users:add_manager system_users/%[1]s success
user/9 system_users:remove_manager system_users/%[1]s success`, id)
	if got := log.Summary(); got != want {
		t.Errorf("audit log:\n%s\nwant:\n%s", got, want)
	}
	if got, want := log.Details(), "map[application_urls:[] name:batch]\nmap[account_id:8]\nmap[account_id:8]"; got != want {
		t.Errorf("details:\n%s\nwant:\n%s", got, want)
	}
}
