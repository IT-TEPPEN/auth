package value

import (
	"strings"
	"testing"
)

func TestNewGrantID(t *testing.T) {
	for s, ok := range map[string]bool{
		"grant-ab12CD34": true, "grant-" + strings.Repeat("a", 58): true,
		"": false, "grant-": false, "app-ab12cd34": false, "grant-ab_12": false, "grant-" + strings.Repeat("a", 59): false,
	} {
		if _, err := NewGrantID(s); (err == nil) != ok {
			t.Errorf("NewGrantID(%q) = %v", s, err)
		}
	}
}

func TestValidateGrant(t *testing.T) {
	request, err := ValidateGrant(GrantInput{APIID: "api-ab12cd34", Scope: "pages:read", Mode: "system_user"})
	if err != nil || request.API.String() != "api-ab12cd34" || request.Scope.String() != "pages:read" || request.Mode != SystemUser {
		t.Errorf("valid: %+v, %v", request, err)
	}
	if request, err := ValidateGrant(GrantInput{APIID: "api-selfauth", Scope: "users:read", Mode: "delegated"}); err != nil || request.Mode != Delegated {
		t.Errorf("delegated: %+v, %v", request, err)
	}
	_, err = ValidateGrant(GrantInput{APIID: "app-ab12cd34", Scope: "Pages", Mode: "user"})
	if got, want := violations(err), "api_id=invalid_format/0/0 scope=invalid_format/0/0 mode=invalid_format/0/0"; got != want {
		t.Errorf("violations = %s, want %s", got, want)
	}
}
