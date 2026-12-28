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

func TestNewAppURL(t *testing.T) {
	const invalid = "invalid"
	for s, want := range map[string]string{
		"":                               "",
		"https://wiki.example.com":       "https://wiki.example.com",
		"https://wiki.example.com/":      "https://wiki.example.com",
		"https://example.com:8443/wiki/": "https://example.com:8443/wiki",
		"http://wiki.example.com":        invalid,
		"wiki.example.com":               invalid,
		"/wiki":                          invalid,
		"https://":                       invalid,
		"https://:8443":                  invalid,
		"https://user@example.com":       invalid,
		"https://example.com/?a=1":       invalid,
		"https://example.com/?":          invalid,
		"https://example.com/#top":       invalid,
		"javascript:alert(1)":            invalid,
		"https://example.com/" + strings.Repeat("a", AppURLMaxLength-20): "https://example.com/" + strings.Repeat("a", AppURLMaxLength-20),
		"https://example.com/" + strings.Repeat("a", AppURLMaxLength-19): invalid,
	} {
		got, err := NewAppURL(s, HTTPSOnly)
		if (err != nil) != (want == invalid) || err == nil && got.String() != want {
			t.Errorf("NewAppURL(%q) = %q, %v", s, got, err)
		}
	}
	if got, err := NewAppURL("http://wiki.example.com/", HTTPOrHTTPS); err != nil || got.String() != "http://wiki.example.com" {
		t.Errorf("http allowed: %q, %v", got, err)
	}
}
