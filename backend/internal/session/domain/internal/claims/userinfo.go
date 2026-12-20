package claims

// scopeClaims are the userinfo claims a scope releases (ADR-028 §2). The discovery document lists
// them now; userinfo (B5) releases them from the same list.
var scopeClaims = []struct {
	scope  string
	claims []string
}{
	{"openid", []string{"sub"}},
	{"profile", []string{"name", "family_name", "given_name", "employee_num", "phs_number"}},
	{"email", []string{"email", "email_verified"}},
	{"own-organization:read", []string{"organizations"}},
}

// idTokenOnlyClaims are in the ID token but not in userinfo (ADR-028 §1).
var idTokenOnlyClaims = []string{"iss", "aud", "exp", "iat", "auth_time", "nonce", "amr"}

// offlineAccess releases no claim: it asks for a refresh token (ADR-027 §6).
const offlineAccess = "offline_access"

// SupportedScopes are the scopes the OIDC routes understand, in the order of ADR-028 §2.
func SupportedScopes() []string {
	scopes := make([]string, 0, len(scopeClaims)+1)
	for _, s := range scopeClaims {
		scopes = append(scopes, s.scope)
	}
	return append(scopes, offlineAccess)
}

// SupportedClaims are the claims of the ID token and userinfo together.
func SupportedClaims() []string {
	var out []string
	for _, s := range scopeClaims {
		out = append(out, s.claims...)
	}
	return append(out, idTokenOnlyClaims...)
}
