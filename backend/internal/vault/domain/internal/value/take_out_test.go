package value

import (
	"errors"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

func attributes(t *testing.T, fields map[string]string) Attributes {
	t.Helper()
	a, err := NewAttributes(fields)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// A condition names some attributes, compared as the kind keeps them.
func TestTakeOutConditionsMatchSomeAttributes(t *testing.T) {
	condition, err := NewTakeOutCondition(ItemKindPostgres, attributes(t, map[string]string{"host": "db.internal", "database": "pay"}))
	if err != nil {
		t.Fatal(err)
	}
	item := attributes(t, map[string]string{"host": "db.internal", "port": "5432", "database": "pay", "username": "app", "sslmode": "verify-full"})
	for name, c := range map[string]struct {
		kind       ItemKind
		attributes Attributes
		want       bool
	}{
		"every attribute named":  {ItemKindPostgres, item, true},
		"another value":          {ItemKindPostgres, attributes(t, map[string]string{"host": "db.internal", "database": "stock"}), false},
		"an attribute missing":   {ItemKindPostgres, attributes(t, map[string]string{"host": "db.internal"}), false},
		"another kind":           {ItemKindGeneric, item, false},
		"in another letter case": {ItemKindPostgres, attributes(t, map[string]string{"host": "DB.internal", "database": "pay"}), false},
	} {
		if got := condition.Matches(c.kind, c.attributes); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}

	kindOnly, err := NewTakeOutCondition(ItemKindGeneric, Attributes{})
	if err != nil || !kindOnly.Matches(ItemKindGeneric, attributes(t, map[string]string{"url": "https://pay.example"})) {
		t.Errorf("a kind alone: %v", err)
	}
}

func TestTakeOutConditionsRefuseWhatNoItemKeeps(t *testing.T) {
	for name, c := range map[string]struct {
		kind  ItemKind
		given map[string]string
		field string
	}{
		"an empty value":                 {ItemKindGeneric, map[string]string{"url": ""}, "attributes.url"},
		"an attribute the kind lacks":    {ItemKindPostgres, map[string]string{"url": "x"}, "attributes.url"},
		"a value the kind does not take": {ItemKindPostgres, map[string]string{"port": "0"}, "attributes.port"},
	} {
		_, err := NewTakeOutCondition(c.kind, attributes(t, c.given))
		var invalid *validation.Error
		if !errors.As(err, &invalid) || invalid.Fields[0].Field != c.field {
			t.Errorf("%s: %v", name, err)
		}
	}
}
