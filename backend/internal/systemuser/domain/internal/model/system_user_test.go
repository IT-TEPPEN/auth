package model

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/systemuser/domain/internal/value"
)

var t0 = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func newUser(t *testing.T) *SystemUser {
	t.Helper()
	id, _ := value.NewID("sysuser-abcd1234")
	app, _ := value.NewAppID("app-wiki0001")
	name, _ := value.NewName("batch")
	owner, _ := value.NewAccountID(7)
	u, err := NewSystemUser(id, app, name, owner, t0)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestNewSystemUser(t *testing.T) {
	u := newUser(t)
	if !u.IsActive() || u.IsDeleted() || u.App().String() != "app-wiki0001" || !u.CreatedAt().Equal(t0) || !u.UpdatedAt().Equal(t0) {
		t.Errorf("unexpected new system user: %+v", u)
	}
	app, _ := value.NewAppID("app-wiki0001")
	name, _ := value.NewName("x")
	owner, _ := value.NewAccountID(1)
	if _, err := NewSystemUser(value.ID{}, app, name, owner, t0); !errors.Is(err, value.ErrInvalidID) {
		t.Errorf("zero ID: %v", err)
	}
	if _, err := NewSystemUser(u.ID(), value.AppID{}, name, owner, t0); !errors.Is(err, value.ErrInvalidAppID) {
		t.Errorf("no app: %v", err)
	}
}

func TestDeletedSystemUserCannotChange(t *testing.T) {
	u := newUser(t)
	if err := u.Delete(u.Owner(), t0); err != nil {
		t.Fatal(err)
	}
	if u.IsActive() || !u.IsDeleted() {
		t.Error("a deleted system user must be inactive")
	}
	name, _ := value.NewName("new")
	if err := u.Change(u.Owner(), u.Version(), value.Change{Name: &name}, nil, t0); !errors.Is(err, ErrDeleted) {
		t.Errorf("Change: %v", err)
	}
	if err := u.Delete(u.Owner(), t0); !errors.Is(err, ErrDeleted) {
		t.Errorf("Delete twice: %v", err)
	}
}

func account(t *testing.T, id int64) value.AccountID {
	t.Helper()
	a, err := value.NewAccountID(id)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestOwnerIsTheFirstManager(t *testing.T) {
	u := newUser(t)
	if !u.IsManagedBy(u.Owner()) || len(u.Managers()) != 1 {
		t.Errorf("managers of a new system user: %v", u.Managers())
	}
}

func TestManagers(t *testing.T) {
	u := newUser(t)
	t1 := t0.Add(time.Hour)

	if err := u.AddManager(u.Owner(), account(t, 3), t1); err != nil {
		t.Fatal(err)
	}
	if err := u.AddManager(u.Owner(), account(t, 3), t1.Add(time.Hour)); err != nil {
		t.Errorf("adding twice: %v", err)
	}
	if got := len(eventsOf[ManagerAdded](u)); got != 1 {
		t.Errorf("%d ManagerAdded events", got)
	}
	if !u.UpdatedAt().Equal(t1) {
		t.Errorf("adding twice changed the update time: %v", u.UpdatedAt())
	}
	if got := u.Managers(); len(got) != 2 || got[0].Int64() != 3 || got[1].Int64() != 7 {
		t.Errorf("Managers are ordered by account ID: %v", got)
	}

	// The owner stays the owner after being removed as a manager.
	if err := u.RemoveManager(u.Owner(), u.Owner(), t1); err != nil {
		t.Fatal(err)
	}
	if u.IsManagedBy(u.Owner()) || u.Owner().Int64() != 7 {
		t.Errorf("after removing the owner: managers %v, owner %v", u.Managers(), u.Owner())
	}
	if err := u.RemoveManager(u.Owner(), account(t, 7), t1); !errors.Is(err, ErrNotManager) {
		t.Errorf("removing a non-manager: %v", err)
	}
	if err := u.RemoveManager(u.Owner(), account(t, 3), t1); !errors.Is(err, ErrLastManager) {
		t.Errorf("removing the last manager: %v", err)
	}
	if err := u.AddManager(u.Owner(), value.AccountID{}, t1); !errors.Is(err, value.ErrInvalidAccountID) {
		t.Errorf("zero account: %v", err)
	}
}

func TestDeletedSystemUserKeepsItsManagers(t *testing.T) {
	u := newUser(t)
	if err := u.Delete(u.Owner(), t0); err != nil {
		t.Fatal(err)
	}
	if err := u.AddManager(u.Owner(), account(t, 3), t0); !errors.Is(err, ErrDeleted) {
		t.Errorf("AddManager: %v", err)
	}
	if err := u.RemoveManager(u.Owner(), u.Owner(), t0); !errors.Is(err, ErrDeleted) {
		t.Errorf("RemoveManager: %v", err)
	}
}

func TestChangeIsBasedOnTheVersionRead(t *testing.T) {
	u := newUser(t)
	t1 := t0.Add(time.Hour)
	name, _ := value.NewName("renamed")
	inactive := false
	same := u.Name()
	if err := u.Change(u.Owner(), 1, value.Change{Name: &same}, nil, t1); err != nil || u.Version() != 1 || !u.UpdatedAt().Equal(t0) {
		t.Errorf("nothing changed: %v, version %d", err, u.Version())
	}
	if err := u.Change(u.Owner(), 1, value.Change{Name: &name, Active: &inactive}, nil, t1); err != nil || u.Name() != name || u.IsActive() || u.Version() != 2 || !u.UpdatedAt().Equal(t1) {
		t.Errorf("renamed and stopped: %v, version %d", err, u.Version())
	}
	if err := u.Change(u.Owner(), 1, value.Change{}, nil, t1); !errors.Is(err, ErrVersionConflict) {
		t.Errorf("an old version: %v", err)
	}
	if err := u.SetActive(u.Owner(), true, t1); err != nil || !u.IsActive() || u.Version() != 3 {
		t.Errorf("SetActive goes on whatever the version: %v, version %d", err, u.Version())
	}
}

func TestSetActive(t *testing.T) {
	u := newUser(t)
	t1 := t0.Add(time.Hour)
	if err := u.SetActive(u.Owner(), true, t1); err != nil || !u.UpdatedAt().Equal(t0) || len(eventsOf[SystemUserActiveChanged](u)) != 0 {
		t.Errorf("already active: %v", err)
	}
	if err := u.SetActive(u.Owner(), false, t1); err != nil || u.IsActive() || !u.UpdatedAt().Equal(t1) {
		t.Errorf("deactivate: %v", err)
	}
	if err := u.SetActive(u.Owner(), true, t1); err != nil || !u.IsActive() {
		t.Errorf("reactivate: %v", err)
	}
	if got := eventsOf[SystemUserActiveChanged](u); len(got) != 2 || got[0].Active || !got[1].Active {
		t.Errorf("events = %v", got)
	}
	if err := u.Delete(u.Owner(), t1); err != nil {
		t.Fatal(err)
	}
	if err := u.SetActive(u.Owner(), true, t1); !errors.Is(err, ErrDeleted) {
		t.Errorf("deleted: %v", err)
	}
}

func eventsOf[E Event](u *SystemUser) []E {
	var out []E
	for _, event := range u.Events() {
		if e, ok := event.(E); ok {
			out = append(out, e)
		}
	}
	return out
}

func TestChangesMakeEvents(t *testing.T) {
	u := newUser(t)
	by := account(t, 9)
	name, _ := value.NewName("renamed")

	same := u.Name()
	_ = u.Change(by, 1, value.Change{Name: &same}, nil, t0)
	if got := u.Events(); len(got) != 1 {
		t.Fatalf("a change that leaves everything as it was made events: %v", got)
	}
	if created, ok := u.Events()[0].(SystemUserCreated); !ok || created != (SystemUserCreated{By: u.Owner(), SystemUser: u.ID(), App: u.App(), Name: u.Name()}) {
		t.Errorf("first event = %#v", u.Events()[0])
	}

	_ = u.Change(by, 1, value.Change{Name: &name}, nil, t0)
	_ = u.Delete(by, t0)
	want := []Event{
		SystemUserRenamed{By: by, SystemUser: u.ID(), Before: value.RestoreName("batch"), After: name},
		SystemUserDeleted{By: by, SystemUser: u.ID(), Name: name},
	}
	if got := u.Events()[1:]; !reflect.DeepEqual(got, want) {
		t.Errorf("events =\n%#v\nwant\n%#v", got, want)
	}

	if restored := RestoreSystemUser(SystemUserSnapshot{ID: u.ID(), App: u.App(), Name: u.Name(), Owner: u.Owner()}); len(restored.Events()) != 0 || restored.App() != u.App() {
		t.Errorf("restored: %+v", restored)
	}
}

func scopes(names ...string) []value.Scope {
	out := make([]value.Scope, len(names))
	for i, name := range names {
		out[i] = value.RestoreScope("api-1", name)
	}
	return out
}

func TestScopesAreAmongThoseTheAppMayUse(t *testing.T) {
	u := newUser(t)
	by := u.Owner()
	assignable := scopes("read", "write")

	given := scopes("write", "read", "read")
	if err := u.Change(by, 1, value.Change{Scopes: &given}, assignable, t0); err != nil || !reflect.DeepEqual(u.Scopes(), scopes("read", "write")) || u.Version() != 2 {
		t.Fatalf("given: %v, %v, version %d", err, u.Scopes(), u.Version())
	}
	other := scopes("read", "admin")
	if err := u.Change(by, 2, value.Change{Scopes: &other}, assignable, t0); !errors.Is(err, ErrScopeNotAssignable) || u.Version() != 2 {
		t.Errorf("a scope the app may not use: %v", err)
	}
	// The app no longer may use write: it stays while it is given, but once taken away it cannot come back.
	kept := scopes("write")
	if err := u.Change(by, 2, value.Change{Scopes: &kept}, scopes("read"), t0); err != nil || !reflect.DeepEqual(u.Scopes(), kept) {
		t.Errorf("a scope given before: %v, %v", err, u.Scopes())
	}
	none := []value.Scope{}
	_ = u.Change(by, 3, value.Change{Scopes: &none}, scopes("read"), t0)
	if err := u.Change(by, 4, value.Change{Scopes: &kept}, scopes("read"), t0); !errors.Is(err, ErrScopeNotAssignable) {
		t.Errorf("a scope taken away: %v", err)
	}
	if err := u.Change(by, 4, value.Change{Scopes: &none}, nil, t0); err != nil || u.Version() != 4 {
		t.Errorf("the same scopes change nothing: %v, version %d", err, u.Version())
	}
	want := []ScopesChanged{
		{By: by, SystemUser: u.ID(), Before: nil, After: scopes("read", "write")},
		{By: by, SystemUser: u.ID(), Before: scopes("read", "write"), After: kept},
		{By: by, SystemUser: u.ID(), Before: kept, After: none},
	}
	if got := eventsOf[ScopesChanged](u); !reflect.DeepEqual(got, want) {
		t.Errorf("events = %#v", got)
	}
}
