// Package value holds the client context's value objects and the errors for invalid values.
// It must not import other packages under domain/internal.
package value

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

var ErrInvalidAPIID = errors.New("API の ID が正しくありません")

// APIIDPrefix and APIIDRandomLength give IDs of "api-" and 8 letters or digits.
const (
	APIIDPrefix       = "api-"
	APIIDRandomLength = 8
	apiIDMaxLength    = 64
)

// APIID is "api-" followed by letters or digits. IDs are issued by the repository. Tokens carry it
// only as part of the identifier (IssuerURL).
type APIID struct{ value string }

var (
	// SelfAPIID is the auth app's API of people, organizations and sites (ADR-025 §4).
	SelfAPIID = APIID{value: "api-selfauth"}
	// SecretsAPIID is the API of the secrets service (ADR-016 §8), also the auth app's own.
	SecretsAPIID = APIID{value: "api-secrets"}
)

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

// Identifier is the aud of the tokens for the API (ADR-025 §2). Receivers compare it as a string.
// It is built from ISSUER_URL and the API's ID (IssuerURL), not stored: it changes with ISSUER_URL.
type Identifier struct{ value string }

// IdentifierMaxLength keeps the aud of a token short.
const IdentifierMaxLength = 200

// NewIdentifier follows ADR-025 §2: an absolute https URL (http only with HTTPOrHTTPS) with a host,
// without user info, query, fragment or a trailing slash.
func NewIdentifier(s string, schemes Schemes) (Identifier, error) {
	if utf8.RuneCountInString(s) > IdentifierMaxLength {
		return Identifier{}, &validation.Violation{Kind: validation.KindTooLong, Max: IdentifierMaxLength}
	}
	u, err := url.Parse(s)
	if err != nil ||
		u.Scheme != "https" && !(schemes.http && u.Scheme == "http") ||
		u.Host == "" || u.User != nil ||
		u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(s, "#") ||
		strings.HasSuffix(s, "/") {
		return Identifier{}, &validation.Violation{Kind: validation.KindInvalidFormat}
	}
	return Identifier{value: s}, nil
}

// IssuerURL is ISSUER_URL as the base of the API identifiers (ADR-026 §6).
type IssuerURL struct{ value string }

// longestAPIPath is the longest path NewIssuerURL makes room for.
var longestAPIPath = "/apis/" + strings.Repeat("a", apiIDMaxLength)

// NewIssuerURL takes ISSUER_URL; every identifier built from it is valid.
func NewIssuerURL(s string, schemes Schemes) (IssuerURL, error) {
	if _, err := NewIdentifier(s, schemes); err != nil {
		return IssuerURL{}, err
	}
	if _, err := NewIdentifier(s+longestAPIPath, schemes); err != nil {
		return IssuerURL{}, err
	}
	return IssuerURL{value: s}, nil
}

func (u IssuerURL) String() string { return u.value }

// APIIdentifier is <ISSUER_URL>/apis/<ID>, and <ISSUER_URL>/api for the auth app's own API.
func (u IssuerURL) APIIdentifier(id APIID) Identifier {
	if id == SelfAPIID {
		return Identifier{value: u.value + "/api"}
	}
	return Identifier{value: u.value + "/apis/" + id.String()}
}

// APIOf is the reverse of APIIdentifier; it reports false for a string that no API's identifier is.
func (u IssuerURL) APIOf(identifier string) (APIID, bool) {
	if identifier == u.APIIdentifier(SelfAPIID).value {
		return SelfAPIID, true
	}
	rest, ok := strings.CutPrefix(identifier, u.value+"/apis/")
	id, err := NewAPIID(rest)
	if !ok || err != nil || u.APIIdentifier(id).value != identifier {
		return APIID{}, false
	}
	return id, true
}

func (i Identifier) String() string { return i.value }

func (i Identifier) IsZero() bool { return i.value == "" }

const APINameMaxLength = 64

// APIName is what people see; it need not be unique.
type APIName struct{ value string }

func NewAPIName(s string) (APIName, error) {
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return APIName{}, &validation.Violation{Kind: validation.KindTooShort, Min: 1}
	case n > APINameMaxLength:
		return APIName{}, &validation.Violation{Kind: validation.KindTooLong, Max: APINameMaxLength}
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
		return Description{}, &validation.Violation{Kind: validation.KindTooLong, Max: DescriptionMaxLength}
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
		return ScopeName{}, &validation.Violation{Kind: validation.KindTooLong, Max: ScopeNameMaxLength}
	case !scopeName.MatchString(s):
		return ScopeName{}, &validation.Violation{Kind: validation.KindInvalidFormat}
	}
	return ScopeName{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreScopeName(s string) ScopeName { return ScopeName{value: s} }

// OfflineAccess asks for a refresh token that lasts while the person is away, by which the app
// acts on their behalf (ADR-027 §6). It is no scope of an API.
var OfflineAccess = ScopeName{value: "offline_access"}

func (n ScopeName) String() string { return n.value }

// Scope is a range of an API's operations that a token may carry.
type Scope struct {
	name        ScopeName
	description Description
	grantPolicy GrantPolicy
}

func NewScope(name ScopeName, description Description, grantPolicy GrantPolicy) Scope {
	return Scope{name: name, description: description, grantPolicy: grantPolicy}
}

func (s Scope) Name() ScopeName { return s.name }

func (s Scope) Description() Description { return s.description }

// GrantPolicy is how an app gets the scope (ADR-026 §4).
func (s Scope) GrantPolicy() GrantPolicy { return s.grantPolicy }

// ScopeNamesOf are the names of the scopes granted by policy, in order.
func ScopeNamesOf(scopes []Scope, policy GrantPolicy) []string {
	names := make([]string, 0)
	for _, scope := range scopes {
		if scope.grantPolicy == policy {
			names = append(names, scope.name.String())
		}
	}
	return names
}

// ScopeNames are the names of scopes, in order.
func ScopeNames(scopes []Scope) []string {
	names := make([]string, len(scopes))
	for i, scope := range scopes {
		names[i] = scope.name.String()
	}
	return names
}
