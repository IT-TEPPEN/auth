package value

import (
	"strings"
	"testing"
)

func TestNewAuthorizationDetailsType(t *testing.T) {
	for s, ok := range map[string]bool{
		"gitlab_mcp": true, "a": true, "mcp:tools.v1": true, strings.Repeat("a", 64): true,
		"": false, "GitLab": false, "1st": false, "with space": false, `a"b`: false, strings.Repeat("a", 65): false,
	} {
		got, err := NewAuthorizationDetailsType(s)
		if (err == nil) != ok || (ok && got.String() != s) {
			t.Errorf("%q = %q, %v", s, got, err)
		}
	}
}
