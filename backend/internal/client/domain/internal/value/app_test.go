package value

import (
	"strings"
	"testing"
)

func TestNewAppID(t *testing.T) {
	for s, ok := range map[string]bool{
		"app-ab12CD34": true, "app-x": true, "app-" + strings.Repeat("a", 60): true,
		"": false, "app-": false, "api-ab12cd34": false, "app-ab_12": false, "app-" + strings.Repeat("a", 61): false,
	} {
		if _, err := NewAppID(s); (err == nil) != ok {
			t.Errorf("NewAppID(%q) = %v", s, err)
		}
	}
}

func TestValidateApp(t *testing.T) {
	values, err := ValidateApp(AppInput{Name: strings.Repeat("経", 64), Description: strings.Repeat("費", 200)})
	if err != nil || values.Name.String() != strings.Repeat("経", 64) || values.Description.String() != strings.Repeat("費", 200) {
		t.Errorf("longest: %+v, %v", values, err)
	}
	_, err = ValidateApp(AppInput{Name: "", Description: strings.Repeat("a", 201)})
	if got, want := violations(err), "name=too_short/1/0 description=too_long/0/200"; got != want {
		t.Errorf("violations = %s, want %s", got, want)
	}
	_, err = ValidateApp(AppInput{Name: strings.Repeat("a", 65)})
	if got, want := violations(err), "name=too_long/0/64"; got != want {
		t.Errorf("violations = %s, want %s", got, want)
	}
}

func TestValidateAppChange(t *testing.T) {
	change, err := ValidateAppChange(AppChangeInput{})
	if err != nil || change.Name != nil || change.Description != nil {
		t.Errorf("nothing: %+v, %v", change, err)
	}
	name, description := "経費", ""
	change, err = ValidateAppChange(AppChangeInput{Name: &name, Description: &description})
	if err != nil || change.Name.String() != "経費" || change.Description == nil || change.Description.String() != "" {
		t.Errorf("everything: %+v, %v", change, err)
	}
	empty, long := "", strings.Repeat("a", 201)
	_, err = ValidateAppChange(AppChangeInput{Name: &empty, Description: &long})
	if got, want := violations(err), "name=too_short/1/0 description=too_long/0/200"; got != want {
		t.Errorf("violations = %s, want %s", got, want)
	}
}
