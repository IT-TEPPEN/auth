package model

import (
	"errors"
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
