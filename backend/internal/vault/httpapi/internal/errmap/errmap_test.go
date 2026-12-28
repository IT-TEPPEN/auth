package errmap

import (
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

func TestInputErrorsNameTheBound(t *testing.T) {
	var v validation.Violations
	_, err := domain.NewItemName(strings.Repeat("a", 101))
	v.Add("name", err)
	_, err = domain.NewTags([]string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"})
	v.AddAll(err)
	_, err = domain.NewSecretFields(map[string]string{"token": strings.Repeat("x", domain.SecretsMaxBytes+1)})
	v.AddAll(err)
	invalid, ok := v.Err().(*validation.Error)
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
