package claims

import (
	"reflect"
	"slices"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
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

func TestUserInfo(t *testing.T) {
	account, _ := value.NewAccountID(7)
	phs := "1234"
	person := value.Subject{
		AccountID: account, Email: "a@example.com", EmailVerified: true,
		Profile:      &value.SubjectProfile{EmployeeNum: "A001", LastName: "山田", FirstName: "花子", PhsNumber: &phs},
		Organization: &value.Organization{ID: 3, Name: "経理課", FullName: "本社 経理課"},
	}
	all, _ := value.ParseScopeSet("openid profile email own-organization:read")
	got := UserInfo(person, all)
	want := map[string]any{
		"sub": "7", "name": "山田 花子", "family_name": "山田", "given_name": "花子", "employee_num": "A001", "phs_number": "1234",
		"email": "a@example.com", "email_verified": true,
		"organizations": []map[string]any{{"id": int64(3), "name": "経理課", "full_name": "本社 経理課"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
	for claim := range got {
		if !slices.Contains(SupportedClaims(), claim) {
			t.Errorf("%s is not listed", claim)
		}
	}

	// Only openid: sub alone. Without a profile, an organization or a PHS number, those are left out.
	openid, _ := value.ParseScopeSet("openid")
	if got := UserInfo(person, openid); !reflect.DeepEqual(got, map[string]any{"sub": "7"}) {
		t.Errorf("openid = %v", got)
	}
	person.Profile.PhsNumber = nil
	person.Organization = nil
	got = UserInfo(person, all)
	if _, ok := got["phs_number"]; ok {
		t.Errorf("phs_number = %v", got["phs_number"])
	}
	if o, ok := got["organizations"].([]map[string]any); !ok || len(o) != 0 {
		t.Errorf("organizations = %#v", got["organizations"])
	}
	person.Profile = nil
	if _, ok := UserInfo(person, all)["name"]; ok {
		t.Error("name without a profile")
	}
}
