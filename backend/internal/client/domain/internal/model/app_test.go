package model

import (
	"errors"
	"slices"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

func account(v int64) value.AccountID { return value.RestoreAccountID(v) }

func newTestApp(t *testing.T, creator int64) *App {
	t.Helper()
	values, err := appValuesOf(appSpec{Name: "経費", Description: "経費の精算"})
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewApp(value.RestoreAppID("app-abcd1234"), values, account(creator), t0)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestTheCreatorIsTheFirstOwner(t *testing.T) {
	a := newTestApp(t, 7)
	if !slices.Equal(a.Owners(), []value.AccountID{account(7)}) || a.Version() != 1 ||
		a.Name().String() != "経費" || a.Description().String() != "経費の精算" ||
		!a.CreatedAt().Equal(t0) || !a.UpdatedAt().Equal(t0) {
		t.Errorf("app = %+v", a)
	}
	if events := a.Events(); len(events) != 1 || events[0] != (AppCreated{By: account(7), App: a.ID(), Name: a.Name()}) {
		t.Errorf("events = %+v", events)
	}
}

func TestNewAppRefusals(t *testing.T) {
	values := value.AppValues{Name: value.RestoreAppName("経費")}
	if _, err := NewApp(value.AppID{}, values, account(7), t0); !errors.Is(err, value.ErrInvalidAppID) {
		t.Errorf("no ID: err = %v", err)
	}
	if _, err := NewApp(value.RestoreAppID("app-abcd1234"), values, value.AccountID{}, t0); !errors.Is(err, value.ErrInvalidAccountID) {
		t.Errorf("no one: err = %v", err)
	}
}

func TestRestoreAppOrdersOwners(t *testing.T) {
	a := RestoreApp(AppSnapshot{ID: value.RestoreAppID("app-abcd1234"), Owners: []value.AccountID{account(9), account(3)}, Version: 2})
	if !slices.Equal(a.Owners(), []value.AccountID{account(3), account(9)}) || a.Version() != 2 || len(a.Events()) != 0 {
		t.Errorf("app = %+v", a)
	}
}

func TestChangeApp(t *testing.T) {
	a := RestoreApp(AppSnapshot{
		ID: value.RestoreAppID("app-abcd1234"), Name: value.RestoreAppName("a"), Description: value.RestoreDescription("x"),
		Owners: []value.AccountID{account(7)}, Version: 3, UpdatedAt: t0,
	})
	name := value.RestoreAppName("b")
	if err := a.Change(account(7), 2, value.AppChange{Name: &name}, t1); !errors.Is(err, ErrAppVersionConflict) {
		t.Errorf("old version: err = %v", err)
	}
	if err := a.Change(value.AccountID{}, 3, value.AppChange{Name: &name}, t1); !errors.Is(err, value.ErrInvalidAccountID) {
		t.Errorf("no one: err = %v", err)
	}
	same, sameDescription := value.RestoreAppName("a"), value.RestoreDescription("x")
	if err := a.Change(account(7), 3, value.AppChange{Name: &same, Description: &sameDescription}, t1); err != nil ||
		a.Version() != 3 || !a.UpdatedAt().Equal(t0) || len(a.Events()) != 0 {
		t.Errorf("no change: err = %v, app = %+v", err, a)
	}
	if err := a.Change(account(7), 3, value.AppChange{Name: &name}, t1); err != nil ||
		a.Name() != name || a.Description() != sameDescription || a.Version() != 4 || !a.UpdatedAt().Equal(t1) {
		t.Errorf("name: err = %v, app = %+v", err, a)
	}
	description := value.RestoreDescription("")
	if err := a.Change(account(8), 4, value.AppChange{Description: &description}, t1); err != nil ||
		a.Name() != name || a.Description() != description || a.Version() != 5 {
		t.Errorf("description: err = %v, app = %+v", err, a)
	}
	url := value.RestoreAppURL("https://a.example.com")
	if err := a.Change(account(8), 5, value.AppChange{URL: &url}, t1); err != nil || a.URL() != url || a.Version() != 6 {
		t.Errorf("URL: err = %v, app = %+v", err, a)
	}
	want := []Event{
		AppChanged{By: account(7), App: a.ID(), NameBefore: same, NameAfter: name, DescriptionBefore: sameDescription, DescriptionAfter: sameDescription},
		AppChanged{By: account(8), App: a.ID(), NameBefore: name, NameAfter: name, DescriptionBefore: sameDescription, DescriptionAfter: description},
		AppChanged{By: account(8), App: a.ID(), NameBefore: name, NameAfter: name, DescriptionBefore: description, DescriptionAfter: description, URLAfter: url},
	}
	if !slices.Equal(a.Events(), want) {
		t.Errorf("events = %+v", a.Events())
	}
}

func TestOwners(t *testing.T) {
	a := newTestApp(t, 7)
	for _, owner := range []int64{9, 3, 3} {
		if err := a.AddOwner(account(7), account(owner), t1); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(a.Owners(), []value.AccountID{account(3), account(7), account(9)}) || !a.IsOwner(account(3)) || a.IsOwner(account(8)) ||
		a.Version() != 1 || !a.UpdatedAt().Equal(t1) {
		t.Errorf("app = %+v", a)
	}
	if err := a.AddOwner(account(7), value.AccountID{}, t1); !errors.Is(err, value.ErrInvalidAccountID) {
		t.Errorf("no one: err = %v", err)
	}
	if err := a.RemoveOwner(account(3), account(8), t1); !errors.Is(err, ErrNotOwner) {
		t.Errorf("not an owner: err = %v", err)
	}
	for _, owner := range []int64{7, 3} {
		if err := a.RemoveOwner(account(3), account(owner), t1); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.RemoveOwner(account(9), account(9), t1); !errors.Is(err, ErrLastOwner) {
		t.Errorf("last owner: err = %v", err)
	}
	if !slices.Equal(a.Owners(), []value.AccountID{account(9)}) {
		t.Errorf("owners = %v", a.Owners())
	}
	want := []Event{
		AppCreated{By: account(7), App: a.ID(), Name: a.Name()},
		OwnerAdded{By: account(7), App: a.ID(), Account: account(9)},
		OwnerAdded{By: account(7), App: a.ID(), Account: account(3)},
		OwnerRemoved{By: account(3), App: a.ID(), Account: account(7)},
		OwnerRemoved{By: account(3), App: a.ID(), Account: account(3)},
	}
	if !slices.Equal(a.Events(), want) {
		t.Errorf("events = %+v", a.Events())
	}
}

func TestRemoveOwnerLeavesTheAppUntouched(t *testing.T) {
	a := RestoreApp(AppSnapshot{ID: value.RestoreAppID("app-abcd1234"), Owners: []value.AccountID{account(7)}, UpdatedAt: t0})
	_ = a.RemoveOwner(account(7), account(7), t1)
	_ = a.RemoveOwner(account(7), account(8), t1)
	if !a.UpdatedAt().Equal(t0) || len(a.Events()) != 0 || !a.IsOwner(account(7)) {
		t.Errorf("app = %+v", a)
	}
}
