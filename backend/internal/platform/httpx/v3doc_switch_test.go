package httpx

import (
	"encoding/json"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

func TestV3DocumentLeavesOutThePathsOfSwitchesOff(t *testing.T) {
	original := v3Document
	t.Cleanup(func() { v3Document = original })
	v3Document = []byte(`{"openapi": "3.1.0", "paths": {
		"/always": {"get": {}},
		"/secrets": {"x-switch": "SECRETS_ENABLED", "get": {}},
		"/unknown": {"x-switch": "NO_SUCH_SWITCH", "get": {}}}}`)

	paths := func(cfg config.Config) map[string]bool {
		var doc struct {
			Paths map[string]any `json:"paths"`
		}
		if err := json.Unmarshal(v3DocumentFor(cfg), &doc); err != nil {
			t.Fatal(err)
		}
		out := map[string]bool{}
		for p := range doc.Paths {
			out[p] = true
		}
		return out
	}
	if got := paths(config.Config{}); !got["/always"] || got["/secrets"] || got["/unknown"] {
		t.Errorf("switch off: %v", got)
	}
	on := config.Config{Secrets: config.SecretsConfig{Enabled: true}}
	if got := paths(on); !got["/always"] || !got["/secrets"] || got["/unknown"] {
		t.Errorf("switch on: %v", got)
	}
}
