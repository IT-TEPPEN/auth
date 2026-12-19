package errmap

import (
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

func TestInputErrorsNameTheBound(t *testing.T) {
	_, err := domain.ValidateItem(domain.ItemInput{
		GroupID: "group-a", Kind: "generic", Name: strings.Repeat("a", 101), Usage: "system",
		Tags:    []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"},
		Secrets: map[string]string{"token": strings.Repeat("x", domain.SecretsMaxBytes+1)},
	})
	invalid, ok := err.(*domain.ValidationError)
	if !ok {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, e := range inputErrors(invalid) {
		got[e.Field] = e.Code + " " + e.Message
	}
	for field, want := range map[string]string{
		"name":    "too_long 100 文字までにしてください。",
		"tags":    "too_long 10 個までにしてください。",
		"secrets": "too_long 秘密の値は、合わせて 64 KiB までにしてください。",
	} {
		if got[field] != want {
			t.Errorf("%s: %q, want %q", field, got[field], want)
		}
	}
}
