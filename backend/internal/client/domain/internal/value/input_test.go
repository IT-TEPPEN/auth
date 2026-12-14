package value

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func violations(err error) string {
	var invalid *ValidationError
	if !errors.As(err, &invalid) {
		return fmt.Sprintf("not a ValidationError: %v", err)
	}
	var out []string
	for _, field := range invalid.Fields {
		out = append(out, fmt.Sprintf("%s=%s/%d/%d", field.Field, field.Kind, field.Min, field.Max))
	}
	return strings.Join(out, " ")
}

func TestValidateAPI(t *testing.T) {
	values, err := ValidateAPI(APIInput{
		Identifier: "https://orders.example", Name: "注文", Description: "注文の API",
		Scopes: []ScopeInput{{Name: "orders:read", Description: "読む"}, {Name: "orders:write"}},
	}, HTTPSOnly)
	if err != nil {
		t.Fatal(err)
	}
	if values.Identifier.String() != "https://orders.example" || values.Name.String() != "注文" || values.Description.String() != "注文の API" ||
		strings.Join(ScopeNames(values.Scopes), ",") != "orders:read,orders:write" || values.Scopes[0].Description().String() != "読む" {
		t.Errorf("values = %+v", values)
	}
	if values, err := ValidateAPI(APIInput{Identifier: "https://a.example", Name: "a"}, HTTPSOnly); err != nil || len(values.Scopes) != 0 {
		t.Errorf("no scopes: %+v, %v", values, err)
	}
}

func TestValidateAPIReportsEveryViolation(t *testing.T) {
	_, err := ValidateAPI(APIInput{
		Identifier: "http://orders.example", Name: "", Description: strings.Repeat("a", 201),
		Scopes: []ScopeInput{
			{Name: "orders:read"}, {Name: "Orders"}, {Name: "orders:read", Description: strings.Repeat("a", 201)},
			{Name: strings.Repeat("a", 65)},
		},
	}, HTTPSOnly)
	want := "identifier=invalid_format/0/0 name=too_short/1/0 description=too_long/0/200 scopes.1.name=invalid_format/0/0 " +
		"scopes.2.name=duplicate/0/0 scopes.2.description=too_long/0/200 scopes.3.name=too_long/0/64"
	if got := violations(err); got != want {
		t.Errorf("violations = %s\nwant %s", got, want)
	}

	many := make([]ScopeInput, MaxScopes+1)
	for i := range many {
		many[i] = ScopeInput{Name: fmt.Sprintf("s%d", i)}
	}
	_, err = ValidateAPI(APIInput{Identifier: "https://a.example", Name: "a", Scopes: many}, HTTPSOnly)
	if got := violations(err); got != "scopes=too_long/0/100" {
		t.Errorf("too many scopes: %s", got)
	}
	if _, err := ValidateAPI(APIInput{Identifier: "https://a.example", Name: "a", Scopes: many[:MaxScopes]}, HTTPSOnly); err != nil {
		t.Errorf("%d scopes: %v", MaxScopes, err)
	}
	if _, err := ValidateAPI(APIInput{Identifier: "http://a.example", Name: "a"}, HTTPOrHTTPS); err != nil {
		t.Errorf("http in development: %v", err)
	}
}

func TestValidateAPIChange(t *testing.T) {
	change, err := ValidateAPIChange(APIChangeInput{})
	if err != nil || change.Name != nil || change.Description != nil || change.Scopes != nil {
		t.Errorf("nothing: %+v, %v", change, err)
	}
	name, description, none := "注文", "", []ScopeInput{}
	change, err = ValidateAPIChange(APIChangeInput{Name: &name, Description: &description, Scopes: &none})
	if err != nil || change.Name.String() != "注文" || change.Description.String() != "" || change.Scopes == nil || len(*change.Scopes) != 0 {
		t.Errorf("everything: %+v, %v", change, err)
	}
	empty, long := "", strings.Repeat("a", 201)
	scopes := []ScopeInput{{Name: "a"}, {Name: "a"}}
	_, err = ValidateAPIChange(APIChangeInput{Name: &empty, Description: &long, Scopes: &scopes})
	if got, want := violations(err), "name=too_short/1/0 description=too_long/0/200 scopes.1.name=duplicate/0/0"; got != want {
		t.Errorf("violations = %s, want %s", got, want)
	}
}
