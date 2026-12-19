package model

import (
	"errors"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/value"
)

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
	if len(shares) != 1 || shares[0].Group != other || shares[0].ExpiresAt != nil || !shares[0].CreatedAt.Equal(later) {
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

func TestShareRefusesTheOwnerAndAnExpiredShare(t *testing.T) {
	item := newTestItem(t)
	other, _ := value.NewGroupID("group-b")
	if err := item.Share(by, item.GroupID(), nil, now); !errors.Is(err, ErrShareWithOwner) {
		t.Errorf("owner: %v", err)
	}
	if err := item.Share(by, other, &now, now); !errors.Is(err, ErrShareAlreadyExpired) {
		t.Errorf("expired: %v", err)
	}
	if len(item.Events()) != 0 || item.SharesChanged() {
		t.Errorf("item = %+v", item)
	}
}
