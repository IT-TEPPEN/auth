package claims

import (
	"errors"
	"fmt"
	"strings"
)

// The standard format (ADR-020 §3) follows RFC 9068: the claims below, typ "at+jwt" in the header
// (added when signing), and no attribute of the user. The legacy format stays as it is.

// ErrInvalidStandardAccess: the input lacks a claim RFC 9068 requires, or a scope is malformed.
var ErrInvalidStandardAccess = errors.New("標準形式のアクセストークンの中身が正しくありません")

// StandardAccessInput is what a standard access token says. iss, iat, exp and jti are added when
// signing.
type StandardAccessInput struct {
	// Subject is the user ID in decimal for a user, or the client's ID for client_credentials.
	Subject string
	// ClientID is the client that obtained the token (a relying party or a system user).
	ClientID string
	// Audience is the identifier of a registered API (track A).
	Audience string
	// Scopes may be empty; then the token has no scope claim.
	Scopes []string
}

func StandardAccessClaims(in StandardAccessInput) (map[string]any, error) {
	if in.Subject == "" || in.ClientID == "" || in.Audience == "" {
		return nil, fmt.Errorf("%w: sub, client_id and aud are required", ErrInvalidStandardAccess)
	}
	seen := map[string]bool{}
	for _, s := range in.Scopes {
		if !isScopeToken(s) {
			return nil, fmt.Errorf("%w: scope %q", ErrInvalidStandardAccess, s)
		}
		if seen[s] {
			return nil, fmt.Errorf("%w: scope %q is repeated", ErrInvalidStandardAccess, s)
		}
		seen[s] = true
	}
	c := map[string]any{"sub": in.Subject, "client_id": in.ClientID, "aud": in.Audience}
	if len(in.Scopes) > 0 {
		c["scope"] = strings.Join(in.Scopes, " ")
	}
	return c, nil
}

// StandardAccess is what a verified standard access token says.
type StandardAccess struct {
	Subject  string
	ClientID string
	// Audiences has one item for the tokens this server issues; other issuers may list several.
	Audiences []string
	Scopes    []string
	JWTID     string
}

func (a StandardAccess) HasScope(scope string) bool {
	for _, s := range a.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

// ParseStandardAccessClaims reads the claims of a token whose signature, typ, iss, aud and exp
// have been verified. It fails if a claim RFC 9068 requires is missing.
func ParseStandardAccessClaims(c map[string]any) (StandardAccess, bool) {
	sub, _ := c["sub"].(string)
	clientID, _ := c["client_id"].(string)
	jti, _ := c["jti"].(string)
	aud := audiences(c["aud"])
	if sub == "" || clientID == "" || jti == "" || len(aud) == 0 {
		return StandardAccess{}, false
	}
	var scopes []string
	if raw, ok := c["scope"]; ok {
		s, isString := raw.(string)
		if !isString {
			return StandardAccess{}, false
		}
		scopes = strings.Fields(s)
	}
	return StandardAccess{Subject: sub, ClientID: clientID, Audiences: aud, Scopes: scopes, JWTID: jti}, true
}

// audiences reads aud, a string or an array of strings (RFC 7519 §4.1.3).
func audiences(v any) []string {
	switch a := v.(type) {
	case string:
		if a != "" {
			return []string{a}
		}
	case []any:
		out := make([]string, 0, len(a))
		for _, item := range a {
			s, ok := item.(string)
			if !ok || s == "" {
				return nil
			}
			out = append(out, s)
		}
		return out
	case []string:
		return a
	}
	return nil
}

// isScopeToken follows RFC 6749 §3.3: one or more of %x21 / %x23-5B / %x5D-7E.
func isScopeToken(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < 0x21 || r > 0x7e || r == '"' || r == '\\' {
			return false
		}
	}
	return true
}
