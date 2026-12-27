package value

import (
	"strings"
	"testing"
)

func TestNewRepositoryURL(t *testing.T) {
	for _, s := range []string{"https://github.com/example/expenses", "http://git.internal:8080/a?b=c#readme"} {
		if u, err := NewRepositoryURL(s); err != nil || u.String() != s {
			t.Errorf("%q = %v", s, err)
		}
	}
	for _, s := range []string{
		"", "github.com/example/expenses", "git@github.com:example/expenses.git", "ssh://git.example/a", "https://",
		"javascript:alert(1)", "https://user:token@git.example/a", "https://git.example/" + strings.Repeat("a", RepositoryURLMaxLength),
	} {
		if _, err := NewRepositoryURL(s); err == nil {
			t.Errorf("%q was accepted", s)
		}
	}
}
