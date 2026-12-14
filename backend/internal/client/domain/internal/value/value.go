// Package value holds the client context's value objects and the errors for invalid values.
// It must not import other packages under domain/internal.
package value

import (
	"errors"
	"fmt"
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

var ErrInvalidIdentifier = errors.New("API の識別子が正しくありません")

// Schemes are the URL schemes an identifier may have.
type Schemes struct{ http bool }

var (
	HTTPSOnly = Schemes{}
	// HTTPOrHTTPS is for development (APP_ENV=development) only.
	HTTPOrHTTPS = Schemes{http: true}
)

// Identifier is the aud of the tokens for the API (ADR-025 §2). Receivers compare it as a string,
// so it is never changed once registered.
type Identifier struct{ value string }

func NewIdentifier(s string, schemes Schemes) (Identifier, error) {
	u, err := url.Parse(s)
	if err != nil {
		return Identifier{}, fmt.Errorf("%w: %w", ErrInvalidIdentifier, err)
	}
	switch {
	case u.Scheme != "https" && !(schemes.http && u.Scheme == "http"):
		return Identifier{}, fmt.Errorf("%w: https の URL にしてください", ErrInvalidIdentifier)
	case u.Host == "" || u.User != nil:
		return Identifier{}, fmt.Errorf("%w: ホスト名を書き、ユーザー名などは付けないでください", ErrInvalidIdentifier)
	case u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(s, "#"):
		return Identifier{}, fmt.Errorf("%w: クエリやフラグメントは付けないでください", ErrInvalidIdentifier)
	case strings.HasSuffix(s, "/"):
		return Identifier{}, fmt.Errorf("%w: 末尾の / は付けないでください", ErrInvalidIdentifier)
	}
	return Identifier{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreIdentifier(s string) Identifier { return Identifier{value: s} }

func (i Identifier) String() string { return i.value }

func (i Identifier) IsZero() bool { return i.value == "" }

var ErrInvalidAPIName = errors.New("API の名前は 1〜64 文字にしてください")

const apiNameMaxLength = 64

// APIName is what people see; it need not be unique.
type APIName struct{ value string }

func NewAPIName(s string) (APIName, error) {
	if n := utf8.RuneCountInString(s); n == 0 || n > apiNameMaxLength {
		return APIName{}, ErrInvalidAPIName
	}
	return APIName{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAPIName(s string) APIName { return APIName{value: s} }

func (n APIName) String() string { return n.value }

var ErrInvalidDescription = errors.New("説明は 200 文字までにしてください")

const descriptionMaxLength = 200

// Description may be empty.
type Description struct{ value string }

func NewDescription(s string) (Description, error) {
	if utf8.RuneCountInString(s) > descriptionMaxLength {
		return Description{}, ErrInvalidDescription
	}
	return Description{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreDescription(s string) Description { return Description{value: s} }

func (d Description) String() string { return d.value }

var ErrInvalidScopeName = errors.New("スコープは、英小文字で始め、英小文字・数字・_ . - : だけの 64 文字までにしてください")

// scopeName is ADR-025 §3: characters that need no escaping in a space-separated scope or a URL.
var scopeName = regexp.MustCompile(`^[a-z][a-z0-9_.:-]{0,63}$`)

type ScopeName struct{ value string }

func NewScopeName(s string) (ScopeName, error) {
	if !scopeName.MatchString(s) {
		return ScopeName{}, ErrInvalidScopeName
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
