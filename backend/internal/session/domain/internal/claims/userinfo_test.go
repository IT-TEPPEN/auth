package claims

import (
	"slices"
	"testing"
)

func TestSupportedScopes(t *testing.T) {
	want := []string{"openid", "profile", "email", "own-organization:read", "offline_access"}
	if got := SupportedScopes(); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// The internal attributes are userinfo claims; is_admin and role are not released (ADR-028 §3).
func TestSupportedClaims(t *testing.T) {
	got := SupportedClaims()
	for _, c := range []string{"sub", "employee_num", "phs_number", "organizations", "auth_time"} {
		if !slices.Contains(got, c) {
			t.Errorf("%s missing from %v", c, got)
		}
	}
	for _, c := range []string{"is_admin", "role", "organization_id"} {
		if slices.Contains(got, c) {
			t.Errorf("%s listed", c)
		}
	}
	seen := map[string]bool{}
	for _, c := range got {
		if seen[c] {
			t.Errorf("%s listed twice", c)
		}
		seen[c] = true
	}
}
