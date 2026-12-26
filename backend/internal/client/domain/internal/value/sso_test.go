package value

import (
	"errors"
	"slices"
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

func TestValidateSSO(t *testing.T) {
	values, err := ValidateSSO(SSOInput{
		ClientType:             "public",
		RedirectURIs:           []string{"https://app.example/cb", "https://app.example/cb2"},
		PostLogoutRedirectURIs: []string{"https://app.example/"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if values.ClientType != Public || !slices.Equal(RedirectURIStrings(values.RedirectURIs), []string{"https://app.example/cb", "https://app.example/cb2"}) ||
		!slices.Equal(RedirectURIStrings(values.PostLogoutRedirectURIs), []string{"https://app.example/"}) {
		t.Errorf("values = %+v", values)
	}
	if values, err := ValidateSSO(SSOInput{ClientType: "confidential", RedirectURIs: []string{"http://app.example/cb"}}); err != nil ||
		values.ClientType != Confidential || len(values.PostLogoutRedirectURIs) != 0 {
		t.Errorf("no post-logout redirect URIs: %+v, %v", values, err)
	}

	tooMany := make([]string, MaxRedirectURIs+1)
	for i := range tooMany {
		tooMany[i] = "https://app.example/" + strings.Repeat("a", i+1)
	}
	for name, tc := range map[string]struct {
		in   SSOInput
		want string
	}{
		"everything": {
			SSOInput{ClientType: "spa", PostLogoutRedirectURIs: []string{"https://a.example/", "https://a.example/", "a.example"}},
			"client_type=invalid_format/0/0 redirect_uris=too_short/1/0 post_logout_redirect_uris.1=duplicate/0/0 post_logout_redirect_uris.2=invalid_format/0/0",
		},
		"too many": {
			SSOInput{ClientType: "public", RedirectURIs: tooMany},
			"redirect_uris=too_long/0/10",
		},
		"duplicate": {
			SSOInput{ClientType: "public", RedirectURIs: []string{"https://a.example/cb", "https://a.example/cb"}},
			"redirect_uris.1=duplicate/0/0",
		},
	} {
		if _, err := ValidateSSO(tc.in); violations(err) != tc.want {
			t.Errorf("%s: %s", name, violations(err))
		}
	}
}

func TestValidateSSOChange(t *testing.T) {
	if change, err := ValidateSSOChange(SSOChangeInput{}); err != nil || change.ClientType != nil || change.RedirectURIs != nil || change.PostLogoutRedirectURIs != nil {
		t.Errorf("nothing: %+v, %v", change, err)
	}
	public, none := "public", []string{}
	change, err := ValidateSSOChange(SSOChangeInput{ClientType: &public, PostLogoutRedirectURIs: &none})
	if err != nil || *change.ClientType != Public || change.RedirectURIs != nil || len(*change.PostLogoutRedirectURIs) != 0 {
		t.Errorf("change = %+v, %v", change, err)
	}
	wrong := "web"
	_, err = ValidateSSOChange(SSOChangeInput{ClientType: &wrong, RedirectURIs: &none})
	if violations(err) != "client_type=invalid_format/0/0 redirect_uris=too_short/1/0" {
		t.Errorf("violations = %s", violations(err))
	}
	var invalid *ValidationError
	if !errors.As(err, &invalid) {
		t.Errorf("err = %v", err)
	}
}
