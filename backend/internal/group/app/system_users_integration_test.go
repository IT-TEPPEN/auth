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

// systemUsers maps the system users that exist to their managers.
type systemUsers map[string][]int64

func (s systemUsers) ManagersOf(_ context.Context, id string) ([]int64, bool, error) {
	managers, found := s[id]
	return managers, found, nil
}

var testSystemUsers = systemUsers{"sysuser-mine0001": {7}, "sysuser-other001": {8}, "sysuser-shared01": {7, 8}}

func (f *groupsFixture) addSystemUser(actor principal.Principal, g *domain.Group, id string) ([]domain.SystemUserID, error) {
	out, err := app.NewAddSystemUserUsecase(app.AddSystemUserDeps{GroupRepository: f.groups, SystemUserPort: testSystemUsers, Now: f.clock}).
		Run(context.Background(), app.AddSystemUserInput{Actor: actor, GroupID: g.ID().String(), SystemUserID: id})
	if err != nil {
		return nil, err
	}
	return out.Group.SystemUsers(), nil
}

func (f *groupsFixture) removeSystemUser(actor principal.Principal, g *domain.Group, id string) error {
	_, err := app.NewRemoveSystemUserUsecase(app.RemoveSystemUserDeps{GroupRepository: f.groups, SystemUserPort: testSystemUsers, Now: f.clock}).
		Run(context.Background(), app.RemoveSystemUserInput{Actor: actor, GroupID: g.ID().String(), SystemUserID: id})
	return err
}

func TestSystemUsersAreAddedByWhoManagesBoth(t *testing.T) {
	f := newGroups(t)
	g := f.create(t, creator, "決済チーム")
	f.events.events = nil

	if got, err := f.addSystemUser(creator, g, "sysuser-mine0001"); err != nil || fmt.Sprint(got) != "[sysuser-mine0001]" {
		t.Fatalf("system users = %v, err = %v", got, err)
	}
	if _, err := f.addSystemUser(creator, g, "sysuser-mine0001"); err != nil {
		t.Errorf("adding again: err = %v", err)
	}
	// A manager of the group who does not manage the system user.
	if _, err := f.addSystemUser(creator, g, "sysuser-other001"); !errors.Is(err, app.ErrNotAllowedAddSystemUser) || !denied(err, "groups:add_system_user") {
		t.Errorf("not its manager: err = %v", err)
	}
	// A manager of the system user who does not manage the group.
	if _, err := f.addSystemUser(other, g, "sysuser-other001"); !errors.Is(err, app.ErrNotAllowedChangeGroup) || !denied(err, "groups:add_system_user") {
		t.Errorf("not a manager of the group: err = %v", err)
	}
	if got, err := f.addSystemUser(admin, g, "sysuser-other001"); err != nil || len(got) != 2 {
		t.Errorf("admin: system users = %v, err = %v", got, err)
	}
	for _, id := range []string{"sysuser-none0001", "", "sysuser/x"} {
		if _, err := f.addSystemUser(creator, g, id); !errors.Is(err, app.ErrSystemUserNotFound) {
			t.Errorf("%q: err = %v", id, err)
		}
	}
	stored, _ := f.get(creator, g.ID().String())
	if fmt.Sprint(stored.SystemUsers()) != "[sysuser-mine0001 sysuser-other001]" || len(stored.Members()) != 1 {
		t.Errorf("stored = %v, members = %v", stored.SystemUsers(), stored.Members())
	}

	if err := f.removeSystemUser(other, g, "sysuser-mine0001"); !errors.Is(err, app.ErrNotAllowedChangeGroup) || !denied(err, "groups:remove_system_user") {
		t.Errorf("removing, managing neither: err = %v", err)
	}
	if err := f.removeSystemUser(creator, g, "sysuser-other001"); err != nil {
		t.Errorf("removing: err = %v", err)
	}
	if err := f.removeSystemUser(creator, g, "sysuser-other001"); !errors.Is(err, domain.ErrSystemUserNotInGroup) {
		t.Errorf("removing again: err = %v", err)
	}
	var actions []string
	for _, e := range f.events.events {
		actions = append(actions, fmt.Sprintf("%s:%v", e.Action, e.Details["system_user_id"]))
	}
	want := "[groups:add_system_user:sysuser-mine0001 groups:add_system_user:sysuser-other001 groups:remove_system_user:sysuser-other001]"
	if fmt.Sprint(actions) != want {
		t.Errorf("events = %v", actions)
	}
}

func TestASystemUserIsInOneGroup(t *testing.T) {
	f := newGroups(t)
	first := f.create(t, creator, "決済チーム")
	second := f.create(t, creator, "在庫チーム")
	if _, err := f.addSystemUser(creator, first, "sysuser-shared01"); err != nil {
		t.Fatal(err)
	}
	f.events.events = nil
	if _, err := f.addSystemUser(creator, second, "sysuser-shared01"); !errors.Is(err, domain.ErrSystemUserInAnotherGroup) {
		t.Errorf("err = %v", err)
	}
	if got, _ := f.get(creator, second.ID().String()); len(got.SystemUsers()) != 0 || len(f.events.events) != 0 {
		t.Errorf("system users = %v, events = %+v", got.SystemUsers(), f.events.events)
	}
	// The vault context asks which group the system user is in.
	find := app.NewFindGroupOfSystemUserInternalUsecase(app.FindGroupOfSystemUserInternalDeps{GroupRepository: f.groups})
	if out, err := find.Run(context.Background(), app.FindGroupOfSystemUserInternalInput{SystemUserID: "sysuser-shared01"}); err != nil || out.Group.ID() != first.ID() {
		t.Errorf("the group of the system user: %v %v", out.Group, err)
	}
	// Deleting the group lets the system user go to another.
	if err := f.delete(creator, first.ID().String()); err != nil {
		t.Fatal(err)
	}
	if out, err := find.Run(context.Background(), app.FindGroupOfSystemUserInternalInput{SystemUserID: "sysuser-shared01"}); err != nil || out.Group != nil {
		t.Errorf("in no group: %v %v", out.Group, err)
	}
	if _, err := f.addSystemUser(creator, second, "sysuser-shared01"); err != nil {
		t.Errorf("after deleting the first group: err = %v", err)
	}
}

// A manager of a system user may take it out of a group they do not manage: it only narrows what
// the system user can use.
func TestSystemUserManagersTakeItOut(t *testing.T) {
	f := newGroups(t)
	g := f.create(t, creator, "決済チーム")
	if _, err := f.addSystemUser(admin, g, "sysuser-other001"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.addSystemUser(creator, g, "sysuser-mine0001"); err != nil {
		t.Fatal(err)
	}
	f.events.events = nil
	if err := f.removeSystemUser(other, g, "sysuser-mine0001"); !errors.Is(err, app.ErrNotAllowedChangeGroup) || !denied(err, "groups:remove_system_user") {
		t.Errorf("not its manager: err = %v", err)
	}
	if err := f.removeSystemUser(other, g, "sysuser-other001"); err != nil {
		t.Errorf("its manager: err = %v", err)
	}
	if got, _ := f.get(creator, g.ID().String()); fmt.Sprint(got.SystemUsers()) != "[sysuser-mine0001]" {
		t.Errorf("system users = %v", got.SystemUsers())
	}
	if len(f.events.events) != 1 || f.events.events[0].Actor.ID != "8" || f.events.events[0].Action != "groups:remove_system_user" {
		t.Errorf("events = %+v", f.events.events)
	}
}
