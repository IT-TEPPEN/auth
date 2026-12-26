package value

import (
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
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
	return ClientType{}, &Violation{Kind: KindInvalidFormat}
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
		return RedirectURI{}, &Violation{Kind: KindTooLong, Max: RedirectURIMaxLength}
	}
	u, err := url.Parse(s)
	if err != nil || !strings.HasPrefix(s, "https://") && !strings.HasPrefix(s, "http://") ||
		u.Host == "" || u.User != nil || strings.Contains(s, "#") {
		return RedirectURI{}, &Violation{Kind: KindInvalidFormat}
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

// SSOInput is an app's SSO settings as an owner enters them.
type SSOInput struct {
	ClientType             string
	RedirectURIs           []string
	PostLogoutRedirectURIs []string
}

// SSOValues are the checked values of an SSOInput.
type SSOValues struct {
	ClientType             ClientType
	RedirectURIs           []RedirectURI
	PostLogoutRedirectURIs []RedirectURI
}

// ValidateSSO checks every field and returns all violations at once, named after the request's
// fields. An app needs a redirect URI to sign anyone in; it may have no post-logout one. Whether
// the schemes fit the type is the settings' rule (model.SSOSettings).
func ValidateSSO(in SSOInput) (SSOValues, error) {
	var v Violations
	var out SSOValues
	var err error
	out.ClientType, err = NewClientType(in.ClientType)
	v.Add("client_type", err)
	out.RedirectURIs = validateRedirectURIs(&v, "redirect_uris", in.RedirectURIs, 1)
	out.PostLogoutRedirectURIs = validateRedirectURIs(&v, "post_logout_redirect_uris", in.PostLogoutRedirectURIs, 0)
	if err := v.Err(); err != nil {
		return SSOValues{}, err
	}
	return out, nil
}

// validateRedirectURIs adds the violations of the field to v.
func validateRedirectURIs(v *Violations, field string, in []string, min int) []RedirectURI {
	switch {
	case len(in) < min:
		v.Add(field, &Violation{Kind: KindTooShort, Min: min})
	case len(in) > MaxRedirectURIs:
		v.Add(field, &Violation{Kind: KindTooLong, Max: MaxRedirectURIs})
	}
	uris := make([]RedirectURI, 0, len(in))
	seen := map[string]bool{}
	for i, s := range in {
		name := field + "." + strconv.Itoa(i)
		u, err := NewRedirectURI(s)
		v.Add(name, err)
		if err == nil && seen[s] {
			v.Add(name, &Violation{Kind: KindDuplicate})
		}
		seen[s] = true
		uris = append(uris, u)
	}
	return uris
}

// SSOChangeInput is what an owner changes in the SSO settings; nil fields stay as they are. A list
// replaces the whole list.
type SSOChangeInput struct {
	ClientType             *string
	RedirectURIs           *[]string
	PostLogoutRedirectURIs *[]string
}

// SSOChange are the checked values of an SSOChangeInput; nil fields stay as they are.
type SSOChange struct {
	ClientType             *ClientType
	RedirectURIs           *[]RedirectURI
	PostLogoutRedirectURIs *[]RedirectURI
}

// ValidateSSOChange checks the fields that are there, as ValidateSSO does.
func ValidateSSOChange(in SSOChangeInput) (SSOChange, error) {
	var v Violations
	var out SSOChange
	if in.ClientType != nil {
		t, err := NewClientType(*in.ClientType)
		v.Add("client_type", err)
		out.ClientType = &t
	}
	if in.RedirectURIs != nil {
		uris := validateRedirectURIs(&v, "redirect_uris", *in.RedirectURIs, 1)
		out.RedirectURIs = &uris
	}
	if in.PostLogoutRedirectURIs != nil {
		uris := validateRedirectURIs(&v, "post_logout_redirect_uris", *in.PostLogoutRedirectURIs, 0)
		out.PostLogoutRedirectURIs = &uris
	}
	if err := v.Err(); err != nil {
		return SSOChange{}, err
	}
	return out, nil
}
