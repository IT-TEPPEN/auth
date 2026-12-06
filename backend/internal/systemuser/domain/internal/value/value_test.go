package value

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewID(t *testing.T) {
	for _, s := range []string{"sysuser-abcD1234", "sysuser-99999999"} {
		if _, err := NewID(s); err != nil {
			t.Errorf("NewID(%q) = %v", s, err)
		}
	}
	for _, s := range []string{"", "sysuser-", "user-abcd1234", "sysuser-ab_cd", "sysuser-" + strings.Repeat("a", 57)} {
		if _, err := NewID(s); !errors.Is(err, ErrInvalidID) {
			t.Errorf("NewID(%q) = %v, want ErrInvalidID", s, err)
		}
	}
}

func TestNewName(t *testing.T) {
	var ve *ValidationError
	if _, err := NewName(""); !errors.As(err, &ve) || ve.Kind != KindTooShort || ve.Field != "username" || ve.Limit != 1 {
		t.Errorf("empty: %v", err)
	}
	if _, err := NewName(strings.Repeat("あ", 65)); !errors.As(err, &ve) || ve.Kind != KindTooLong || ve.Limit != 64 {
		t.Errorf("65 characters: %v", err)
	}
	if _, err := NewName(strings.Repeat("あ", 64)); err != nil {
		t.Errorf("64 characters: %v", err)
	}
}

func TestNewApplicationURLs(t *testing.T) {
	got, err := NewApplicationURLs([]string{"https://b", "https://a", "https://b"})
	if err != nil || len(got) != 2 || got[0].String() != "https://b" || got[1].String() != "https://a" {
		t.Errorf("got %v, %v; want [https://b https://a]", got, err)
	}
	var ve *ValidationError
	if _, err := NewApplicationURLs([]string{"https://a", ""}); !errors.As(err, &ve) || ve.Field != "application_urls" {
		t.Errorf("empty URL: %v", err)
	}
}

func TestNewAccessKeyID(t *testing.T) {
	if _, err := NewAccessKeyID("0b8a3c1e-5f2d-4a6b-9c7e-1d2f3a4b5c6d"); err != nil {
		t.Error(err)
	}
	for _, s := range []string{"", "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx", "0B8A3C1E-5F2D-4A6B-9C7E-1D2F3A4B5C6D", "0b8a3c1e5f2d4a6b9c7e1d2f3a4b5c6d"} {
		if _, err := NewAccessKeyID(s); !errors.Is(err, ErrInvalidAccessKeyID) {
			t.Errorf("NewAccessKeyID(%q) = %v", s, err)
		}
	}
}

func TestNewAccessKeyName(t *testing.T) {
	var ve *ValidationError
	if _, err := NewAccessKeyName(nil); !errors.As(err, &ve) || ve.Kind != KindRequired {
		t.Errorf("nil: %v", err)
	}
	empty := ""
	if _, err := NewAccessKeyName(&empty); err != nil {
		t.Errorf("empty is allowed: %v", err)
	}
	long := strings.Repeat("a", 65)
	if _, err := NewAccessKeyName(&long); !errors.As(err, &ve) || ve.Kind != KindTooLong {
		t.Errorf("65 characters: %v", err)
	}
}

func TestAccessKeySecret(t *testing.T) {
	random := strings.Repeat("a", AccessKeySecretRandomLength)
	s, err := NewAccessKeySecret(random)
	if err != nil || len(s.Reveal()) != 128 || !strings.HasPrefix(s.Reveal(), "SYSUSER-ACCESS-KEY-") {
		t.Fatalf("got %q, %v", s.Reveal(), err)
	}
	// The Python version stores sha256(value).hexdigest().
	if s.Hash() != HashAccessKey(s.Reveal()) || len(s.Hash().String()) != 64 {
		t.Errorf("hash = %q", s.Hash().String())
	}
	for _, r := range []string{"", random[1:], random[1:] + "-"} {
		if _, err := NewAccessKeySecret(r); !errors.Is(err, ErrInvalidAccessKeySecret) {
			t.Errorf("NewAccessKeySecret(%q) = %v", r, err)
		}
	}
}

func TestNewKeyLifetime(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	n := func(v int64) *int64 { return &v }
	s := func(v string) *string { return &v }

	cases := []struct {
		amount *int64
		unit   *string
		want   time.Duration // 0: never expires
	}{
		{nil, nil, 0},
		{nil, s("day"), 0},
		{n(0), nil, 0}, // 0 means no expiry, as in the Python version
		{n(30), s("second"), 30 * time.Second},
		{n(2), s("hour"), 2 * time.Hour},
		{n(1), s("month"), 30 * 24 * time.Hour},
		{n(100), s("year"), 100 * 365 * 24 * time.Hour},
	}
	for _, c := range cases {
		l, err := NewKeyLifetime(c.amount, c.unit)
		if err != nil {
			t.Errorf("%v %v: %v", c.amount, c.unit, err)
			continue
		}
		at, ok := l.ExpiresAt(now)
		if c.want == 0 && ok || c.want != 0 && (!ok || at.Sub(now) != c.want) {
			t.Errorf("%v %v: got %v %v, want %v", c.amount, c.unit, at, ok, c.want)
		}
	}

	errorCases := []struct {
		amount *int64
		unit   *string
		field  string
		kind   Kind
	}{
		{n(1), nil, "expires_in_unit", KindRequired},
		{n(1), s("week"), "expires_in_unit", KindInvalidChoice},
		{n(-1), s("day"), "expires_in", KindNotPositive},
		{n(1000), s("year"), "expires_in", KindTooLarge},
	}
	for _, c := range errorCases {
		var ve *ValidationError
		if _, err := NewKeyLifetime(c.amount, c.unit); !errors.As(err, &ve) || ve.Field != c.field || ve.Kind != c.kind {
			t.Errorf("%v %v: got %v, want %s %s", *c.amount, c.unit, err, c.field, c.kind)
		}
	}
}

func TestTriState(t *testing.T) {
	for _, c := range []struct {
		s       string
		yes, no bool
	}{{"true", true, false}, {"false", false, true}, {"all", true, true}} {
		ts, err := ParseTriState(c.s)
		if err != nil || ts.Matches(true) != c.yes || ts.Matches(false) != c.no {
			t.Errorf("%s: %v %v %v", c.s, err, ts.Matches(true), ts.Matches(false))
		}
	}
	if _, err := ParseTriState("1"); !errors.Is(err, ErrInvalidTriState) {
		t.Errorf("1: %v", err)
	}
}
