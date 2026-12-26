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
