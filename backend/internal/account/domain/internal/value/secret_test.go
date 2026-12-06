package value

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestSecretsAreRedacted(t *testing.T) {
	tok, _ := NewTokenSecret("tok-secret-1")
	code, _ := NewSixDigitCode("246813")
	pw, _ := NewPassword("password-secret-1")
	hash, _ := NewPasswordHash("$argon2id$hash-secret-1")
	for _, v := range []any{tok, code, pw, hash} {
		var logged bytes.Buffer
		slog.New(slog.NewJSONHandler(&logged, nil)).Info("x", "v", v, "in", struct{ V any }{v})
		encoded, _ := json.Marshal(map[string]any{"v": v})
		out := fmt.Sprintf("%v %+v %s %#v %q", v, v, v, v, v) + string(encoded) + logged.String()
		for _, secret := range []string{"tok-secret-1", "246813", "password-secret-1", "hash-secret-1"} {
			if strings.Contains(out, secret) {
				t.Errorf("%T is shown: %s", v, out)
			}
		}
		if !strings.Contains(out, "[REDACTED]") {
			t.Errorf("%T: %s", v, out)
		}
	}
}
