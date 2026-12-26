package value

import (
	"errors"
	"strings"
	"testing"
)

func TestNewAPIID(t *testing.T) {
	for s, ok := range map[string]bool{
		"api-ab12CD34": true, "api-x": true,
		"": false, "api-": false, "sysuser-ab12cd34": false, "api-ab_12": false, "api-" + strings.Repeat("a", 61): false,
	} {
		if _, err := NewAPIID(s); (err == nil) != ok {
			t.Errorf("NewAPIID(%q) = %v", s, err)
		}
	}
}

func TestNewIdentifier(t *testing.T) {
	for _, tc := range []struct {
		s       string
		schemes Schemes
		ok      bool
	}{
		{"https://app.example.co.jp", HTTPSOnly, true},
		{"https://app.example.co.jp/orders", HTTPSOnly, true},
		{"https://app.example.co.jp:8443", HTTPSOnly, true},
		{"http://localhost:8000/api", HTTPOrHTTPS, true},
		{"http://localhost:8000/api", HTTPSOnly, false},
		{"ftp://app.example.co.jp", HTTPOrHTTPS, false},
		{"app.example.co.jp", HTTPSOnly, false},
		{"https://", HTTPSOnly, false},
		{"https://user@app.example.co.jp", HTTPSOnly, false},
		{"https://app.example.co.jp?a=1", HTTPSOnly, false},
		{"https://app.example.co.jp?", HTTPSOnly, false},
		{"https://app.example.co.jp#a", HTTPSOnly, false},
		{"https://app.example.co.jp#", HTTPSOnly, false},
		{"https://app.example.co.jp/", HTTPSOnly, false},
		{"https://app.example.co.jp/api/", HTTPSOnly, false},
		{"https://app example", HTTPSOnly, false},
		{"https://a.example/" + strings.Repeat("a", IdentifierMaxLength-len("https://a.example/")), HTTPSOnly, true},
	} {
		_, err := NewIdentifier(tc.s, tc.schemes)
		var violation *Violation
		if (err == nil) != tc.ok || (err != nil && (!errors.As(err, &violation) || violation.Kind != KindInvalidFormat)) {
			t.Errorf("NewIdentifier(%q, %v) = %v", tc.s, tc.schemes, err)
		}
	}
}

func TestNewIdentifierIsShort(t *testing.T) {
	_, err := NewIdentifier("https://a.example/"+strings.Repeat("a", IdentifierMaxLength), HTTPSOnly)
	var violation *Violation
	if !errors.As(err, &violation) || violation.Kind != KindTooLong || violation.Max != IdentifierMaxLength {
		t.Errorf("err = %v", err)
	}
}

func TestNewScopeName(t *testing.T) {
	for s, ok := range map[string]bool{
		"orders:read": true, "a": true, "users.read-all_v2": true, "a" + strings.Repeat("b", 63): true,
		"": false, "Orders:read": false, "1orders": false, ":read": false, "orders read": false, "orders/read": false,
		"a" + strings.Repeat("b", 64): false, "注文": false,
	} {
		if _, err := NewScopeName(s); (err == nil) != ok {
			t.Errorf("NewScopeName(%q) = %v", s, err)
		}
	}
}

func TestNewAPINameAndDescription(t *testing.T) {
	for s, ok := range map[string]bool{"注": true, strings.Repeat("注", 64): true, "": false, strings.Repeat("注", 65): false} {
		if _, err := NewAPIName(s); (err == nil) != ok {
			t.Errorf("NewAPIName(%d characters) = %v", len([]rune(s)), err)
		}
	}
	for s, ok := range map[string]bool{"": true, strings.Repeat("注", 200): true, strings.Repeat("注", 201): false} {
		if _, err := NewDescription(s); (err == nil) != ok {
			t.Errorf("NewDescription(%d characters) = %v", len([]rune(s)), err)
		}
	}
}

func TestIssuerURLBuildsTheIdentifiers(t *testing.T) {
	for _, tc := range []struct {
		issuer  string
		id      APIID
		schemes Schemes
		want    string
	}{
		{"https://auth.example", RestoreAPIID("api-orders01"), HTTPSOnly, "https://auth.example/apis/api-orders01"},
		{"https://auth.example/tenant", RestoreAPIID("api-orders01"), HTTPSOnly, "https://auth.example/tenant/apis/api-orders01"},
		{"https://auth.example", SelfAPIID, HTTPSOnly, "https://auth.example/api"},
		{"http://localhost:8000", RestoreAPIID("api-orders01"), HTTPOrHTTPS, "http://localhost:8000/apis/api-orders01"},
	} {
		issuer, err := NewIssuerURL(tc.issuer, tc.schemes)
		if err != nil {
			t.Fatalf("NewIssuerURL(%q) = %v", tc.issuer, err)
		}
		if got := issuer.APIIdentifier(tc.id); got.String() != tc.want {
			t.Errorf("APIIdentifier(%s) = %q, want %q", tc.id, got, tc.want)
		}
		if id, ok := issuer.APIOf(tc.want); !ok || id != tc.id {
			t.Errorf("APIOf(%q) = %s, %v", tc.want, id, ok)
		}
	}
	issuer, _ := NewIssuerURL("https://auth.example", HTTPSOnly)
	for _, s := range []string{"", "https://auth.example", "https://auth.example/apis/", "https://auth.example/apis/api-orders01/",
		"https://other.example/apis/api-orders01", "api-orders01", "https://auth.example/apis/api-selfauth", "https://auth.example/api/"} {
		if id, ok := issuer.APIOf(s); ok {
			t.Errorf("APIOf(%q) = %s", s, id)
		}
	}
}

func TestNewIssuerURLRefusals(t *testing.T) {
	// The longest identifier must fit, so the issuer leaves room for /apis/ and the longest ID.
	room := IdentifierMaxLength - len(longestAPIPath)
	fits := "https://a.example/" + strings.Repeat("x", room-len("https://a.example/"))
	if _, err := NewIssuerURL(fits, HTTPSOnly); err != nil {
		t.Errorf("%d characters: %v", len(fits), err)
	}
	for _, tc := range []struct {
		issuer  string
		schemes Schemes
		kind    Kind
	}{
		{"http://localhost:8000", HTTPSOnly, KindInvalidFormat},
		{"https://auth.example/", HTTPSOnly, KindInvalidFormat},
		{"https://auth.example?a=1", HTTPSOnly, KindInvalidFormat},
		{fits + "x", HTTPSOnly, KindTooLong},
	} {
		var violation *Violation
		if _, err := NewIssuerURL(tc.issuer, tc.schemes); !errors.As(err, &violation) || violation.Kind != tc.kind {
			t.Errorf("NewIssuerURL(%q) = %v, want %v", tc.issuer, err, tc.kind)
		}
	}
}

func TestNewUserCode(t *testing.T) {
	for in, want := range map[string]string{"BCDF-GHJK": "BCDF-GHJK", "bcdfghjk": "BCDF-GHJK", " bcdf ghjk ": "BCDF-GHJK"} {
		if got, err := NewUserCode(in); err != nil || got.String() != want {
			t.Errorf("NewUserCode(%q) = %v, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "BCDF-GHJ", "BCDF-GHJKL", "ABCD-GHJK", "BCDF-GHJ1"} {
		if _, err := NewUserCode(in); !errors.Is(err, ErrInvalidUserCode) {
			t.Errorf("NewUserCode(%q) = %v", in, err)
		}
	}
}

func TestNewPublicKeyAndDeviceCodeHash(t *testing.T) {
	if _, err := NewPublicKey("", "t"); !errors.Is(err, ErrInvalidPublicKey) {
		t.Errorf("no jwk: %v", err)
	}
	if _, err := NewPublicKey("{}", ""); !errors.Is(err, ErrInvalidPublicKey) {
		t.Errorf("no thumbprint: %v", err)
	}
	if k, err := NewPublicKey("{}", "t"); err != nil || k.JWK() != "{}" || k.Thumbprint() != "t" || k.IsZero() {
		t.Errorf("key = %+v, %v", k, err)
	}
	if _, err := NewDeviceCodeHash(""); !errors.Is(err, ErrInvalidDeviceCode) {
		t.Errorf("empty hash: %v", err)
	}
}
