package value

import (
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
)

var ErrUnknownItemKind = errors.New("知らない種類です")

// ItemKind decides which fields an item has and which of them are secret (ADR-016 §2). Kinds are
// defined in code; generic takes any fields.
type ItemKind struct{ value string }

var (
	ItemKindGeneric  = ItemKind{value: "generic"}
	ItemKindPostgres = ItemKind{value: "db:postgres"}
)

// kindFields are the fields a kind requires, and the only ones it takes. Each attribute has its
// check of a value that is not empty.
type kindFields struct {
	attributes map[string]func(string) error
	secrets    []string
}

// kinds holds every kind; generic has no kindFields.
var kinds = map[ItemKind]*kindFields{
	ItemKindGeneric: nil,
	ItemKindPostgres: {
		attributes: map[string]func(string) error{
			"host":     anyValue,
			"port":     portNumber,
			"database": anyValue,
			"username": anyValue,
			// The values of libpq's sslmode.
			"sslmode": oneOf("disable", "allow", "prefer", "require", "verify-ca", "verify-full"),
		},
		secrets: []string{"password"},
	},
}

// ParseItemKind reads a stored or requested kind; it refuses an unknown one.
func ParseItemKind(s string) (ItemKind, error) {
	kind := ItemKind{value: s}
	if _, ok := kinds[kind]; !ok {
		return ItemKind{}, ErrUnknownItemKind
	}
	return kind, nil
}

func (k ItemKind) String() string { return k.value }

// CheckAttributes refuses attributes the kind lacks (an empty one too) or does not take, naming
// them (attributes.port).
func (k ItemKind) CheckAttributes(attributes Attributes) error {
	fields := kinds[k]
	if fields == nil {
		return nil
	}
	var v Violations
	given := attributes.Map()
	for _, name := range slices.Sorted(maps.Keys(fields.attributes)) {
		field := given[name]
		if field == "" {
			v.Add("attributes."+name, &Violation{Kind: KindTooShort, Min: 1})
			continue
		}
		v.Add("attributes."+name, fields.attributes[name](field))
	}
	for _, name := range slices.Sorted(maps.Keys(given)) {
		if _, ok := fields.attributes[name]; !ok {
			v.Add("attributes."+name, &Violation{Kind: KindNotOneOf})
		}
	}
	return v.Err()
}

// CheckSecrets refuses secret fields the kind lacks or does not take, naming them
// (secrets.password) but never carrying the values.
func (k ItemKind) CheckSecrets(secrets SecretFields) error {
	fields := kinds[k]
	if fields == nil {
		return nil
	}
	var v Violations
	given := secrets.Reveal()
	for _, name := range fields.secrets {
		if _, ok := given[name]; !ok {
			v.Add("secrets."+name, &Violation{Kind: KindTooShort, Min: 1})
		}
	}
	for _, name := range slices.Sorted(maps.Keys(given)) {
		if !slices.Contains(fields.secrets, name) {
			v.Add("secrets."+name, &Violation{Kind: KindNotOneOf})
		}
	}
	return v.Err()
}

func anyValue(string) error { return nil }

var digits = regexp.MustCompile(`^[1-9][0-9]{0,4}$`)

func portNumber(s string) error {
	if !digits.MatchString(s) {
		return &Violation{Kind: KindInvalidFormat}
	}
	if n, _ := strconv.Atoi(s); n > 65535 {
		return &Violation{Kind: KindInvalidFormat}
	}
	return nil
}

func oneOf(allowed ...string) func(string) error {
	return func(s string) error {
		if !slices.Contains(allowed, s) {
			return &Violation{Kind: KindNotOneOf}
		}
		return nil
	}
}
