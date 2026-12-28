package usecase

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

func violations(err error) string {
	var invalid *validation.Error
	if !errors.As(err, &invalid) {
		return fmt.Sprintf("not a validation.Error: %v", err)
	}
	var out []string
	for _, field := range invalid.Fields {
		out = append(out, fmt.Sprintf("%s=%s/%d/%d", field.Field, field.Kind, field.Min, field.Max))
	}
	return strings.Join(out, " ")
}

func TestValidateApp(t *testing.T) {
	values, err := validateApp(strings.Repeat("経", 64), strings.Repeat("費", 200), "https://a.example.com", domain.HTTPSOnly)
	if err != nil || values.Name.String() != strings.Repeat("経", 64) || values.Description.String() != strings.Repeat("費", 200) ||
		values.URL.String() != "https://a.example.com" {
		t.Errorf("longest: %+v, %v", values, err)
	}
	_, err = validateApp("", strings.Repeat("a", 201), "http://a.example.com", domain.HTTPSOnly)
	if got, want := violations(err), "name=too_short/1/0 description=too_long/0/200 url=invalid_format/0/0"; got != want {
		t.Errorf("violations = %s, want %s", got, want)
	}
	_, err = validateApp(strings.Repeat("a", 65), "", "", domain.HTTPSOnly)
	if got, want := violations(err), "name=too_long/0/64"; got != want {
		t.Errorf("violations = %s, want %s", got, want)
	}
}

func TestValidateAppChange(t *testing.T) {
	change, err := validateAppChange(nil, nil, nil, domain.HTTPSOnly)
	if err != nil || change.Name != nil || change.Description != nil || change.URL != nil {
		t.Errorf("nothing: %+v, %v", change, err)
	}
	name, description, noURL := "経費", "", ""
	change, err = validateAppChange(&name, &description, &noURL, domain.HTTPSOnly)
	if err != nil || change.Name.String() != "経費" || change.Description == nil || change.Description.String() != "" ||
		change.URL == nil || change.URL.String() != "" {
		t.Errorf("everything: %+v, %v", change, err)
	}
	empty, long, http := "", strings.Repeat("a", 201), "http://a.example.com"
	_, err = validateAppChange(&empty, &long, &http, domain.HTTPSOnly)
	if got, want := violations(err), "name=too_short/1/0 description=too_long/0/200 url=invalid_format/0/0"; got != want {
		t.Errorf("violations = %s, want %s", got, want)
	}
}

func TestValidateAPI(t *testing.T) {
	values, err := validateAPI("注文", "注文の API",
		[]ScopeInput{{Name: "orders:read", Description: "読む", GrantPolicy: "on_request"}, {Name: "orders:write"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := domain.ScopeNamesOf(values.Scopes, domain.OnRequest); !slices.Equal(got, []string{"orders:read"}) || values.Scopes[1].GrantPolicy() != domain.AfterApproval {
		t.Errorf("grant policies: on request %v, then %v", got, values.Scopes[1].GrantPolicy())
	}
	if values.Name.String() != "注文" || values.Description.String() != "注文の API" ||
		strings.Join(domain.ScopeNames(values.Scopes), ",") != "orders:read,orders:write" || values.Scopes[0].Description().String() != "読む" {
		t.Errorf("values = %+v", values)
	}
	if values, err := validateAPI("a", "", nil); err != nil || len(values.Scopes) != 0 {
		t.Errorf("no scopes: %+v, %v", values, err)
	}
}

func TestValidateAPIReportsEveryViolation(t *testing.T) {
	_, err := validateAPI("", strings.Repeat("a", 201), []ScopeInput{
		{Name: "orders:read"}, {Name: "Orders"}, {Name: "orders:read", Description: strings.Repeat("a", 201)},
		{Name: strings.Repeat("a", 65), GrantPolicy: "always"},
	})
	want := "name=too_short/1/0 description=too_long/0/200 scopes.1.name=invalid_format/0/0 " +
		"scopes.2.name=duplicate/0/0 scopes.2.description=too_long/0/200 scopes.3.name=too_long/0/64 scopes.3.grant_policy=invalid_format/0/0"
	if got := violations(err); got != want {
		t.Errorf("violations = %s\nwant %s", got, want)
	}

	many := make([]ScopeInput, domain.MaxScopes+1)
	for i := range many {
		many[i] = ScopeInput{Name: fmt.Sprintf("s%d", i)}
	}
	_, err = validateAPI("a", "", many)
	if got := violations(err); got != "scopes=too_long/0/100" {
		t.Errorf("too many scopes: %s", got)
	}
	if _, err := validateAPI("a", "", many[:domain.MaxScopes]); err != nil {
		t.Errorf("%d scopes: %v", domain.MaxScopes, err)
	}
}

func TestValidateAPIChange(t *testing.T) {
	change, err := validateAPIChange(nil, nil, nil)
	if err != nil || change.Name != nil || change.Description != nil || change.Scopes != nil {
		t.Errorf("nothing: %+v, %v", change, err)
	}
	name, description, none := "注文", "", []ScopeInput{}
	change, err = validateAPIChange(&name, &description, &none)
	if err != nil || change.Name.String() != "注文" || change.Description.String() != "" || change.Scopes == nil || len(*change.Scopes) != 0 {
		t.Errorf("everything: %+v, %v", change, err)
	}
	empty, long := "", strings.Repeat("a", 201)
	scopes := []ScopeInput{{Name: "a"}, {Name: "a"}}
	_, err = validateAPIChange(&empty, &long, &scopes)
	if got, want := violations(err), "name=too_short/1/0 description=too_long/0/200 scopes.1.name=duplicate/0/0"; got != want {
		t.Errorf("violations = %s, want %s", got, want)
	}
}

func TestValidateGrant(t *testing.T) {
	request, err := validateGrant("api-ab12cd34", "pages:read", "system_user")
	if err != nil || request.API.String() != "api-ab12cd34" || request.Scope.String() != "pages:read" || request.Mode != domain.SystemUser {
		t.Errorf("valid: %+v, %v", request, err)
	}
	if request, err := validateGrant("api-selfauth", "users:read", "delegated"); err != nil || request.Mode != domain.Delegated {
		t.Errorf("delegated: %+v, %v", request, err)
	}
	_, err = validateGrant("app-ab12cd34", "Pages", "user")
	if got, want := violations(err), "api_id=invalid_format/0/0 scope=invalid_format/0/0 mode=invalid_format/0/0"; got != want {
		t.Errorf("violations = %s, want %s", got, want)
	}
}

func TestValidateSSO(t *testing.T) {
	values, err := validateSSO("public", []string{"https://app.example/cb", "https://app.example/cb2"}, []string{"https://app.example/"})
	if err != nil {
		t.Fatal(err)
	}
	if values.ClientType != domain.Public || !slices.Equal(domain.RedirectURIStrings(values.RedirectURIs), []string{"https://app.example/cb", "https://app.example/cb2"}) ||
		!slices.Equal(domain.RedirectURIStrings(values.PostLogoutRedirectURIs), []string{"https://app.example/"}) {
		t.Errorf("values = %+v", values)
	}
	if values, err := validateSSO("confidential", []string{"http://app.example/cb"}, nil); err != nil ||
		values.ClientType != domain.Confidential || len(values.PostLogoutRedirectURIs) != 0 {
		t.Errorf("no post-logout redirect URIs: %+v, %v", values, err)
	}

	tooMany := make([]string, domain.MaxRedirectURIs+1)
	for i := range tooMany {
		tooMany[i] = "https://app.example/" + strings.Repeat("a", i+1)
	}
	for name, tc := range map[string]struct {
		clientType string
		redirect   []string
		postLogout []string
		want       string
	}{
		"everything": {
			"spa", nil, []string{"https://a.example/", "https://a.example/", "a.example"},
			"client_type=invalid_format/0/0 redirect_uris=too_short/1/0 post_logout_redirect_uris.1=duplicate/0/0 post_logout_redirect_uris.2=invalid_format/0/0",
		},
		"too many":  {"public", tooMany, nil, "redirect_uris=too_long/0/10"},
		"duplicate": {"public", []string{"https://a.example/cb", "https://a.example/cb"}, nil, "redirect_uris.1=duplicate/0/0"},
	} {
		if _, err := validateSSO(tc.clientType, tc.redirect, tc.postLogout); violations(err) != tc.want {
			t.Errorf("%s: %s", name, violations(err))
		}
	}
}

func TestValidateSSOChange(t *testing.T) {
	if change, err := validateSSOChange(nil, nil, nil); err != nil || change.ClientType != nil || change.RedirectURIs != nil || change.PostLogoutRedirectURIs != nil {
		t.Errorf("nothing: %+v, %v", change, err)
	}
	public, none := "public", []string{}
	change, err := validateSSOChange(&public, nil, &none)
	if err != nil || *change.ClientType != domain.Public || change.RedirectURIs != nil || len(*change.PostLogoutRedirectURIs) != 0 {
		t.Errorf("change = %+v, %v", change, err)
	}
	wrong := "web"
	_, err = validateSSOChange(&wrong, &none, nil)
	if violations(err) != "client_type=invalid_format/0/0 redirect_uris=too_short/1/0" {
		t.Errorf("violations = %s", violations(err))
	}
}
