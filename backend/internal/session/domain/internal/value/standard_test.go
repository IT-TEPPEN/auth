package value

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewClientID(t *testing.T) {
	for _, s := range []string{"", "a b", "あ", strings.Repeat("a", 256)} {
		if _, err := NewClientID(s); !errors.Is(err, ErrInvalidClientID) {
			t.Errorf("%q: err = %v", s, err)
		}
	}
	c, err := NewClientID("sysuser-abc")
	if err != nil || c.String() != "sysuser-abc" || c.IsZero() {
		t.Errorf("c = %v, err = %v", c, err)
	}
}

func TestNewResourceAudience(t *testing.T) {
	for _, s := range []string{
		"https://api.example.internal",
		"https://api.example.internal/orders",
		"http://api.example.internal:8080",
		"urn:example:api", // an absolute URI need not be a URL
	} {
		a, err := NewResourceAudience(s)
		if err != nil || a.String() != s {
			t.Errorf("%q: a = %v, err = %v", s, a, err)
		}
	}
	for _, s := range []string{
		"",
		"authentication",           // the legacy audience of this application
		"app1.example.internal",    // a legacy host name
		"/orders",                  // relative
		"https://api.example/#top", // fragment
		"https://api.example/ x",
		"https://",
	} {
		if _, err := NewResourceAudience(s); !errors.Is(err, ErrInvalidResourceAudience) {
			t.Errorf("%q: err = %v", s, err)
		}
	}
}

func scope(t *testing.T, s string) Scope {
	t.Helper()
	v, err := NewScope(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestNewScope(t *testing.T) {
	for _, s := range []string{"", "users read", `users"read`, `users\read`, "ユーザー"} {
		if _, err := NewScope(s); !errors.Is(err, ErrInvalidScope) {
			t.Errorf("%q: err = %v", s, err)
		}
	}
	if s := scope(t, "users:read"); s.String() != "users:read" {
		t.Errorf("s = %v", s)
	}
}

func TestScopeSet(t *testing.T) {
	a, err := NewScopeSet(scope(t, "users:read"), scope(t, "sites:read"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := ParseScopeSet("sites:read users:read")
	if err != nil {
		t.Fatal(err)
	}
	// The same set, whatever the order, compares equal and makes the same claim.
	if a != b || a.String() != "sites:read users:read" {
		t.Errorf("a = %q, b = %q", a, b)
	}
	if !a.Contains(scope(t, "users:read")) || a.Contains(scope(t, "users")) || a.Contains(Scope{}) {
		t.Error("Contains")
	}
	if got := a.Scopes(); len(got) != 2 || got[0].String() != "sites:read" {
		t.Errorf("Scopes = %v", got)
	}

	empty, err := ParseScopeSet("")
	if err != nil || !empty.IsEmpty() || empty.String() != "" || empty.Scopes() != nil || empty.Contains(scope(t, "a")) {
		t.Errorf("empty = %v, err = %v", empty, err)
	}

	if _, err := NewScopeSet(scope(t, "a"), scope(t, "a")); !errors.Is(err, ErrInvalidScope) {
		t.Errorf("repeated: err = %v", err)
	}
	if _, err := NewScopeSet(Scope{}); !errors.Is(err, ErrInvalidScope) {
		t.Errorf("zero scope: err = %v", err)
	}
	for _, claim := range []string{"a  b", " a", "a ", "a a", `a"`} {
		if _, err := ParseScopeSet(claim); !errors.Is(err, ErrInvalidScope) {
			t.Errorf("%q: err = %v", claim, err)
		}
	}
}

func TestTokenSubject(t *testing.T) {
	account, _ := NewAccountID(123)

	user, err := UserSubject(account)
	if err != nil || !user.IsUser() || user.IsSystemUser() || user.String() != "123" {
		t.Errorf("user = %+v, err = %v", user, err)
	}
	if id, ok := user.AccountID(); !ok || id != account {
		t.Error("AccountID")
	}

	systemUser, err := SystemUserSubject("sysuser-abcD1234")
	if err != nil || !systemUser.IsSystemUser() || systemUser.IsUser() || systemUser.String() != "sysuser-abcD1234" {
		t.Errorf("system user = %+v, err = %v", systemUser, err)
	}
	if _, ok := systemUser.AccountID(); ok {
		t.Error("a system user has an account ID")
	}

	if _, err := UserSubject(AccountID{}); !errors.Is(err, ErrInvalidTokenSubject) {
		t.Errorf("zero account: err = %v", err)
	}
	for _, id := range []string{"", "123", "app-abcd1234", "sysuser-", "sysuser-a_b", "sysuser-a\n", "sysuser-" + strings.Repeat("a", 57)} {
		if _, err := SystemUserSubject(id); !errors.Is(err, ErrInvalidTokenSubject) {
			t.Errorf("%q as a system user: err = %v", id, err)
		}
	}
	if !(TokenSubject{}).IsZero() || (TokenSubject{}).String() != "" {
		t.Error("zero value")
	}
}

func TestParseTokenSubject(t *testing.T) {
	if s, err := ParseTokenSubject("sysuser-abcd1234"); err != nil || !s.IsSystemUser() {
		t.Errorf("system user: %+v, %v", s, err)
	}
	if s, err := ParseTokenSubject("123"); err != nil || !s.IsUser() || s.String() != "123" {
		t.Errorf("user: %+v, %v", s, err)
	}
	// A user ID must be canonical decimal, so that one user has one sub.
	for _, sub := range []string{"", "0", "-1", "0123", "+123", "12a", "app-abcd1234"} {
		if _, err := ParseTokenSubject(sub); !errors.Is(err, ErrInvalidTokenSubject) {
			t.Errorf("%q: err = %v", sub, err)
		}
	}
}

func TestNewTokenID(t *testing.T) {
	for _, s := range []string{"", "a b", strings.Repeat("a", 256)} {
		if _, err := NewTokenID(s); !errors.Is(err, ErrInvalidTokenID) {
			t.Errorf("%q: err = %v", s, err)
		}
	}
}

func TestNewAccessTokenLifetime(t *testing.T) {
	for _, d := range []time.Duration{0, -time.Second, time.Millisecond, 1500 * time.Millisecond, MaxAccessTokenLifetime + time.Second} {
		if _, err := NewAccessTokenLifetime(d); !errors.Is(err, ErrInvalidAccessTokenLifetime) {
			t.Errorf("%v: err = %v", d, err)
		}
	}
	for _, d := range []time.Duration{time.Second, 10 * time.Minute, MaxAccessTokenLifetime} {
		if l, err := NewAccessTokenLifetime(d); err != nil || l.Duration() != d {
			t.Errorf("%v: l = %v, err = %v", d, l, err)
		}
	}
}
