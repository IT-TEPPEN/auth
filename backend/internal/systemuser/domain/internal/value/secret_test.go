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
	key, _ := NewAccessKeySecret(strings.Repeat("k", AccessKeySecretRandomLength))
	for _, v := range []any{key} {
		var logged bytes.Buffer
		slog.New(slog.NewJSONHandler(&logged, nil)).Info("x", "v", v, "in", struct{ V any }{v})
		encoded, _ := json.Marshal(map[string]any{"v": v})
		out := fmt.Sprintf("%v %+v %s %#v %q", v, v, v, v, v) + string(encoded) + logged.String()
		for _, secret := range []string{"kkkkkkkkkk"} {
			if strings.Contains(out, secret) {
				t.Errorf("%T is shown: %s", v, out)
			}
		}
		if !strings.Contains(out, "[REDACTED]") {
			t.Errorf("%T: %s", v, out)
		}
	}
}
