package model

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/value"
)

var now = time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)

var by, _ = value.NewAccountID(7)

func values(t *testing.T, expiresAt *time.Time) value.ItemValues {
	t.Helper()
	secrets, err := value.NewSecretFields(map[string]string{"token": "x"})
	if err != nil {
		t.Fatal(err)
	}
	return value.ItemValues{
		GroupID: value.RestoreGroupID("group-a"), Kind: value.ItemKindGeneric, Name: value.RestoreItemName("a"),
		Usage: value.UsageMediated, Secrets: secrets, ExpiresAt: expiresAt,
	}
}

func TestNewItemIsActiveWithItsFirstVersion(t *testing.T) {
	id, _ := value.NewItemID("secret-12345678")
	item, err := NewItem(id, values(t, nil), by, now)
	if err != nil {
		t.Fatal(err)
	}
	if item.Status() != value.StatusActive || item.Version() != 1 || item.ExpiresAt() != nil {
		t.Errorf("item = %+v", item)
	}
	want := ItemCreated{By: by, Item: id, Group: item.GroupID(), Kind: item.Kind(), Name: item.Name(), Usage: item.Usage()}
	if events := item.Events(); len(events) != 1 || events[0] != want {
		t.Errorf("events = %+v", events)
	}
	if secret, ok := item.SecretToSeal(); !ok || secret.Reveal()["token"] != "x" {
		t.Error("no secret to seal")
	}
	if _, ok := RestoreItem(ItemSnapshot{ID: id}).SecretToSeal(); ok {
		t.Error("a restored item holds a secret")
	}
}

func TestNewItemRefusesAnExpiredSecret(t *testing.T) {
	id, _ := value.NewItemID("secret-12345678")
	for _, at := range []time.Time{now, now.Add(-time.Second)} {
		if _, err := NewItem(id, values(t, &at), by, now); !errors.Is(err, ErrAlreadyExpired) {
			t.Errorf("%v: %v", at, err)
		}
	}
	later := now.Add(time.Hour)
	if _, err := NewItem(id, values(t, &later), by, now); err != nil {
		t.Error(err)
	}
}

func TestNewItemNeedsItsValues(t *testing.T) {
	id, _ := value.NewItemID("secret-12345678")
	if _, err := NewItem(value.ItemID{}, values(t, nil), by, now); !errors.Is(err, value.ErrInvalidItemID) {
		t.Errorf("no ID: %v", err)
	}
	if _, err := NewItem(id, value.ItemValues{}, by, now); !errors.Is(err, ErrMissingValues) {
		t.Errorf("no values: %v", err)
	}
	if _, err := NewItem(id, values(t, nil), value.AccountID{}, now); !errors.Is(err, value.ErrInvalidAccountID) {
		t.Errorf("no one: %v", err)
	}
}

func newTestItem(t *testing.T) *Item {
	t.Helper()
	id, _ := value.NewItemID("secret-12345678")
	item, err := NewItem(id, values(t, nil), by, now)
	if err != nil {
		t.Fatal(err)
	}
	return RestoreItem(ItemSnapshot{ID: id, GroupID: item.GroupID(), Name: item.Name(), Usage: item.Usage(),
		Status: item.Status(), Version: item.Version(), CreatedAt: now, UpdatedAt: now})
}

func TestReplacePutsANewVersion(t *testing.T) {
	item := newTestItem(t)
	secret, _ := value.NewSecretFields(map[string]string{"token": "y"})
	later, at := now.Add(time.Hour), now.Add(48*time.Hour)
	if err := item.Replace(by, secret, &at, later); err != nil {
		t.Fatal(err)
	}
	if s, ok := item.SecretToSeal(); !ok || s.Reveal()["token"] != "y" || item.Version() != 2 || !item.ExpiresAt().Equal(at) || !item.UpdatedAt().Equal(later) {
		t.Errorf("item = %+v", item)
	}
	if events := item.Events(); len(events) != 1 || events[0] != (SecretReplaced{By: by, Item: item.ID(), Version: 2}) {
		t.Errorf("events = %+v", events)
	}
	if err := item.Replace(by, secret, &now, later); !errors.Is(err, ErrAlreadyExpired) {
		t.Errorf("expired: %v", err)
	}
	if err := item.Replace(by, value.SecretFields{}, nil, later); !errors.Is(err, ErrMissingValues) {
		t.Errorf("no secret: %v", err)
	}
}

func TestChangesThatChangeNothingMakeNoEvent(t *testing.T) {
	item := newTestItem(t)
	item.ChangeUsage(by, item.Usage(), now)
	item.SetActive(by, true, now)
	if len(item.Events()) != 0 {
		t.Errorf("events = %+v", item.Events())
	}
}

func TestSuspendResumeAndChangeUsage(t *testing.T) {
	item := newTestItem(t)
	later := now.Add(time.Minute)
	item.SetActive(by, false, later)
	if item.Status() != value.StatusSuspended || !item.UpdatedAt().Equal(later) {
		t.Errorf("suspended: %+v", item)
	}
	item.SetActive(by, true, later)
	item.ChangeUsage(by, value.UsageShown, later)
	item.Delete(by)
	want := []Event{
		ItemSuspended{By: by, Item: item.ID()}, ItemResumed{By: by, Item: item.ID()},
		ItemChanged{By: by, Item: item.ID(), UsageBefore: value.UsageMediated, UsageAfter: value.UsageShown},
		ItemDeleted{By: by, Item: item.ID(), Group: item.GroupID(), Name: item.Name()},
	}
	if got := item.Events(); fmt.Sprint(got) != fmt.Sprint(want) || item.Usage() != value.UsageShown || !item.IsDeleted() {
		t.Errorf("events = %+v", got)
	}
}

func TestShareWithAnotherGroupAndChangeItsExpiry(t *testing.T) {
	item := newTestItem(t)
	other, _ := value.NewGroupID("group-b")
	later, at := now.Add(time.Minute), now.Add(48*time.Hour)

	if err := item.Share(by, other, &at, later); err != nil {
		t.Fatal(err)
	}
	if err := item.Share(by, other, &at, later); err != nil {
		t.Fatal(err)
	}
	if err := item.Share(by, other, nil, later); err != nil {
		t.Fatal(err)
	}
	shares := item.Shares()
	if len(shares) != 1 || shares[0].Group() != other || shares[0].ExpiresAt() != nil || !shares[0].CreatedAt().Equal(later) {
		t.Errorf("shares = %+v", shares)
	}
	if !item.SharedWith(other) || !item.SharesChanged() || !item.UpdatedAt().Equal(later) {
		t.Errorf("item = %+v", item)
	}
	events := item.Events()
	if len(events) != 2 || events[1] != (ItemShared{By: by, Item: item.ID(), Group: other}) {
		t.Errorf("events = %+v", events)
	}

	if err := item.Unshare(by, other, later); err != nil {
		t.Fatal(err)
	}
	if item.SharedWith(other) || item.Events()[2] != (ItemUnshared{By: by, Item: item.ID(), Group: other}) {
		t.Errorf("item = %+v", item)
	}
	if err := item.Unshare(by, other, later); !errors.Is(err, ErrShareNotFound) {
		t.Errorf("unshared twice: %v", err)
	}
}

// The owning group uses the item, and a group it is shared with until its share expires.
func TestItemsAreUsableInTheirGroupsAndTheGroupsSharedWith(t *testing.T) {
	item := newTestItem(t)
	shared, _ := value.NewGroupID("group-b")
	stranger, _ := value.NewGroupID("group-c")
	at := now.Add(time.Hour)
	if err := item.Share(by, shared, &at, now); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		group value.GroupID
		at    time.Time
		want  bool
	}{
		{item.GroupID(), now.Add(48 * time.Hour), true},
		{shared, now.Add(time.Hour - time.Second), true},
		{shared, at, false},
		{stranger, now, false},
	} {
		if got := item.UsableIn(c.group, c.at); got != c.want {
			t.Errorf("UsableIn(%s, %v) = %v", c.group, c.at, got)
		}
	}
}

func TestShareRefusesTheOwnerAndAnExpiredShare(t *testing.T) {
	item := newTestItem(t)
	other, _ := value.NewGroupID("group-b")
	if err := item.Share(by, item.GroupID(), nil, now); !errors.Is(err, ErrShareWithOwner) {
		t.Errorf("owner: %v", err)
	}
	if err := item.Share(by, other, &now, now); !errors.Is(err, value.ErrShareAlreadyExpired) {
		t.Errorf("expired: %v", err)
	}
	if len(item.Events()) != 0 || item.SharesChanged() {
		t.Errorf("item = %+v", item)
	}
}

func TestReplaceKeepsTheFieldsOfTheKind(t *testing.T) {
	item := RestoreItem(ItemSnapshot{Kind: value.ItemKindPostgres, Version: 1, CreatedAt: now, UpdatedAt: now})
	token, _ := value.NewSecretFields(map[string]string{"token": "y"})
	var invalid *validation.Error
	if err := item.Replace(by, token, nil, now); !errors.As(err, &invalid) || item.Version() != 1 {
		t.Fatalf("Replace = %v, version %d", err, item.Version())
	}
	password, _ := value.NewSecretFields(map[string]string{"password": "y"})
	if err := item.Replace(by, password, nil, now); err != nil || item.Version() != 2 {
		t.Fatalf("Replace = %v, version %d", err, item.Version())
	}
}
