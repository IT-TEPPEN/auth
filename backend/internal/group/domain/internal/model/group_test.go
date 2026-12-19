package model

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/domain/internal/value"
)

var now = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

func newTestGroup(t *testing.T, creator int64) *Group {
	t.Helper()
	values, err := value.ValidateGroup(value.GroupInput{Name: "決済チーム"})
	if err != nil {
		t.Fatal(err)
	}
	by, _ := value.NewAccountID(creator)
	g, err := NewGroup(value.RestoreGroupID("group-abcd1234"), values, by, now)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func account(v int64) value.AccountID { a, _ := value.NewAccountID(v); return a }

func TestTheCreatorIsTheFirstManager(t *testing.T) {
	g := newTestGroup(t, 7)
	if !g.IsManager(account(7)) || !g.HasMember(account(7)) || g.HasMember(account(8)) || g.Version() != 1 {
		t.Errorf("managers = %v, version = %d", g.Managers(), g.Version())
	}
	if events := g.Events(); len(events) != 1 || events[0] != (GroupCreated{By: account(7), Group: g.ID(), Name: g.Name()}) {
		t.Errorf("events = %+v", events)
	}
}

func TestChange(t *testing.T) {
	g := RestoreGroup(GroupSnapshot{ID: value.RestoreGroupID("group-abcd1234"), Name: value.RestoreGroupName("a"), Managers: []value.AccountID{account(7)}, Version: 3})
	name := value.RestoreGroupName("b")
	if err := g.Change(account(7), 2, value.GroupChange{Name: &name}, now); !errors.Is(err, ErrVersionConflict) {
		t.Errorf("old version: err = %v", err)
	}
	same := value.RestoreGroupName("a")
	if err := g.Change(account(7), 3, value.GroupChange{Name: &same}, now); err != nil || g.Version() != 3 || len(g.Events()) != 0 {
		t.Errorf("no change: err = %v, version = %d, events = %v", err, g.Version(), g.Events())
	}
	if err := g.Change(account(7), 3, value.GroupChange{Name: &name}, now); err != nil || g.Name() != name || g.Version() != 4 || !g.UpdatedAt().Equal(now) {
		t.Errorf("err = %v, group = %+v", err, g)
	}
	want := GroupChanged{By: account(7), Group: g.ID(), NameBefore: same, NameAfter: name}
	if events := g.Events(); len(events) != 1 || events[0] != want {
		t.Errorf("events = %+v", events)
	}
}

func TestDelete(t *testing.T) {
	g := RestoreGroup(GroupSnapshot{ID: value.RestoreGroupID("group-abcd1234"), Name: value.RestoreGroupName("a"), Version: 1})
	if err := g.Delete(account(7), now); err != nil || !g.IsDeleted() || !g.DeletedAt().Equal(now) || len(g.Events()) != 1 {
		t.Fatalf("err = %v, group = %+v", err, g)
	}
	if err := g.Delete(account(7), now.Add(time.Hour)); err != nil || !g.DeletedAt().Equal(now) || len(g.Events()) != 1 {
		t.Errorf("deleting again: err = %v, group = %+v", err, g)
	}
}

func TestMembers(t *testing.T) {
	g := newTestGroup(t, 7)
	if err := g.AddMember(account(7), account(9), now); err != nil {
		t.Fatal(err)
	}
	if err := g.AddMember(account(7), account(3), now); err != nil {
		t.Fatal(err)
	}
	if err := g.AddMember(account(7), account(3), now); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(g.Members()) != "[{3} {7} {9}]" || fmt.Sprint(g.Managers()) != "[{7}]" || g.IsManager(account(3)) {
		t.Errorf("members = %v, managers = %v", g.Members(), g.Managers())
	}
	if err := g.RemoveMember(account(7), account(4), now); !errors.Is(err, ErrNotMember) {
		t.Errorf("not a member: err = %v", err)
	}
	if err := g.RemoveMember(account(7), account(9), now); err != nil || g.HasMember(account(9)) {
		t.Errorf("err = %v, members = %v", err, g.Members())
	}
	want := []Event{
		GroupCreated{By: account(7), Group: g.ID(), Name: g.Name()},
		MemberAdded{By: account(7), Group: g.ID(), Account: account(9)},
		MemberAdded{By: account(7), Group: g.ID(), Account: account(3)},
		MemberRemoved{By: account(7), Group: g.ID(), Account: account(9)},
	}
	if !slices.Equal(g.Events(), want) {
		t.Errorf("events = %+v", g.Events())
	}
}

func TestManagers(t *testing.T) {
	g := newTestGroup(t, 7)
	if err := g.RemoveManager(account(7), account(7), now); !errors.Is(err, ErrLastManager) {
		t.Errorf("last manager: err = %v", err)
	}
	if err := g.RemoveMember(account(7), account(7), now); !errors.Is(err, ErrLastManager) || !g.HasMember(account(7)) {
		t.Errorf("last manager leaving: err = %v", err)
	}
	// A manager who is not a member yet becomes one.
	if err := g.AddManager(account(7), account(9), now); err != nil || !g.HasMember(account(9)) || !g.IsManager(account(9)) {
		t.Fatalf("err = %v, group = %+v", err, g)
	}
	if err := g.RemoveManager(account(9), account(4), now); !errors.Is(err, ErrNotManager) {
		t.Errorf("not a manager: err = %v", err)
	}
	if err := g.RemoveManager(account(9), account(7), now); err != nil || g.IsManager(account(7)) || !g.HasMember(account(7)) {
		t.Errorf("err = %v, group = %+v", err, g)
	}
	// Taking a manager out of the group takes them off the managers too.
	if err := g.AddManager(account(9), account(7), now); err != nil {
		t.Fatal(err)
	}
	g = RestoreGroup(GroupSnapshot{ID: g.ID(), Members: g.Members(), Managers: g.Managers()})
	if err := g.RemoveMember(account(9), account(7), now); err != nil || g.HasMember(account(7)) || g.IsManager(account(7)) {
		t.Errorf("err = %v, group = %+v", err, g)
	}
	want := []Event{
		ManagerRemoved{By: account(9), Group: g.ID(), Account: account(7)},
		MemberRemoved{By: account(9), Group: g.ID(), Account: account(7)},
	}
	if !slices.Equal(g.Events(), want) {
		t.Errorf("events = %+v", g.Events())
	}
}

func TestSystemUsers(t *testing.T) {
	g := newTestGroup(t, 7)
	a, b := value.RestoreSystemUserID("sysuser-b"), value.RestoreSystemUserID("sysuser-a")
	for _, id := range []value.SystemUserID{a, b, a} {
		if err := g.AddSystemUser(account(7), id, now); err != nil {
			t.Fatal(err)
		}
	}
	if fmt.Sprint(g.SystemUsers()) != "[sysuser-a sysuser-b]" || g.HasMember(account(7)) != true || len(g.Members()) != 1 {
		t.Errorf("system users = %v, members = %v", g.SystemUsers(), g.Members())
	}
	if err := g.RemoveSystemUser(account(7), value.RestoreSystemUserID("sysuser-c"), now); !errors.Is(err, ErrSystemUserNotInGroup) {
		t.Errorf("not in the group: err = %v", err)
	}
	if err := g.RemoveSystemUser(account(7), a, now); err != nil || g.HasSystemUser(a) {
		t.Errorf("err = %v, system users = %v", err, g.SystemUsers())
	}
	want := []Event{
		GroupCreated{By: account(7), Group: g.ID(), Name: g.Name()},
		SystemUserAdded{By: account(7), Group: g.ID(), SystemUser: a},
		SystemUserAdded{By: account(7), Group: g.ID(), SystemUser: b},
		SystemUserRemoved{By: account(7), Group: g.ID(), SystemUser: a},
	}
	if !slices.Equal(g.Events(), want) {
		t.Errorf("events = %+v", g.Events())
	}
}

// A deleted account leaves the group even as its last manager (ADR-022 §3).
func TestRemoveDeletedAccount(t *testing.T) {
	g := newTestGroup(t, 7)
	g = RestoreGroup(GroupSnapshot{ID: g.ID(), Members: g.Members(), Managers: g.Managers()})
	g.RemoveDeletedAccount(account(1), account(7), now)
	if g.HasMember(account(7)) || len(g.Managers()) != 0 {
		t.Errorf("group = %+v", g)
	}
	want := []Event{
		ManagerRemoved{By: account(1), Group: g.ID(), Account: account(7)},
		MemberRemoved{By: account(1), Group: g.ID(), Account: account(7)},
	}
	if !slices.Equal(g.Events(), want) {
		t.Errorf("events = %+v", g.Events())
	}
	// Someone not in the group changes nothing.
	g.RemoveDeletedAccount(account(1), account(8), now)
	if len(g.Events()) != 2 {
		t.Errorf("events = %+v", g.Events())
	}
}
