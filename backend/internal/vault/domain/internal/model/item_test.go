package model

import (
	"errors"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/value"
)

var now = time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)

func values(t *testing.T, expiresAt *time.Time) value.ItemValues {
	t.Helper()
	v, err := value.ValidateItem(value.ItemInput{
		GroupID: "group-a", Kind: "generic", Name: "a", Usage: "mediated",
		Secrets: map[string]string{"token": "x"}, ExpiresAt: expiresAt,
	})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestNewItemIsActiveWithItsFirstVersion(t *testing.T) {
	id, _ := value.NewItemID("secret-12345678")
	item, err := NewItem(id, values(t, nil), now)
	if err != nil {
		t.Fatal(err)
	}
	if item.Status() != value.StatusActive || item.Version() != 1 || item.ExpiresAt() != nil {
		t.Errorf("item = %+v", item)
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
		if _, err := NewItem(id, values(t, &at), now); !errors.Is(err, ErrAlreadyExpired) {
			t.Errorf("%v: %v", at, err)
		}
	}
	later := now.Add(time.Hour)
	if _, err := NewItem(id, values(t, &later), now); err != nil {
		t.Error(err)
	}
}

func TestNewItemNeedsItsValues(t *testing.T) {
	id, _ := value.NewItemID("secret-12345678")
	if _, err := NewItem(value.ItemID{}, values(t, nil), now); !errors.Is(err, value.ErrInvalidItemID) {
		t.Errorf("no ID: %v", err)
	}
	if _, err := NewItem(id, value.ItemValues{}, now); !errors.Is(err, ErrMissingValues) {
		t.Errorf("no values: %v", err)
	}
}
