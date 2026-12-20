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

// FieldFormat is how a value of a field is written, besides being one of its options.
type FieldFormat struct{ value string }

var (
	FieldFormatText = FieldFormat{value: "text"}
	// FieldFormatPort: a TCP port, 1 to 65535, in decimal without a sign or leading zero.
	FieldFormatPort = FieldFormat{value: "port"}
)

func (f FieldFormat) String() string { return f.value }

// KindField is a field a kind requires. Its checks are its format and its options; the label, the
// description and the initial value are for people entering it.
type KindField struct {
	name    string
	label   string
	initial string
	options []string
	format  FieldFormat
}

func (f KindField) Name() string        { return f.name }
func (f KindField) Label() string       { return f.label }
func (f KindField) Initial() string     { return f.initial }
func (f KindField) Options() []string   { return slices.Clone(f.options) }
func (f KindField) Format() FieldFormat { return f.format }

var portNumber = regexp.MustCompile(`^[1-9][0-9]{0,4}$`)

// check takes a value that is not empty.
func (f KindField) check(s string) error {
	switch {
	case f.options != nil && !slices.Contains(f.options, s):
		return &Violation{Kind: KindNotOneOf}
	case f.format == FieldFormatPort && !portNumber.MatchString(s):
		return &Violation{Kind: KindInvalidFormat}
	case f.format == FieldFormatPort:
		if n, _ := strconv.Atoi(s); n > 65535 {
			return &Violation{Kind: KindInvalidFormat}
		}
	}
	return nil
}

func text(name, label string) KindField {
	return KindField{name: name, label: label, format: FieldFormatText}
}

type kindDefinition struct {
	label       string
	description string
	// fields is nil for a kind that takes any fields.
	fields *kindFields
}

// kindFields are the fields a kind requires, and the only ones it takes.
type kindFields struct {
	attributes []KindField
	secrets    []KindField
}

// kindOrder is the order the kinds are offered in.
var kindOrder = []ItemKind{ItemKindGeneric, ItemKindPostgres}

var kinds = map[ItemKind]kindDefinition{
	ItemKindGeneric: {label: "汎用", description: "欄を自由に決めます。ほかの種類に当てはまらないもの。"},
	ItemKindPostgres: {
		label:       "PostgreSQL",
		description: "データベースへの接続。",
		fields: &kindFields{
			attributes: []KindField{
				text("host", "ホスト名"),
				{name: "port", label: "ポート", initial: "5432", format: FieldFormatPort},
				text("database", "データベース"),
				text("username", "ユーザー名"),
				// The values of libpq's sslmode; the initial one checks the server's certificate and name.
				{name: "sslmode", label: "sslmode", initial: "verify-full", format: FieldFormatText,
					options: []string{"disable", "allow", "prefer", "require", "verify-ca", "verify-full"}},
			},
			secrets: []KindField{text("password", "パスワード")},
		},
	},
}

// ItemKinds returns every kind, in the order they are offered.
func ItemKinds() []ItemKind { return slices.Clone(kindOrder) }

// ParseItemKind reads a stored or requested kind; it refuses an unknown one.
func ParseItemKind(s string) (ItemKind, error) {
	kind := ItemKind{value: s}
	if _, ok := kinds[kind]; !ok {
		return ItemKind{}, ErrUnknownItemKind
	}
	return kind, nil
}

func (k ItemKind) String() string      { return k.value }
func (k ItemKind) Label() string       { return kinds[k].label }
func (k ItemKind) Description() string { return kinds[k].description }

// TakesAnyFields is true for a kind without fields of its own (generic).
func (k ItemKind) TakesAnyFields() bool { return kinds[k].fields == nil }

// AttributeFields and SecretFields are empty for a kind that takes any fields.
func (k ItemKind) AttributeFields() []KindField {
	if f := kinds[k].fields; f != nil {
		return slices.Clone(f.attributes)
	}
	return nil
}

func (k ItemKind) SecretFields() []KindField {
	if f := kinds[k].fields; f != nil {
		return slices.Clone(f.secrets)
	}
	return nil
}

// CheckAttributes refuses attributes the kind lacks (an empty one too) or does not take, naming
// them (attributes.port).
func (k ItemKind) CheckAttributes(attributes Attributes) error {
	if k.TakesAnyFields() {
		return nil
	}
	return checkFields("attributes", k.AttributeFields(), attributes.Map())
}

// CheckSecrets refuses secret fields the kind lacks or does not take, naming them
// (secrets.password) but never carrying the values.
func (k ItemKind) CheckSecrets(secrets SecretFields) error {
	if k.TakesAnyFields() {
		return nil
	}
	return checkFields("secrets", k.SecretFields(), secrets.Reveal())
}

func checkFields(list string, fields []KindField, given map[string]string) error {
	var v Violations
	for _, field := range fields {
		value := given[field.name]
		if value == "" {
			v.Add(list+"."+field.name, &Violation{Kind: KindTooShort, Min: 1})
			continue
		}
		v.Add(list+"."+field.name, field.check(value))
	}
	for _, name := range slices.Sorted(maps.Keys(given)) {
		if !slices.ContainsFunc(fields, func(f KindField) bool { return f.name == name }) {
			v.Add(list+"."+name, &Violation{Kind: KindNotOneOf})
		}
	}
	return v.Err()
}
