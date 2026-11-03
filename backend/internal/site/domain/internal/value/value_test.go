package value

import (
	"errors"
	"testing"
)

// Expected values follow pydantic's AnyHttpUrl in the Python version.
func TestNewURL(t *testing.T) {
	cases := map[string]string{
		"https://Example.COM":              "https://example.com/",
		"https://3.3.3.3:3000/top?query=3": "https://3.3.3.3:3000/top?query=3",
		"HTTP://example.com:80/a":          "http://example.com/a",
		"https://example.com:443":          "https://example.com/",
		"http://example.com:8080":          "http://example.com:8080/",
		"https://example.com/p#frag":       "https://example.com/p#frag",
		"http://[::1]:8080/x":              "http://[::1]:8080/x",
	}
	for in, want := range cases {
		got, err := NewURL(in)
		if err != nil || got.String() != want {
			t.Errorf("%q: got %q, %v; want %q", in, got.String(), err, want)
		}
	}
	for _, in := range []string{"", "example.com", "ftp://example.com", "https://", "http:///path", "https://exa mple.com", "mailto:a@example.com"} {
		if _, err := NewURL(in); !errors.Is(err, ErrInvalidURL) {
			t.Errorf("%q: err = %v", in, err)
		}
	}
}
