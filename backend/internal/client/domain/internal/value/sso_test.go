package value

import (
	"strings"
	"testing"
)

func TestNewRedirectURI(t *testing.T) {
	for _, s := range []string{
		"https://app.example/callback",
		"http://app.example:8080/cb",
		"https://app.example/cb?tenant=a",
		"http://localhost:3000/cb",
		"https://app.example",
	} {
		if u, err := NewRedirectURI(s); err != nil || u.String() != s {
			t.Errorf("NewRedirectURI(%q) = %v, %v", s, u, err)
		}
	}
	for _, s := range []string{
		"", "/cb", "app.example/cb", "ftp://app.example/cb", "HTTPS://app.example/cb", "https:///cb",
		"https://user@app.example/cb", "https://app.example/cb#x", "https://app.example/cb#",
		"javascript://app.example/cb", "https://app.example/" + strings.Repeat("a", RedirectURIMaxLength),
	} {
		if _, err := NewRedirectURI(s); err == nil {
			t.Errorf("NewRedirectURI(%q) passed", s)
		}
	}
	if u, _ := NewRedirectURI("http://app.example/cb"); !u.IsHTTP() {
		t.Error("http is not http")
	}
	if u, _ := NewRedirectURI("https://app.example/cb"); u.IsHTTP() {
		t.Error("https is http")
	}
}

func TestRedirectSchemes(t *testing.T) {
	httpURI, httpsURI := RestoreRedirectURI("http://app.example/cb"), RestoreRedirectURI("https://app.example/cb")
	for _, tc := range []struct {
		t         ClientType
		settings  Schemes
		allowHTTP bool
	}{
		{Confidential, HTTPSOnly, true},
		{Confidential, HTTPOrHTTPS, true},
		{Public, HTTPSOnly, false},
		{Public, HTTPOrHTTPS, true},
	} {
		schemes := tc.t.RedirectSchemes(tc.settings)
		if schemes.Allow(httpURI) != tc.allowHTTP || !schemes.Allow(httpsURI) {
			t.Errorf("%s with %+v: http %v", tc.t, tc.settings, schemes.Allow(httpURI))
		}
	}
}
