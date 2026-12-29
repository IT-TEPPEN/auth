package value

import (
	"encoding/base64"
	"errors"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

var ErrUnknownItemKind = errors.New("知らない種類です")

// ItemKind decides which fields an item has and which of them are secret (ADR-016 §2). Kinds are
// defined in code; generic takes any fields.
type ItemKind struct{ value string }

var (
	ItemKindGeneric       = ItemKind{value: "generic"}
	ItemKindPostgres      = ItemKind{value: "db:postgres"}
	ItemKindGitLabToken   = ItemKind{value: "gitlab:project_token"}
	ItemKindSSHPrivateKey = ItemKind{value: "ssh:private_key"}
	ItemKindSSHPassword   = ItemKind{value: "ssh:password"}
)

// FieldFormat is how a value of a field is written, besides being one of its options.
type FieldFormat struct{ value string }

var (
	FieldFormatText = FieldFormat{value: "text"}
	// FieldFormatPort: a TCP port, 1 to 65535, in decimal without a sign or leading zero.
	FieldFormatPort = FieldFormat{value: "port"}
	// FieldFormatPositiveInteger: in decimal without a sign or leading zero.
	FieldFormatPositiveInteger = FieldFormat{value: "positive_integer"}
	// FieldFormatURL: an http or https URL with a host, maybe a port and a path; no user, query or
	// fragment.
	FieldFormatURL = FieldFormat{value: "url"}
	// FieldFormatSSHPublicKey: an OpenSSH public key, its type and its base64 (a comment after them is
	// dropped). Only its shape is checked here: the use cases have the key itself read.
	FieldFormatSSHPublicKey = FieldFormat{value: "ssh_public_key"}
	// FieldFormatSSHPrivateKey: a private key as ssh-keygen writes it. The use cases have it opened,
	// with the passphrase its field names.
	FieldFormatSSHPrivateKey = FieldFormat{value: "ssh_private_key"}
)

func (f FieldFormat) String() string { return f.value }

// KindField is a field of a kind. Its checks are whether it is required, its format and its
// options; the label and the initial value are for people entering it.
type KindField struct {
	name     string
	label    string
	optional bool
	initial  string
	options  []string
	// multiple: the value is some of the options, separated by commas.
	multiple bool
	format   FieldFormat
	// passphrase names the field that holds the passphrase of a private key.
	passphrase string
}

func (f KindField) Name() string        { return f.name }
func (f KindField) Label() string       { return f.label }
func (f KindField) Required() bool      { return !f.optional }
func (f KindField) Initial() string     { return f.initial }
func (f KindField) Options() []string   { return slices.Clone(f.options) }
func (f KindField) Multiple() bool      { return f.multiple }
func (f KindField) Format() FieldFormat { return f.format }

// Passphrase names the field that holds the passphrase of a private key, if any.
func (f KindField) Passphrase() string { return f.passphrase }

var decimal = regexp.MustCompile(`^[1-9][0-9]*$`)

// canonical checks a value that is not empty. It returns the value to keep: for a multiple field,
// the options chosen without spaces, in the order of the options.
func (f KindField) canonical(s string) (string, error) {
	if f.multiple {
		return f.canonicalList(s)
	}
	if f.format == FieldFormatSSHPublicKey {
		return canonicalPublicKey(s)
	}
	switch {
	case f.options != nil && !slices.Contains(f.options, s):
		return "", &validation.Violation{Kind: validation.KindNotOneOf}
	case f.format == FieldFormatPort && !isPort(s),
		f.format == FieldFormatPositiveInteger && !decimal.MatchString(s),
		f.format == FieldFormatURL && !isURL(s):
		return "", &validation.Violation{Kind: validation.KindInvalidFormat}
	}
	return s, nil
}

func (f KindField) canonicalList(s string) (string, error) {
	chosen := map[string]bool{}
	for _, option := range strings.Split(s, ",") {
		option = strings.TrimSpace(option)
		switch {
		case !slices.Contains(f.options, option):
			return "", &validation.Violation{Kind: validation.KindNotOneOf}
		case chosen[option]:
			return "", &validation.Violation{Kind: validation.KindDuplicate}
		}
		chosen[option] = true
	}
	return strings.Join(slices.DeleteFunc(slices.Clone(f.options), func(o string) bool { return !chosen[o] }), ","), nil
}

func canonicalPublicKey(s string) (string, error) {
	parts := strings.Fields(s)
	if len(parts) < 2 {
		return "", &validation.Violation{Kind: validation.KindInvalidFormat}
	}
	if _, err := base64.StdEncoding.DecodeString(parts[1]); err != nil {
		return "", &validation.Violation{Kind: validation.KindInvalidFormat}
	}
	return parts[0] + " " + parts[1], nil
}

func isPort(s string) bool {
	n, err := strconv.Atoi(s)
	return decimal.MatchString(s) && err == nil && n <= 65535
}

func isURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil &&
		!strings.ContainsAny(s, "?#")
}

func text(name, label string) KindField {
	return KindField{name: name, label: label, format: FieldFormatText}
}

type kindDefinition struct {
	label       string
	description string
	// fields is nil for a kind that takes any fields.
	fields *kindFields
	// rotatable: the secret can replace itself downstream (ADR-016 §9).
	rotatable bool
}

// kindFields are the fields of a kind: those required must be there, and no other field is taken.
type kindFields struct {
	attributes []KindField
	secrets    []KindField
}

// kindOrder is the order the kinds are offered in.
var kindOrder = []ItemKind{ItemKindGeneric, ItemKindPostgres, ItemKindGitLabToken, ItemKindSSHPrivateKey, ItemKindSSHPassword}

// sshAttributes are those of both SSH kinds. The host key lets the one connecting check it reaches
// the server meant (ADR-016 §2).
func sshAttributes() []KindField {
	return []KindField{
		text("host", "ホスト名"),
		{name: "port", label: "ポート", initial: "22", format: FieldFormatPort},
		text("username", "ユーザー名"),
		{name: "host_key", label: "ホスト鍵", format: FieldFormatSSHPublicKey},
	}
}

var kinds = map[ItemKind]kindDefinition{
	ItemKindGeneric: {label: "汎用", description: "欄を自由に決めます。ほかの種類に当てはまらないもの。"},
	ItemKindPostgres: {
		label:       "PostgreSQL",
		description: "データベースへの接続。",
		rotatable:   true,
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
	ItemKindGitLabToken: {
		label:       "GitLab のプロジェクトアクセストークン",
		description: "GitLab のプロジェクトに入るトークン。",
		fields: &kindFields{
			attributes: []KindField{
				{name: "url", label: "GitLab の URL", format: FieldFormatURL},
				// The id stays when the project is renamed or moved; the path is for people to read.
				{name: "project_id", label: "プロジェクト ID", format: FieldFormatPositiveInteger},
				{name: "project_path", label: "プロジェクトのパス", optional: true, format: FieldFormatText},
				// The scopes and roles of GitLab 17.11's project access tokens.
				{name: "scopes", label: "範囲", multiple: true, format: FieldFormatText, options: []string{
					"api", "read_api", "read_registry", "write_registry", "read_repository", "write_repository",
					"create_runner", "manage_runner", "ai_features", "k8s_proxy", "self_rotate",
				}},
				{name: "role", label: "役割", format: FieldFormatText,
					options: []string{"Guest", "Planner", "Reporter", "Developer", "Maintainer", "Owner"}},
			},
			secrets: []KindField{text("token", "トークン")},
		},
	},
	ItemKindSSHPrivateKey: {
		label:       "SSH（秘密鍵）",
		description: "サーバーへの SSH 接続。秘密鍵で入ります。",
		fields: &kindFields{
			attributes: sshAttributes(),
			secrets: []KindField{
				{name: "private_key", label: "秘密鍵", format: FieldFormatSSHPrivateKey, passphrase: "passphrase"},
				{name: "passphrase", label: "パスフレーズ", optional: true, format: FieldFormatText},
			},
		},
	},
	ItemKindSSHPassword: {
		label:       "SSH（パスワード）",
		description: "サーバーへの SSH 接続。パスワードで入ります。",
		fields:      &kindFields{attributes: sshAttributes(), secrets: []KindField{text("password", "パスワード")}},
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

// Rotatable tells whether the auth app can have a secret of the kind replace itself downstream.
func (k ItemKind) Rotatable() bool { return kinds[k].rotatable }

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

// ValidateAttributes refuses attributes the kind lacks (an empty one too) or does not take, naming
// them (attributes.port). It returns them as they are kept: see KindField.canonical.
func (k ItemKind) ValidateAttributes(attributes Attributes) (Attributes, error) {
	if k.TakesAnyFields() {
		return attributes, nil
	}
	kept, err := validateFields("attributes", k.AttributeFields(), attributes.Map(), true)
	if err != nil {
		return Attributes{}, err
	}
	return Attributes{encoded: encode(kept)}, nil
}

// CheckSecrets refuses secret fields the kind lacks or does not take, naming them
// (secrets.password) but never carrying the values. Secret fields are kept as they are given.
func (k ItemKind) CheckSecrets(secrets SecretFields) error {
	if k.TakesAnyFields() {
		return nil
	}
	_, err := validateFields("secrets", k.SecretFields(), secrets.Reveal(), true)
	return err
}

func validateFields(list string, fields []KindField, given map[string]string, requireAll bool) (map[string]string, error) {
	var v validation.Violations
	kept := map[string]string{}
	for _, field := range fields {
		value := given[field.name]
		if value == "" {
			if requireAll && field.Required() {
				v.Add(list+"."+field.name, &validation.Violation{Kind: validation.KindTooShort, Min: 1})
			}
			continue
		}
		canonical, err := field.canonical(value)
		v.Add(list+"."+field.name, err)
		kept[field.name] = canonical
	}
	for _, name := range slices.Sorted(maps.Keys(given)) {
		if !slices.ContainsFunc(fields, func(f KindField) bool { return f.name == name }) {
			v.Add(list+"."+name, &validation.Violation{Kind: validation.KindNotOneOf})
		}
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	return kept, nil
}
