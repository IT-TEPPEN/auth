//go:build integration

package app_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/group/app"
)

// The account context asks before deactivating or deleting a user which groups it alone manages
// (ADR-022 §3); a manager whose account is deactivated does not count.
func TestGroupsLeftWithoutAnActiveManager(t *testing.T) {
	f := newMembership(t)
	ctx := context.Background()
	f.create(t, creator, "ひとりの管理者")
	shared := f.create(t, creator, "ふたりの管理者")
	withDeactivated := f.create(t, creator, "無効な管理者と")
	asMember := f.create(t, other, "メンバーとして")
	for _, step := range []struct {
		run     membershipRun
		groupID string
		account int64
	}{
		{f.addManager(), shared.ID().String(), 8},
		{f.addManager(), withDeactivated.ID().String(), 9},
		{f.addMember(), asMember.ID().String(), 7},
	} {
		if _, err := step.run(ctx, admin, step.groupID, step.account); err != nil {
			t.Fatal(err)
		}
	}
	f.accounts.deactivated[9] = true

	out, err := app.NewListSolelyManagedGroupsInternalUsecase(app.ListSolelyManagedGroupsInternalDeps{GroupRepository: f.groups, AccountStatusPort: f.accounts}).
		Run(ctx, app.ListSolelyManagedGroupsInternalInput{AccountID: 7})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, g := range out.Groups {
		names = append(names, g.Name().String())
	}
	slices.Sort(names)
	if fmt.Sprint(names) != "[ひとりの管理者 無効な管理者と]" {
		t.Errorf("solely managed = %v", names)
	}
}

// Deleting a user takes them out of every group, off the managers too, even the last one.
func TestADeletedUserLeavesEveryGroup(t *testing.T) {
	f := newMembership(t)
	ctx := context.Background()
	alone := f.create(t, creator, "ひとりの管理者")
	asMember := f.create(t, other, "メンバーとして")
	if _, err := f.addMember()(ctx, other, asMember.ID().String(), 7); err != nil {
		t.Fatal(err)
	}
	untouched := f.create(t, other, "入っていない")
	f.events.events = nil

	out, err := app.NewRemoveAccountFromAllGroupsInternalUsecase(app.RemoveAccountFromAllGroupsInternalDeps{GroupRepository: f.groups, Now: f.clock}).
		Run(ctx, app.RemoveAccountFromAllGroupsInternalInput{ActorID: admin.AccountID(), AccountID: 7})
	if err != nil {
		t.Fatal(err)
	}
	// Groups made at the same moment come in the order of their random IDs.
	want := []string{alone.ID().String(), asMember.ID().String()}
	slices.Sort(want)
	slices.Sort(out.GroupIDs)
	if !slices.Equal(out.GroupIDs, want) {
		t.Errorf("group IDs = %v", out.GroupIDs)
	}
	stored, err := f.get(admin, alone.ID().String())
	if err != nil || len(stored.Members()) != 0 || len(stored.Managers()) != 0 {
		t.Errorf("alone: %v, err = %v", stored, err)
	}
	stored, _ = f.get(admin, asMember.ID().String())
	if m := stored.Members(); len(m) != 1 || m[0].Int64() != 8 {
		t.Errorf("as member: members = %v", m)
	}
	stored, _ = f.get(admin, untouched.ID().String())
	if m := stored.Members(); len(m) != 1 || m[0].Int64() != 8 {
		t.Errorf("untouched: members = %v", m)
	}
	var actions []string
	for _, e := range f.events.events {
		actions = append(actions, e.Action+" "+e.Actor.ID)
	}
	slices.Sort(actions)
	if fmt.Sprint(actions) != "[groups:remove_manager 1 groups:remove_member 1 groups:remove_member 1]" {
		t.Errorf("audit = %v", actions)
	}
}

// The vault context asks who is in a group and which groups an account is in (ADR-016 §1). Being an
// administrator does not add groups.
func TestAnotherContextAsksWhoIsInAGroup(t *testing.T) {
	f := newMembership(t)
	ctx := context.Background()
	managed := f.create(t, creator, "管理する")
	asMember := f.create(t, other, "メンバーとして")
	if _, err := f.addMember()(ctx, other, asMember.ID().String(), 7); err != nil {
		t.Fatal(err)
	}

	find := app.NewFindGroupInternalUsecase(app.FindGroupInternalDeps{GroupRepository: f.groups})
	if out, err := find.Run(ctx, app.FindGroupInternalInput{GroupID: managed.ID().String()}); err != nil || out.Group == nil || len(out.Group.Managers()) != 1 {
		t.Errorf("found = %+v, %v", out.Group, err)
	}
	for _, id := range []string{"group-unknown1", "x"} {
		if out, err := find.Run(ctx, app.FindGroupInternalInput{GroupID: id}); err != nil || out.Group != nil {
			t.Errorf("%s: %+v, %v", id, out.Group, err)
		}
	}
	list := app.NewListGroupsOfMemberInternalUsecase(app.ListGroupsOfMemberInternalDeps{GroupRepository: f.groups})
	for account, want := range map[int64]int{7: 2, 8: 1, admin.AccountID(): 0} {
		if out, err := list.Run(ctx, app.ListGroupsOfMemberInternalInput{AccountID: account}); err != nil || len(out.Groups) != want {
			t.Errorf("groups of %d = %d, %v, want %d", account, len(out.Groups), err, want)
		}
	}
}
