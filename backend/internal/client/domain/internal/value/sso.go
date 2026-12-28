package value

import (
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// ClientType is how an app proves itself when it trades a code for tokens (ADR-010 §1.1).
type ClientType struct{ value string }

var (
	// Confidential apps run on a server and keep a client secret.
	Confidential = ClientType{value: "confidential"}
	// Public apps (SPAs, phone apps) keep no secret and must use PKCE.
	Public = ClientType{value: "public"}
)

func NewClientType(s string) (ClientType, error) {
	switch s {
	case Confidential.value:
		return Confidential, nil
	case Public.value:
		return Public, nil
	}
	return ClientType{}, &validation.Violation{Kind: validation.KindInvalidFormat}
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreClientType(s string) ClientType { return ClientType{value: s} }

func (t ClientType) String() string { return t.value }

// RedirectSchemes are the schemes the type's redirect URIs may have. Only the code passes through
// a confidential app's redirect, and it is worthless without the secret, so http is allowed
// anywhere (OIDC Core 3.1.2.1). A public app has no secret: settings are what the server allows
// (http only in development or with ALLOW_HTTP_URLS).
func (t ClientType) RedirectSchemes(settings Schemes) Schemes {
	if t == Confidential {
		return HTTPOrHTTPS
	}
	return settings
}

// Allow reports whether u has one of the schemes.
func (s Schemes) Allow(u RedirectURI) bool { return !u.IsHTTP() || s.http }

const RedirectURIMaxLength = 500

// RedirectURI is where the auth app sends the browser back; it is compared as a whole string
// (ADR-010 §1.1). An absolute URL starting with https:// or http:// (lower case, as it is compared
// as written), with a host, without user info or a fragment (RFC 6749 §3.1.2). A query is allowed.
type RedirectURI struct{ value string }

func NewRedirectURI(s string) (RedirectURI, error) {
	if utf8.RuneCountInString(s) > RedirectURIMaxLength {
		return RedirectURI{}, &validation.Violation{Kind: validation.KindTooLong, Max: RedirectURIMaxLength}
	}
	u, err := url.Parse(s)
	if err != nil || !strings.HasPrefix(s, "https://") && !strings.HasPrefix(s, "http://") ||
		u.Host == "" || u.User != nil || strings.Contains(s, "#") {
		return RedirectURI{}, &validation.Violation{Kind: validation.KindInvalidFormat}
	}
	return RedirectURI{value: s}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreRedirectURI(s string) RedirectURI { return RedirectURI{value: s} }

func (u RedirectURI) String() string { return u.value }

func (u RedirectURI) IsHTTP() bool { return strings.HasPrefix(u.value, "http:") }

// RedirectURIStrings are the URIs as strings, in order.
func RedirectURIStrings(uris []RedirectURI) []string {
	out := make([]string, len(uris))
	for i, u := range uris {
		out[i] = u.value
	}
	return out
}

// MaxRedirectURIs per list keeps the list one a person can check.
const MaxRedirectURIs = 10

// SSOValues are the checked values of an app's SSO settings as an owner enters them.
type SSOValues struct {
	ClientType             ClientType
	RedirectURIs           []RedirectURI
	PostLogoutRedirectURIs []RedirectURI
}

// NewRedirectURIs reads the redirect_uris field: an app needs a redirect URI to sign anyone in.
// Whether the schemes fit the type is the settings' rule (model.SSOSettings).
func NewRedirectURIs(in []string) ([]RedirectURI, error) {
	return newRedirectURIs("redirect_uris", in, 1)
}

// NewPostLogoutRedirectURIs reads the post_logout_redirect_uris field; an app may have none.
func NewPostLogoutRedirectURIs(in []string) ([]RedirectURI, error) {
	return newRedirectURIs("post_logout_redirect_uris", in, 0)
}

func newRedirectURIs(field string, in []string, min int) ([]RedirectURI, error) {
	var v validation.Violations
	switch {
	case len(in) < min:
		v.Add(field, &validation.Violation{Kind: validation.KindTooShort, Min: min})
	case len(in) > MaxRedirectURIs:
		v.Add(field, &validation.Violation{Kind: validation.KindTooLong, Max: MaxRedirectURIs})
	}
	uris := make([]RedirectURI, 0, len(in))
	seen := map[string]bool{}
	for i, s := range in {
		name := field + "." + strconv.Itoa(i)
		u, err := NewRedirectURI(s)
		v.Add(name, err)
		if err == nil && seen[s] {
			v.Add(name, &validation.Violation{Kind: validation.KindDuplicate})
		}
		seen[s] = true
		uris = append(uris, u)
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	return uris, nil
}

// SSOChange are the checked values an owner changes in the SSO settings; nil fields stay as they
// are. A list replaces the whole list.
type SSOChange struct {
	ClientType             *ClientType
	RedirectURIs           *[]RedirectURI
	PostLogoutRedirectURIs *[]RedirectURI
}
