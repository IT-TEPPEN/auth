//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/group/app"
	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// accounts are active unless listed as deactivated; IDs above 100 do not exist.
type accounts struct{ deactivated map[int64]bool }

func (a accounts) IsActive(_ context.Context, id int64) (bool, error) {
	return id <= 100 && !a.deactivated[id], nil
}

type membershipFixture struct {
	*groupsFixture
	accounts accounts
}

func newMembership(t *testing.T) *membershipFixture {
	return &membershipFixture{groupsFixture: newGroups(t), accounts: accounts{deactivated: map[int64]bool{}}}
}

// membershipRun is one of the use cases that change who is in a group.
type membershipRun func(ctx context.Context, actor principal.Principal, groupID string, account int64) (*domain.Group, error)

func (f *membershipFixture) addMember() membershipRun {
	u := app.NewAddMemberUsecase(app.AddMemberDeps{GroupRepository: f.groups, AccountStatusPort: f.accounts, Now: f.clock})
	return func(ctx context.Context, actor principal.Principal, groupID string, account int64) (*domain.Group, error) {
		out, err := u.Run(ctx, app.AddMemberInput{Actor: actor, GroupID: groupID, AccountID: account})
		return out.Group, err
	}
}

func (f *membershipFixture) addManager() membershipRun {
	u := app.NewAddManagerUsecase(app.AddManagerDeps{GroupRepository: f.groups, AccountStatusPort: f.accounts, Now: f.clock})
	return func(ctx context.Context, actor principal.Principal, groupID string, account int64) (*domain.Group, error) {
		out, err := u.Run(ctx, app.AddManagerInput{Actor: actor, GroupID: groupID, AccountID: account})
		return out.Group, err
	}
}

func (f *membershipFixture) removeMember() membershipRun {
	u := app.NewRemoveMemberUsecase(app.RemoveMemberDeps{GroupRepository: f.groups, AccountStatusPort: f.accounts, Now: f.clock})
	return func(ctx context.Context, actor principal.Principal, groupID string, account int64) (*domain.Group, error) {
		out, err := u.Run(ctx, app.RemoveMemberInput{Actor: actor, GroupID: groupID, AccountID: account})
		return out.Group, err
	}
}

func (f *membershipFixture) removeManager() membershipRun {
	u := app.NewRemoveManagerUsecase(app.RemoveManagerDeps{GroupRepository: f.groups, AccountStatusPort: f.accounts, Now: f.clock})
	return func(ctx context.Context, actor principal.Principal, groupID string, account int64) (*domain.Group, error) {
		out, err := u.Run(ctx, app.RemoveManagerInput{Actor: actor, GroupID: groupID, AccountID: account})
		return out.Group, err
	}
}

func (f *membershipFixture) run(run membershipRun, actor principal.Principal, group *domain.Group, account int64) (string, error) {
	out, err := run(context.Background(), actor, group.ID().String(), account)
	if err != nil {
		return "", err
	}
	return describe(out), nil
}

// describe shows who is in a group as "members=[...] managers=[...]".
func describe(g *domain.Group) string {
	ids := func(accounts []domain.AccountID) []int64 {
		out := []int64{}
		for _, a := range accounts {
			out = append(out, a.Int64())
		}
		return out
	}
	return fmt.Sprintf("members=%v managers=%v", ids(g.Members()), ids(g.Managers()))
}

func (f *membershipFixture) actions() []string {
	out := []string{}
	for _, e := range f.events.events {
		out = append(out, fmt.Sprintf("%s:%v", e.Action, e.Details["account_id"]))
	}
	return out
}

func TestManagersChangeWhoIsInAGroup(t *testing.T) {
	f := newMembership(t)
	g := f.create(t, creator, "決済チーム")
	f.events.events = nil
	addMember := f.addMember()
	addManager := f.addManager()
	removeMember := f.removeMember()
	removeManager := f.removeManager()

	steps := []struct {
		run   membershipRun
		actor principal.Principal
		id    int64
		want  string
	}{
		{addMember, creator, 8, "members=[7 8] managers=[7]"},
		{addMember, creator, 8, "members=[7 8] managers=[7]"},
		{addManager, creator, 9, "members=[7 8 9] managers=[7 9]"},
		{addManager, admin, 8, "members=[7 8 9] managers=[7 8 9]"},
		{removeManager, creator, 7, "members=[7 8 9] managers=[8 9]"},
		{removeMember, other, 9, "members=[7 8] managers=[8]"},
	}
	for i, step := range steps {
		got, err := f.run(step.run, step.actor, g, step.id)
		if err != nil || got != step.want {
			t.Fatalf("step %d: %s, err = %v", i, got, err)
		}
	}
	if got, _ := f.get(other, g.ID().String()); describe(got) != "members=[7 8] managers=[8]" {
		t.Errorf("stored: %s", describe(got))
	}
	want := "[groups:add_member:8 groups:add_member:9 groups:add_manager:9 groups:add_manager:8 groups:remove_manager:7 groups:remove_manager:9 groups:remove_member:9]"
	if got := fmt.Sprint(f.actions()); got != want {
		t.Errorf("events = %s", got)
	}
	// The former manager is now a plain member and may not change the group.
	if _, err := f.run(addMember, creator, g, 10); !errors.Is(err, app.ErrNotAllowedChangeGroup) || !denied(err, "groups:add_member") {
		t.Errorf("member: err = %v", err)
	}
}

func TestOnlyActiveAccountsAreAdded(t *testing.T) {
	f := newMembership(t)
	g := f.create(t, creator, "決済チーム")
	f.accounts.deactivated[8] = true
	for _, run := range []membershipRun{f.addMember(), f.addManager()} {
		for _, id := range []int64{8, 101, 0} {
			if _, err := f.run(run, creator, g, id); !errors.Is(err, app.ErrAccountNotFound) {
				t.Errorf("account %d: err = %v", id, err)
			}
		}
	}
	// Someone who may not change the group is refused before the account is looked up.
	if _, err := f.run(f.addMember(), other, g, 101); !errors.Is(err, app.ErrNotAllowedChangeGroup) {
		t.Errorf("other: err = %v", err)
	}
}

func TestAnActiveManagerIsLeft(t *testing.T) {
	f := newMembership(t)
	g := f.create(t, creator, "決済チーム")
	removeManager := f.removeManager()
	removeMember := f.removeMember()
	if _, err := f.run(removeMember, creator, g, 7); !errors.Is(err, domain.ErrLastManager) {
		t.Errorf("last manager: err = %v", err)
	}
	if _, err := f.run(f.addManager(), creator, g, 8); err != nil {
		t.Fatal(err)
	}
	f.events.events = nil
	// A deactivated manager stays in the group but does not count.
	f.accounts.deactivated[8] = true
	for _, run := range []membershipRun{removeManager, removeMember} {
		if _, err := f.run(run, creator, g, 7); !errors.Is(err, app.ErrNoActiveManagerLeft) {
			t.Errorf("err = %v", err)
		}
	}
	if len(f.events.events) != 0 {
		t.Errorf("events = %v", f.actions())
	}
	if got, err := f.run(removeManager, admin, g, 8); err != nil || got != "members=[7 8] managers=[7]" {
		t.Errorf("removing the deactivated manager: %s, err = %v", got, err)
	}
	for _, c := range []struct {
		run  membershipRun
		id   int64
		want error
	}{
		{removeMember, 9, domain.ErrNotMember},
		{removeMember, 0, domain.ErrNotMember},
		{removeManager, 8, domain.ErrNotManager},
		{removeManager, -1, domain.ErrNotManager},
	} {
		if _, err := f.run(c.run, creator, g, c.id); !errors.Is(err, c.want) {
			t.Errorf("account %d: err = %v", c.id, err)
		}
	}
}

func TestMembersSeeTheGroup(t *testing.T) {
	f := newMembership(t)
	g := f.create(t, creator, "決済チーム")
	if _, err := f.run(f.addMember(), creator, g, 8); err != nil {
		t.Fatal(err)
	}
	if _, err := f.get(other, g.ID().String()); err != nil {
		t.Errorf("member: err = %v", err)
	}
	if got := fmt.Sprint(f.list(t, other)); got != "[決済チーム]" {
		t.Errorf("member lists %s", got)
	}
	if _, err := f.rename(other, g.ID().String(), 1, "x"); !errors.Is(err, app.ErrNotAllowedChangeGroup) {
		t.Errorf("member renaming: err = %v", err)
	}
}

// Anyone in a group may take themselves out (it only narrows what they can use), unless they are its
// last active manager.
func TestMembersLeaveByThemselves(t *testing.T) {
	f := newMembership(t)
	g := f.create(t, creator, "決済チーム")
	if _, err := f.run(f.addMember(), creator, g, 8); err != nil {
		t.Fatal(err)
	}
	if _, err := f.run(f.addMember(), creator, g, 9); err != nil {
		t.Fatal(err)
	}
	f.events.events = nil
	// A member takes out only themselves.
	if _, err := f.run(f.removeMember(), other, g, 9); !errors.Is(err, app.ErrNotAllowedChangeGroup) || !denied(err, "groups:remove_member") {
		t.Errorf("another member: err = %v", err)
	}
	if got, err := f.run(f.removeMember(), other, g, 8); err != nil || got != "members=[7 9] managers=[7]" {
		t.Errorf("leaving: %s, err = %v", got, err)
	}
	if _, err := f.get(other, g.ID().String()); !errors.Is(err, app.ErrNotAllowedReadGroup) {
		t.Errorf("after leaving: err = %v", err)
	}
	if _, err := f.run(f.removeMember(), creator, g, 7); !errors.Is(err, domain.ErrLastManager) {
		t.Errorf("the last manager leaving: err = %v", err)
	}
	if got := fmt.Sprint(f.actions()); got != "[groups:remove_member:8]" || f.events.events[0].Actor.ID != "8" {
		t.Errorf("events = %s, actor = %+v", got, f.events.events)
	}
}

// A member who does not manage the group leaves it even when it has no active manager: narrowing what
// someone can use is always possible (ADR-022 §3).
func TestAMemberLeavesAGroupWithoutAnActiveManager(t *testing.T) {
	f := newMembership(t)
	g := f.create(t, creator, "決済チーム")
	if _, err := f.run(f.addMember(), creator, g, 8); err != nil {
		t.Fatal(err)
	}
	f.accounts.deactivated[7] = true
	if got, err := f.run(f.removeMember(), other, g, 8); err != nil || got != "members=[7] managers=[7]" {
		t.Errorf("%s, err = %v", got, err)
	}
}
