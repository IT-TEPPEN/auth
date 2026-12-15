package value

import (
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"regexp"
	"slices"
	"unicode/utf8"
)

var ErrUnknownItemKind = errors.New("知らない種類です")

// ItemKind decides which fields an item has and which of them are secret (ADR-016 §2). Kinds are
// defined in code; generic takes any fields.
type ItemKind struct{ value string }

var ItemKindGeneric = ItemKind{value: "generic"}

// ParseItemKind reads a stored or requested kind; it refuses an unknown one.
func ParseItemKind(s string) (ItemKind, error) {
	if s == ItemKindGeneric.value {
		return ItemKindGeneric, nil
	}
	return ItemKind{}, ErrUnknownItemKind
}

func (k ItemKind) String() string { return k.value }

const FieldNameMaxLength = 64

// fieldName needs no escaping in JSON, a URL query or a dotted error field (secrets.password).
var fieldName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func checkFieldName(s string) error {
	if len(s) > FieldNameMaxLength {
		return &Violation{Kind: KindTooLong, Max: FieldNameMaxLength}
	}
	if !fieldName.MatchString(s) {
		return &Violation{Kind: KindInvalidFormat}
	}
	return nil
}

const (
	MaxAttributes           = 32
	AttributeValueMaxLength = 1000
)

// Attributes are the fields of an item that are not secret (host, user name, scope...): they are
// listed, searched and shown. They are kept as canonical JSON, so that two equal sets compare equal.
type Attributes struct{ encoded string }

// NewAttributes checks the names and values; violations are named after the field
// (attributes.host).
func NewAttributes(fields map[string]string) (Attributes, error) {
	var v Violations
	if len(fields) > MaxAttributes {
		v.Add("attributes", &Violation{Kind: KindTooLong, Max: MaxAttributes})
	}
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		field := fields[name]
		v.Add("attributes."+name, checkFieldName(name))
		switch {
		case !utf8.ValidString(field):
			v.Add("attributes."+name, &Violation{Kind: KindInvalidFormat})
		case utf8.RuneCountInString(field) > AttributeValueMaxLength:
			v.Add("attributes."+name, &Violation{Kind: KindTooLong, Max: AttributeValueMaxLength})
		}
	}
	if err := v.Err(); err != nil {
		return Attributes{}, err
	}
	return Attributes{encoded: encode(fields)}, nil
}

// RestoreAttributes takes stored JSON and makes it canonical again (jsonb orders keys its own way).
// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAttributes(encoded string) Attributes {
	return Attributes{encoded: encode(decode(encoded))}
}

// Map returns a copy of the fields.
func (a Attributes) Map() map[string]string { return decode(a.encoded) }

// JSON is the canonical JSON, to store.
func (a Attributes) JSON() string { return a.encoded }

const (
	MaxSecretFields = 16
	// SecretsMaxBytes bounds the sum of the secret values, enough for a key with its certificate chain.
	SecretsMaxBytes = 64 * 1024
)

// SecretFields are the secret fields of an item (token, password, private key...). They are sealed
// before they are stored and never shown to people (ADR-016 §6): printing, encoding or logging them
// gives [REDACTED] (ADR-012).
type SecretFields struct{ encoded string }

// NewSecretFields needs at least one field, and no empty value; violations name the field
// (secrets.password) but never carry the value.
func NewSecretFields(fields map[string]string) (SecretFields, error) {
	var v Violations
	switch {
	case len(fields) == 0:
		v.Add("secrets", &Violation{Kind: KindTooShort, Min: 1})
	case len(fields) > MaxSecretFields:
		v.Add("secrets", &Violation{Kind: KindTooLong, Max: MaxSecretFields})
	}
	size := 0
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		field := fields[name]
		v.Add("secrets."+name, checkFieldName(name))
		switch {
		case field == "":
			v.Add("secrets."+name, &Violation{Kind: KindTooShort, Min: 1})
		// JSON would replace invalid bytes silently and change the secret: binary values come in base64.
		case !utf8.ValidString(field):
			v.Add("secrets."+name, &Violation{Kind: KindInvalidFormat})
		}
		size += len(field)
	}
	if size > SecretsMaxBytes {
		v.Add("secrets", &Violation{Kind: KindTooLong, Max: SecretsMaxBytes})
	}
	if err := v.Err(); err != nil {
		return SecretFields{}, err
	}
	return SecretFields{encoded: encode(fields)}, nil
}

// RestoreSecretFields takes the canonical JSON that was sealed. Restore... skips validation; only
// this context's domain and infra may call it (checked by archtest).
func RestoreSecretFields(encoded []byte) SecretFields { return SecretFields{encoded: string(encoded)} }

// Reveal returns a copy of the fields, where they are really needed: to seal them, or to hand them
// to a caller allowed to take them out.
func (s SecretFields) Reveal() map[string]string { return decode(s.encoded) }

// Plaintext is the canonical JSON, to seal.
func (s SecretFields) Plaintext() []byte { return []byte(s.encoded) }

func (s SecretFields) IsZero() bool { return s.encoded == "" }

const redacted = "[REDACTED]"

func (s SecretFields) String() string               { return redacted }
func (s SecretFields) GoString() string             { return redacted }
func (s SecretFields) LogValue() slog.Value         { return slog.StringValue(redacted) }
func (s SecretFields) MarshalJSON() ([]byte, error) { return []byte(`"` + redacted + `"`), nil }

// encode gives canonical JSON: encoding/json sorts map keys.
func encode(fields map[string]string) string {
	if fields == nil {
		fields = map[string]string{}
	}
	b, _ := json.Marshal(fields) // a map of valid UTF-8 strings always encodes
	return string(b)
}

func decode(encoded string) map[string]string {
	fields := map[string]string{}
	if encoded != "" {
		_ = json.Unmarshal([]byte(encoded), &fields) // only canonical JSON made by encode is kept
	}
	return fields
}
