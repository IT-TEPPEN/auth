package claims

import "github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"

// IDToken is the ID token's claims but iss, which the signer adds (ADR-028 §1). The person's own
// claims follow the scopes, and a claim without a value is left out (ADR-028 §2).
func IDToken(t value.IDToken) map[string]any {
	c := map[string]any{
		"sub":       subject(t.Person()),
		"aud":       t.Client().String(),
		"iat":       t.IssuedAt().Unix(),
		"exp":       t.ExpiresAt().Unix(),
		"auth_time": t.AuthTime().Unix(),
		"amr":       []string{t.Method().String()},
	}
	if n := t.Nonce().String(); n != "" {
		c["nonce"] = n
	}
	person := t.Person()
	if p := person.Profile; p != nil && hasScope(t.Scopes(), "profile") {
		c["name"] = p.LastName + " " + p.FirstName
		c["family_name"] = p.LastName
		c["given_name"] = p.FirstName
	}
	if hasScope(t.Scopes(), "email") {
		c["email"] = person.Email
		c["email_verified"] = person.EmailVerified
	}
	return c
}

func hasScope(scopes value.ScopeSet, name string) bool {
	s, err := value.NewScope(name)
	return err == nil && scopes.Contains(s)
}

// subject is the user's sub, the same as in their access tokens (ADR-020 §3).
func subject(s value.Subject) string {
	sub, _ := value.UserSubject(s.AccountID) // NewIDToken has checked the account
	return sub.String()
}
