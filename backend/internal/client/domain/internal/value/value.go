// Package value holds the client context's value objects and the errors for invalid values.
// It must not import other packages under domain/internal.
package value

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

var ErrInvalidAPIID = errors.New("API の ID が正しくありません")

// APIIDPrefix and APIIDRandomLength give IDs of "api-" and 8 letters or digits.
const (
	APIIDPrefix       = "api-"
	APIIDRandomLength = 8
	apiIDMaxLength    = 64
)

// APIID is "api-" followed by letters or digits. IDs are issued by the repository. It is not the
// identifier: tokens never carry it.
type APIID struct{ value string }

// SelfAPIID is the auth app's own API (ADR-025 §4).
var SelfAPIID = APIID{value: "api-selfauth"}

func NewAPIID(s string) (APIID, error) {
	rest, ok := strings.CutPrefix(s, APIIDPrefix)
	if !ok || rest == "" || len(s) > apiIDMaxLength || !alphanumeric(rest) {
		return APIID{}, ErrInvalidAPIID
	}
	return APIID{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAPIID(s string) APIID { return APIID{value: s} }

func (id APIID) String() string { return id.value }

func (id APIID) IsZero() bool { return id.value == "" }

func alphanumeric(s string) bool {
	for _, r := range s {
		if !('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9') {
			return false
		}
	}
	return true
}

// Schemes are the URL schemes an identifier may have.
type Schemes struct{ http bool }

var (
	HTTPSOnly = Schemes{}
	// HTTPOrHTTPS is for development, or where ALLOW_HTTP_URLS allows http.
	HTTPOrHTTPS = Schemes{http: true}
)

// Identifier is the aud of the tokens for the API (ADR-025 §2). Receivers compare it as a string;
// it changes only with ISSUER_URL (ADR-026 §6).
type Identifier struct{ value string }

// IdentifierMaxLength keeps the aud of a token short.
const IdentifierMaxLength = 200

// NewIdentifier follows ADR-025 §2: an absolute https URL (http only with HTTPOrHTTPS) with a host,
// without user info, query, fragment or a trailing slash.
func NewIdentifier(s string, schemes Schemes) (Identifier, error) {
	if utf8.RuneCountInString(s) > IdentifierMaxLength {
		return Identifier{}, &Violation{Kind: KindTooLong, Max: IdentifierMaxLength}
	}
	u, err := url.Parse(s)
	if err != nil ||
		u.Scheme != "https" && !(schemes.http && u.Scheme == "http") ||
		u.Host == "" || u.User != nil ||
		u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(s, "#") ||
		strings.HasSuffix(s, "/") {
		return Identifier{}, &Violation{Kind: KindInvalidFormat}
	}
	return Identifier{value: s}, nil
}

// APIIdentifier issues the identifier of an API from ISSUER_URL (ADR-026 §6): <ISSUER_URL>/apis/<ID>,
// and <ISSUER_URL>/api for the auth app's own API. issuerURL has no trailing slash.
func APIIdentifier(issuerURL string, id APIID, schemes Schemes) (Identifier, error) {
	if id == SelfAPIID {
		return NewIdentifier(issuerURL+"/api", schemes)
	}
	return NewIdentifier(issuerURL+"/apis/"+id.String(), schemes)
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreIdentifier(s string) Identifier { return Identifier{value: s} }

func (i Identifier) String() string { return i.value }

func (i Identifier) IsZero() bool { return i.value == "" }

const APINameMaxLength = 64

// APIName is what people see; it need not be unique.
type APIName struct{ value string }

func NewAPIName(s string) (APIName, error) {
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return APIName{}, &Violation{Kind: KindTooShort, Min: 1}
	case n > APINameMaxLength:
		return APIName{}, &Violation{Kind: KindTooLong, Max: APINameMaxLength}
	}
	return APIName{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAPIName(s string) APIName { return APIName{value: s} }

func (n APIName) String() string { return n.value }

const DescriptionMaxLength = 200

// Description may be empty.
type Description struct{ value string }

func NewDescription(s string) (Description, error) {
	if utf8.RuneCountInString(s) > DescriptionMaxLength {
		return Description{}, &Violation{Kind: KindTooLong, Max: DescriptionMaxLength}
	}
	return Description{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreDescription(s string) Description { return Description{value: s} }

func (d Description) String() string { return d.value }

const ScopeNameMaxLength = 64

// scopeName is ADR-025 §3: characters that need no escaping in a space-separated scope or a URL.
var scopeName = regexp.MustCompile(`^[a-z][a-z0-9_.:-]*$`)

type ScopeName struct{ value string }

func NewScopeName(s string) (ScopeName, error) {
	switch {
	case len(s) > ScopeNameMaxLength:
		return ScopeName{}, &Violation{Kind: KindTooLong, Max: ScopeNameMaxLength}
	case !scopeName.MatchString(s):
		return ScopeName{}, &Violation{Kind: KindInvalidFormat}
	}
	return ScopeName{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreScopeName(s string) ScopeName { return ScopeName{value: s} }

func (n ScopeName) String() string { return n.value }

// Scope is a range of an API's operations that a token may carry.
type Scope struct {
	name        ScopeName
	description Description
}

func NewScope(name ScopeName, description Description) Scope {
	return Scope{name: name, description: description}
}

func (s Scope) Name() ScopeName { return s.name }

func (s Scope) Description() Description { return s.description }

// ScopeNames are the names of scopes, in order.
func ScopeNames(scopes []Scope) []string {
	names := make([]string, len(scopes))
	for i, scope := range scopes {
		names[i] = scope.name.String()
	}
	return names
}
