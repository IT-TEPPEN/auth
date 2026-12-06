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
	sec, _ := NewTemporaryTokenSecret(strings.Repeat("s", TemporaryTokenSecretRandomLength))
	for _, v := range []any{sec} {
		var logged bytes.Buffer
		slog.New(slog.NewJSONHandler(&logged, nil)).Info("x", "v", v, "in", struct{ V any }{v})
		encoded, _ := json.Marshal(map[string]any{"v": v})
		out := fmt.Sprintf("%v %+v %s %#v %q", v, v, v, v, v) + string(encoded) + logged.String()
		for _, secret := range []string{"ssssssssss"} {
			if strings.Contains(out, secret) {
				t.Errorf("%T is shown: %s", v, out)
			}
		}
		if !strings.Contains(out, "[REDACTED]") {
			t.Errorf("%T: %s", v, out)
		}
	}
}
