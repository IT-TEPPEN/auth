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

func TestAPIIdentifier(t *testing.T) {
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
		if got, err := APIIdentifier(tc.issuer, tc.id, tc.schemes); err != nil || got.String() != tc.want {
			t.Errorf("APIIdentifier(%q, %s) = %q, %v", tc.issuer, tc.id, got, err)
		}
	}
	if _, err := APIIdentifier("http://localhost:8000", RestoreAPIID("api-orders01"), HTTPSOnly); err == nil {
		t.Error("http without HTTPOrHTTPS")
	}
}
