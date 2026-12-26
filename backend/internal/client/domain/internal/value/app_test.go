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
