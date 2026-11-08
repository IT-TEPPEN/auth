package value

import (
	"errors"
	"testing"
)

func TestNewAccountID(t *testing.T) {
	for _, v := range []int64{0, -1} {
		if _, err := NewAccountID(v); !errors.Is(err, ErrInvalidAccountID) {
			t.Errorf("%d: err = %v", v, err)
		}
	}
	id, err := NewAccountID(7)
	if err != nil || id.Int64() != 7 || id.IsZero() {
		t.Errorf("id = %v, err = %v", id, err)
	}
	if !(AccountID{}).IsZero() {
		t.Error("ゼロ値が IsZero になりません")
	}
}

func TestNewSessionKey(t *testing.T) {
	if _, err := NewSessionKey(""); !errors.Is(err, ErrInvalidSessionKey) {
		t.Errorf("err = %v", err)
	}
	k, err := NewSessionKey("abc")
	if err != nil || k.String() != "abc" || k.IsZero() {
		t.Errorf("k = %v, err = %v", k, err)
	}
}

func TestNewAudience(t *testing.T) {
	if _, err := NewAudience(""); !errors.Is(err, ErrInvalidAudience) {
		t.Errorf("err = %v", err)
	}
	a, err := NewAudience("app1")
	if err != nil || a.String() != "app1" || a.IsZero() {
		t.Errorf("a = %v, err = %v", a, err)
	}
	if DefaultAudience().String() != "authentication" {
		t.Errorf("DefaultAudience = %v", DefaultAudience())
	}
}

func TestNewRefreshSessionID(t *testing.T) {
	id, _ := NewAccountID(7)
	key, _ := NewSessionKey("k")
	aud := DefaultAudience()

	cases := []struct {
		name string
		id   AccountID
		key  SessionKey
		aud  Audience
	}{
		{"ID がゼロ値", AccountID{}, key, aud},
		{"key がゼロ値", id, SessionKey{}, aud},
		{"宛先がゼロ値", id, key, Audience{}},
	}
	for _, c := range cases {
		if _, err := NewRefreshSessionID(c.id, c.key, c.aud); !errors.Is(err, ErrInvalidRefreshSessionID) {
			t.Errorf("%s: err = %v", c.name, err)
		}
	}

	sid, err := NewRefreshSessionID(id, key, aud)
	if err != nil || sid.AccountID() != id || sid.Key() != key || sid.Audience() != aud || sid.IsZero() {
		t.Errorf("sid = %+v, err = %v", sid, err)
	}
}

func TestNewApplicationAudience(t *testing.T) {
	for _, s := range []string{"", "authentication"} {
		if _, err := NewApplicationAudience(s); !errors.Is(err, ErrInvalidApplicationAudience) {
			t.Errorf("%q: %v", s, err)
		}
	}
	if a, err := NewApplicationAudience("other_app"); err != nil || a.String() != "other_app" || a.IsDefault() {
		t.Errorf("other_app: %v, %v", a, err)
	}
	if !DefaultAudience().IsDefault() {
		t.Error("DefaultAudience is not default")
	}
}

func TestApplicationAllowlist(t *testing.T) {
	app1, _ := NewApplicationAudience("App1.example.com")
	other, _ := NewApplicationAudience("other.example.com")
	if l := NewApplicationAllowlist(nil); !l.Allows(app1) || !l.Allows(other) {
		t.Error("an empty list allows every application")
	}
	l := NewApplicationAllowlist([]string{" app1.example.com ", "", "localhost:3000"})
	if !l.Allows(app1) {
		t.Error("names compare without case")
	}
	if l.Allows(other) {
		t.Error("an application not in the list must not receive tokens")
	}
}
