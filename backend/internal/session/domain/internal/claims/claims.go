// Package claims defines the token claims and the token verification errors.
// It may import only value and model.
package claims

import (
	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

// AccessClaims has the same claims as the Python version. Profile, admin and organization claims
// are omitted until the profile is registered. iat, exp and jti are added when signing.
func AccessClaims(s value.Subject, audience value.Audience) map[string]any {
	c := map[string]any{
		"id":          s.AccountID.Int64(),
		"email":       s.Email,
		"validated":   s.EmailVerified,
		"aud":         audience.String(),
		"initialized": s.Profile != nil,
	}
	p := s.Profile
	if p == nil {
		return c
	}
	c["employee_num"] = p.EmployeeNum
	c["last_name"] = p.LastName
	c["first_name"] = p.FirstName
	c["name"] = p.LastName + " " + p.FirstName
	c["phs_number"] = p.PhsNumber
	c["is_admin"] = s.IsAdmin
	// Without an organization the names are "", not null (as in the Python version).
	c["organization_id"] = nil
	c["organization_name"] = ""
	c["organization_full_name"] = ""
	if o := s.Organization; o != nil {
		c["organization_id"] = o.ID
		c["organization_name"] = o.Name
		c["organization_full_name"] = o.FullName
	}
	return c
}

// IsUserAccess reports whether c, the claims of a verified access token, are a user's: an account
// ID and no user_type. A system user's access token whose aud names the same application is not
// (ADR-020).
func IsUserAccess(c map[string]any) bool {
	if _, ok := c["user_type"]; ok {
		return false
	}
	n, _ := Int64Claim(c, "id")
	_, err := value.NewAccountID(n)
	return err == nil
}

// RefreshClaims has no aud: only this application accepts refresh tokens.
func RefreshClaims(s model.RefreshSession) map[string]any {
	return map[string]any{"id": s.ID().AccountID().Int64(), "key": s.ID().Key().String()}
}

// The audience is passed in because refresh tokens do not carry it.
func ParseRefreshClaims(c map[string]any, audience value.Audience) (value.RefreshSessionID, bool) {
	n, _ := Int64Claim(c, "id")
	rawKey, _ := c["key"].(string)
	id, errID := value.NewAccountID(n)
	key, errKey := value.NewSessionKey(rawKey)
	if errID != nil || errKey != nil {
		return value.RefreshSessionID{}, false
	}
	sid, err := value.NewRefreshSessionID(id, key, audience)
	return sid, err == nil
}

// JSON numbers decode as float64.
func Int64Claim(c map[string]any, name string) (int64, bool) {
	switch v := c[name].(type) {
	case float64:
		return int64(v), true
	case int64:
		return v, true
	case int:
		return int64(v), true
	default:
		return 0, false
	}
}
