package value

import (
	"errors"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Values of the standard-format access token (ADR-020 §3, RFC 9068). The legacy format keeps its
// own values (Audience, AccountID in the id claim) and never mixes with these.

var (
	ErrInvalidClientID            = errors.New("クライアントの ID が正しくありません")
	ErrInvalidResourceAudience    = errors.New("API の識別子（aud）が正しくありません")
	ErrInvalidScope               = errors.New("スコープが正しくありません")
	ErrInvalidTokenID             = errors.New("トークンの ID（jti）が正しくありません")
	ErrInvalidTokenSubject        = errors.New("トークンの主体（sub）が正しくありません")
	ErrInvalidAccessTokenLifetime = errors.New("アクセストークンの期限が正しくありません")
	ErrInvalidStandardAccessToken = errors.New("標準形式のアクセストークンの中身が正しくありません")
)

// maxClientIDLength and maxAudienceLength bound what a token may carry; they are not protocol limits.
const (
	maxClientIDLength = 255
	maxAudienceLength = 2048
	maxTokenIDLength  = 255
)

// ClientID is an app that obtains tokens. Visible ASCII only (%x21-7E), as it appears in client_id.
type ClientID struct{ value string }

func NewClientID(s string) (ClientID, error) {
	if s == "" || len(s) > maxClientIDLength || !isVisibleASCII(s) {
		return ClientID{}, ErrInvalidClientID
	}
	return ClientID{value: s}, nil
}

func (c ClientID) String() string { return c.value }

func (c ClientID) IsZero() bool { return c.value == "" }

// ResourceAudience identifies a registered API (track A1): an absolute URI without a fragment, as
// the resource parameter of RFC 8707 §2. It is a type of its own so that a legacy Audience
// ("authentication", a host name) can never go into a standard token.
type ResourceAudience struct{ value string }

func NewResourceAudience(s string) (ResourceAudience, error) {
	if s == "" || len(s) > maxAudienceLength || !isVisibleASCII(s) || strings.Contains(s, "#") {
		return ResourceAudience{}, ErrInvalidResourceAudience
	}
	u, err := url.Parse(s)
	if err != nil || !u.IsAbs() || (u.Host == "" && u.Opaque == "") {
		return ResourceAudience{}, ErrInvalidResourceAudience
	}
	return ResourceAudience{value: s}, nil
}

func (a ResourceAudience) String() string { return a.value }

func (a ResourceAudience) IsZero() bool { return a.value == "" }

// Scope is one scope-token of RFC 6749 §3.3: %x21 / %x23-5B / %x5D-7E.
type Scope struct{ value string }

// OpenID: the app signs the person in with OIDC. Every authorization request and userinfo needs it.
var OpenID = Scope{value: "openid"}

// OfflineAccess asks for a refresh token that outlives the sign-in (ADR-027 §6).
var OfflineAccess = Scope{value: "offline_access"}

func NewScope(s string) (Scope, error) {
	if s == "" || !isVisibleASCII(s) || strings.ContainsAny(s, `"\`) {
		return Scope{}, ErrInvalidScope
	}
	return Scope{value: s}, nil
}

func (s Scope) String() string { return s.value }

func (s Scope) IsZero() bool { return s.value == "" }

// ScopeSet is a set of scopes without duplicates. It keeps them sorted and joined, so that two
// sets compare with == and the scope claim is the same for the same set.
type ScopeSet struct{ joined string }

func NewScopeSet(scopes ...Scope) (ScopeSet, error) {
	values := make([]string, 0, len(scopes))
	seen := map[string]bool{}
	for _, s := range scopes {
		if s.IsZero() || seen[s.value] {
			return ScopeSet{}, ErrInvalidScope
		}
		seen[s.value] = true
		values = append(values, s.value)
	}
	sort.Strings(values)
	return ScopeSet{joined: strings.Join(values, " ")}, nil
}

// ParseScopeSet reads the scope claim: scope-tokens separated by single spaces (RFC 6749 §3.3).
func ParseScopeSet(claim string) (ScopeSet, error) {
	if claim == "" {
		return ScopeSet{}, nil
	}
	parts := strings.Split(claim, " ")
	scopes := make([]Scope, len(parts))
	for i, p := range parts {
		s, err := NewScope(p)
		if err != nil {
			return ScopeSet{}, err
		}
		scopes[i] = s
	}
	return NewScopeSet(scopes...)
}

func (s ScopeSet) Contains(scope Scope) bool {
	if scope.IsZero() || s.joined == "" {
		return false
	}
	for _, v := range strings.Split(s.joined, " ") {
		if v == scope.value {
			return true
		}
	}
	return false
}

func (s ScopeSet) Scopes() []Scope {
	if s.joined == "" {
		return nil
	}
	parts := strings.Split(s.joined, " ")
	out := make([]Scope, len(parts))
	for i, p := range parts {
		out[i] = Scope{value: p}
	}
	return out
}

func (s ScopeSet) Union(other ScopeSet) ScopeSet {
	all := append(strings.Fields(s.joined), strings.Fields(other.joined)...)
	slices.Sort(all)
	return ScopeSet{joined: strings.Join(slices.Compact(all), " ")}
}

func (s ScopeSet) Intersect(other ScopeSet) ScopeSet {
	kept := slices.DeleteFunc(strings.Fields(s.joined), func(v string) bool { return !other.Contains(Scope{value: v}) })
	return ScopeSet{joined: strings.Join(kept, " ")}
}

func (s ScopeSet) IsEmpty() bool { return s.joined == "" }

// String is the scope claim; empty for an empty set.
func (s ScopeSet) String() string { return s.joined }

// TokenSubject is whom a standard access token is about (sub): a user, or a system user of the
// client (ADR-026 §8). Receivers tell them apart by the form of sub: digits, or "sysuser-..." (ADR-020 §3).
// Exactly one of account and systemUser is set.
type TokenSubject struct {
	account    AccountID
	systemUser string
}

func UserSubject(id AccountID) (TokenSubject, error) {
	if id.IsZero() {
		return TokenSubject{}, ErrInvalidTokenSubject
	}
	return TokenSubject{account: id}, nil
}

var systemUserID = regexp.MustCompile(`^sysuser-[a-zA-Z0-9]{1,56}$`)

func SystemUserSubject(id string) (TokenSubject, error) {
	if !systemUserID.MatchString(id) {
		return TokenSubject{}, ErrInvalidTokenSubject
	}
	return TokenSubject{systemUser: id}, nil
}

// ParseTokenSubject reads sub: a system user's ID, or a user ID in canonical decimal (the value ID
// tokens use, ADR-010).
func ParseTokenSubject(sub string) (TokenSubject, error) {
	if s, err := SystemUserSubject(sub); err == nil {
		return s, nil
	}
	n, err := strconv.ParseInt(sub, 10, 64)
	if err != nil || strconv.FormatInt(n, 10) != sub {
		return TokenSubject{}, ErrInvalidTokenSubject
	}
	id, err := NewAccountID(n)
	if err != nil {
		return TokenSubject{}, ErrInvalidTokenSubject
	}
	return UserSubject(id)
}

func (s TokenSubject) IsUser() bool       { return !s.account.IsZero() }
func (s TokenSubject) IsSystemUser() bool { return s.systemUser != "" }

// AccountID reports false unless the subject is a user.
func (s TokenSubject) AccountID() (AccountID, bool) { return s.account, s.IsUser() }

// String is the sub claim.
func (s TokenSubject) String() string {
	if s.IsUser() {
		return strconv.FormatInt(s.account.Int64(), 10)
	}
	return s.systemUser
}

func (s TokenSubject) IsZero() bool { return !s.IsUser() && !s.IsSystemUser() }

// TokenID is the jti claim.
type TokenID struct{ value string }

func NewTokenID(s string) (TokenID, error) {
	if s == "" || len(s) > maxTokenIDLength || !isVisibleASCII(s) {
		return TokenID{}, ErrInvalidTokenID
	}
	return TokenID{value: s}, nil
}

func (id TokenID) String() string { return id.value }

func (id TokenID) IsZero() bool { return id.value == "" }

// MaxAccessTokenLifetime bounds every standard access token, which cannot be revoked once issued.
// Each grant (A4, B4) chooses its lifetime within it.
const MaxAccessTokenLifetime = time.Hour

// AccessTokenLifetime is positive and at most MaxAccessTokenLifetime, in whole seconds (exp and
// iat are seconds).
type AccessTokenLifetime struct{ d time.Duration }

func NewAccessTokenLifetime(d time.Duration) (AccessTokenLifetime, error) {
	if d < time.Second || d > MaxAccessTokenLifetime || d%time.Second != 0 {
		return AccessTokenLifetime{}, ErrInvalidAccessTokenLifetime
	}
	return AccessTokenLifetime{d: d}, nil
}

// Until shortens the lifetime of a token issued at issuedAt to end by end. It is
// ErrInvalidAccessTokenLifetime if none is left.
func (l AccessTokenLifetime) Until(end, issuedAt time.Time) (AccessTokenLifetime, error) {
	return NewAccessTokenLifetime(min(l.d, end.Sub(issuedAt.Truncate(time.Second)).Truncate(time.Second)))
}

func (l AccessTokenLifetime) Duration() time.Duration { return l.d }

func (l AccessTokenLifetime) IsZero() bool { return l.d == 0 }

func isVisibleASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x21 || s[i] > 0x7e {
			return false
		}
	}
	return true
}
