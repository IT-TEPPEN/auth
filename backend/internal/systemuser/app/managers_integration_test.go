//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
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
	usecases, _ := newUsecases(t)
	id := create(t, usecases, "batch").ID().String()

	if _, err := usecases.RenameSystemUserUsecase.Run(ctx, app.RenameSystemUserInput{Actor: other, SystemUserID: id, Name: "x"}); !errors.Is(err, app.ErrNotAllowedUpdate) {
		t.Fatalf("before becoming a manager: %v", err)
	}
	added, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: owner, SystemUserID: id, AccountID: other.AccountID()})
	if err != nil {
		t.Fatal(err)
	}
	if got := managerIDs(added.SystemUser); !slices.Equal(got, []int64{7, 8}) {
		t.Errorf("managers = %v", got)
	}
	if _, err := usecases.RenameSystemUserUsecase.Run(ctx, app.RenameSystemUserInput{Actor: other, SystemUserID: id, Name: "renamed"}); err != nil {
		t.Errorf("a manager renames: %v", err)
	}

	// The owner removes themselves; owner_id stays and the owner can no longer change it.
	removed, err := usecases.RemoveManagerUsecase.Run(ctx, app.RemoveManagerInput{Actor: owner, SystemUserID: id, AccountID: owner.AccountID()})
	if err != nil {
		t.Fatal(err)
	}
	if got := managerIDs(removed.SystemUser); !slices.Equal(got, []int64{8}) || removed.SystemUser.Owner().Int64() != 7 {
		t.Errorf("after the owner leaves: managers %v, owner %v", got, removed.SystemUser.Owner())
	}
	if _, err := usecases.RenameSystemUserUsecase.Run(ctx, app.RenameSystemUserInput{Actor: owner, SystemUserID: id, Name: "again"}); !errors.Is(err, app.ErrNotAllowedUpdate) {
		t.Errorf("the former manager renames: %v", err)
	}

	// Read back from the database.
	got, err := usecases.GetSystemUserUsecase.Run(ctx, app.GetSystemUserInput{SystemUserID: id})
	if err != nil {
		t.Fatal(err)
	}
	if ids := managerIDs(got.SystemUser); !slices.Equal(ids, []int64{8}) {
		t.Errorf("stored managers = %v", ids)
	}
}

func TestManagerChangesAreRefused(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	id := create(t, usecases, "batch").ID().String()
	deleted := create(t, usecases, "deleted").ID().String()
	if err := usecases.DeleteSystemUserUsecase.Run(ctx, app.DeleteSystemUserInput{Actor: owner, SystemUserID: deleted}); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		do   func() error
		want error
	}{
		{"not a manager adds", func() error {
			_, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: other, SystemUserID: id, AccountID: other.AccountID()})
			return err
		}, app.ErrNotAllowedUpdate},
		{"unknown account", func() error {
			_, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: owner, SystemUserID: id, AccountID: 99})
			return err
		}, app.ErrManagerNotFound},
		{"deactivated account", func() error {
			_, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: owner, SystemUserID: id, AccountID: 10})
			return err
		}, app.ErrManagerNotFound},
		{"invalid account", func() error {
			_, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: owner, SystemUserID: id, AccountID: 0})
			return err
		}, app.ErrManagerNotFound},
		{"last manager", func() error {
			_, err := usecases.RemoveManagerUsecase.Run(ctx, app.RemoveManagerInput{Actor: owner, SystemUserID: id, AccountID: owner.AccountID()})
			return err
		}, domain.ErrLastManager},
		{"not a manager is removed", func() error {
			_, err := usecases.RemoveManagerUsecase.Run(ctx, app.RemoveManagerInput{Actor: owner, SystemUserID: id, AccountID: other.AccountID()})
			return err
		}, domain.ErrNotManager},
		{"not a manager removes", func() error {
			_, err := usecases.RemoveManagerUsecase.Run(ctx, app.RemoveManagerInput{Actor: other, SystemUserID: id, AccountID: owner.AccountID()})
			return err
		}, app.ErrNotAllowedUpdate},
		{"unknown system user", func() error {
			_, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: admin, SystemUserID: "sysuser-nothere", AccountID: other.AccountID()})
			return err
		}, app.ErrNotFound},
		{"deleted system user: add", func() error {
			_, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: owner, SystemUserID: deleted, AccountID: other.AccountID()})
			return err
		}, app.ErrNotFound},
		{"deleted system user: remove", func() error {
			_, err := usecases.RemoveManagerUsecase.Run(ctx, app.RemoveManagerInput{Actor: owner, SystemUserID: deleted, AccountID: owner.AccountID()})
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
	usecases, _, _, accountStatus := newUsecasesWithAccounts(t)
	id := create(t, usecases, "batch").ID().String()
	if _, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: owner, SystemUserID: id, AccountID: other.AccountID()}); err != nil {
		t.Fatal(err)
	}
	accountStatus.deactivate(other.AccountID())

	if _, err := usecases.RemoveManagerUsecase.Run(ctx, app.RemoveManagerInput{Actor: owner, SystemUserID: id, AccountID: owner.AccountID()}); !errors.Is(err, app.ErrNoActiveManagerLeft) {
		t.Errorf("removing the only active manager: %v", err)
	}
	// The deactivated manager may be removed: an active one stays.
	d, err := usecases.RemoveManagerUsecase.Run(ctx, app.RemoveManagerInput{Actor: owner, SystemUserID: id, AccountID: other.AccountID()})
	if err != nil {
		t.Fatal(err)
	}
	if got := managerIDs(d.SystemUser); !slices.Equal(got, []int64{7}) {
		t.Errorf("managers = %v", got)
	}
}

func TestManagerChangesAreAudited(t *testing.T) {
	ctx := context.Background()
	usecases, _, log := newUsecasesAndLog(t)
	id := create(t, usecases, "batch").ID().String()

	if _, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: owner, SystemUserID: id, AccountID: other.AccountID()}); err != nil {
		t.Fatal(err)
	}
	if _, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: owner, SystemUserID: id, AccountID: other.AccountID()}); err != nil { // unchanged: not recorded
		t.Fatal(err)
	}
	if _, err := usecases.RemoveManagerUsecase.Run(ctx, app.RemoveManagerInput{Actor: admin, SystemUserID: id, AccountID: other.AccountID()}); err != nil {
		t.Fatal(err)
	}

	// Refusals are recorded by the HTTP layer from the audit.Denial.
	_, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: other, SystemUserID: id, AccountID: other.AccountID()})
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

func TestOnlyOneOfTwoManagersRemovingEachOtherSucceeds(t *testing.T) {
	ctx := context.Background()
	usecases, _ := newUsecases(t)
	for i := range 20 {
		id := create(t, usecases, fmt.Sprintf("batch-%d", i)).ID().String()
		if _, err := usecases.AddManagerUsecase.Run(ctx, app.AddManagerInput{Actor: owner, SystemUserID: id, AccountID: other.AccountID()}); err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i, pair := range [][2]principal.Principal{{owner, other}, {other, owner}} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, errs[i] = usecases.RemoveManagerUsecase.Run(ctx, app.RemoveManagerInput{Actor: pair[0], SystemUserID: id, AccountID: pair[1].AccountID()})
			}()
		}
		wg.Wait()
		// The one that lost reads the system user again and is refused by its rules, not by the conflict.
		lost := errors.Join(errs...)
		if (errs[0] == nil) == (errs[1] == nil) || errors.Is(lost, domain.ErrConflict) {
			t.Fatalf("errors = %v", errs)
		}
	}
}
