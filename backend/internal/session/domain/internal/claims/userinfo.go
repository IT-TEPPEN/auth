package claims

import "github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"

// scopeClaims are the userinfo claims a scope releases (ADR-028 §2): the discovery document lists
// them, and UserInfo releases no other.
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

// UserInfo is what userinfo answers for the person, now, to a token with scopes (ADR-028 §2). A claim
// without a value is left out; organizations is [] for a person in none.
func UserInfo(person value.Subject, scopes value.ScopeSet) map[string]any {
	c := map[string]any{"sub": subject(person)}
	if p := person.Profile; p != nil && hasScope(scopes, "profile") {
		c["name"] = p.LastName + " " + p.FirstName
		c["family_name"] = p.LastName
		c["given_name"] = p.FirstName
		c["employee_num"] = p.EmployeeNum
		if p.PhsNumber != nil && *p.PhsNumber != "" {
			c["phs_number"] = *p.PhsNumber
		}
	}
	if hasScope(scopes, "email") {
		c["email"] = person.Email
		c["email_verified"] = person.EmailVerified
	}
	if hasScope(scopes, "own-organization:read") {
		organizations := []map[string]any{}
		if o := person.Organization; o != nil {
			organizations = append(organizations, map[string]any{"id": o.ID, "name": o.Name, "full_name": o.FullName})
		}
		c["organizations"] = organizations
	}
	return c
}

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
