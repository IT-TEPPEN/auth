// Package value holds the session value objects. It must not import other packages under domain/internal.
// A zero value can still be declared in Go, so receivers check IsZero.
package value

import (
	"errors"
	"strings"
)

var (
	ErrInvalidAccountID  = errors.New("アカウントの ID が正しくありません")
	ErrInvalidSessionKey = errors.New("セッションを区別する値が正しくありません")
	ErrInvalidAudience   = errors.New("トークンの宛先が正しくありません")
)

// AccountID refers to an account in the account context. Always >= 1.
type AccountID struct{ value int64 }

func NewAccountID(v int64) (AccountID, error) {
	if v <= 0 {
		return AccountID{}, ErrInvalidAccountID
	}
	return AccountID{value: v}, nil
}

func (id AccountID) Int64() int64 { return id.value }

func (id AccountID) IsZero() bool { return id.value <= 0 }

// SessionKey tells apart the refresh sessions of one account. It is stored in the refresh token.
type SessionKey struct{ value string }

func NewSessionKey(s string) (SessionKey, error) {
	if s == "" {
		return SessionKey{}, ErrInvalidSessionKey
	}
	return SessionKey{value: s}, nil
}

func (k SessionKey) String() string { return k.value }

func (k SessionKey) IsZero() bool { return k.value == "" }

// Audience is the aud claim: this application or another application that uses the token.
type Audience struct{ value string }

// Same value as the Python version.
const defaultAudience = "authentication"

func DefaultAudience() Audience { return Audience{value: defaultAudience} }

func NewAudience(s string) (Audience, error) {
	if s == "" {
		return Audience{}, ErrInvalidAudience
	}
	return Audience{value: s}, nil
}

// ErrInvalidApplicationAudience: another application's audience is empty or this application's own.
var ErrInvalidApplicationAudience = errors.New("他アプリの宛先が正しくありません")

// NewApplicationAudience is the audience of another application. It must not be this application's own,
// so that a token issued for another application cannot be used here.
func NewApplicationAudience(s string) (Audience, error) {
	if s == "" || s == defaultAudience {
		return Audience{}, ErrInvalidApplicationAudience
	}
	return Audience{value: s}, nil
}

func (a Audience) IsDefault() bool { return a.value == defaultAudience }

func (a Audience) String() string { return a.value }

func (a Audience) IsZero() bool { return a.value == "" }

var ErrInvalidRefreshSessionID = errors.New("リフレッシュセッションを特定する値が正しくありません")

// RefreshSessionID identifies a refresh session by account, key and audience.
type RefreshSessionID struct {
	account  AccountID
	key      SessionKey
	audience Audience
}

func NewRefreshSessionID(account AccountID, key SessionKey, audience Audience) (RefreshSessionID, error) {
	if account.IsZero() || key.IsZero() || audience.IsZero() {
		return RefreshSessionID{}, ErrInvalidRefreshSessionID
	}
	return RefreshSessionID{account: account, key: key, audience: audience}, nil
}

func (id RefreshSessionID) AccountID() AccountID { return id.account }

func (id RefreshSessionID) Key() SessionKey { return id.key }

func (id RefreshSessionID) Audience() Audience { return id.audience }

func (id RefreshSessionID) IsZero() bool { return id.account.IsZero() }

// Subject is the token owner, read from the account and organization contexts through a port.
// Its fields are copies of data validated by those contexts, so they stay plain values.
type Subject struct {
	AccountID     AccountID
	Email         string
	EmailVerified bool
	IsAdmin       bool
	// Deactivated accounts get no tokens (ADR-013). The zero value is an active account.
	Deactivated  bool
	Profile      *SubjectProfile // nil until the profile is registered
	Organization *Organization   // nil if the user belongs to no organization
}

// Initialized reports whether the profile is registered. Tokens for other applications need it.
func (s Subject) Initialized() bool { return s.Profile != nil }

type SubjectProfile struct {
	EmployeeNum string
	LastName    string
	FirstName   string
	PhsNumber   *string
}

type Organization struct {
	ID       int64
	Name     string
	FullName string // names from the root down to the organization, joined by spaces; empty if it is deleted
}

// ApplicationAllowlist holds the applications (host names, as the token's audience) that may
// receive tokens. An empty list allows every application, as before the list existed.
// Names compare without case, as in the Python version.
type ApplicationAllowlist struct{ hosts map[string]bool }

func NewApplicationAllowlist(hosts []string) ApplicationAllowlist {
	l := ApplicationAllowlist{hosts: map[string]bool{}}
	for _, h := range hosts {
		if h = strings.TrimSpace(h); h != "" {
			l.hosts[strings.ToLower(h)] = true
		}
	}
	return l
}

func (l ApplicationAllowlist) Allows(audience Audience) bool {
	return len(l.hosts) == 0 || l.hosts[strings.ToLower(audience.String())]
}
