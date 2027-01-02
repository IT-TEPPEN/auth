package main

import (
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

// Other apps call the routes of the published API (openapi.json);
// removing one is a major change. Added routes are not checked here: routeAudit lists every route.
func TestPublishedRoutesAreServed(t *testing.T) {
	missing, _ := httpx.RouteDifferences(newRouter(config.Config{}, services{}))
	for _, r := range missing {
		t.Errorf("missing route: %s", r)
	}
}

// everySwitchOn serves every route, those behind a switch too.
var everySwitchOn = config.Config{Secrets: config.SecretsConfig{Enabled: true}, OIDC: config.OIDCConfig{Enabled: true}, TemporaryTokensEnabled: true}

// The API document of /api/v3 is written by hand (ADR-018 §6); it must list exactly the routes
// served, with the switches off (the default) and on.
func TestV3RoutesAreDocumented(t *testing.T) {
	for name, cfg := range map[string]config.Config{"off": {}, "on": everySwitchOn} {
		undocumented, unserved := httpx.V3RouteDifferences(newRouter(cfg, services{}))
		for _, r := range undocumented {
			t.Errorf("switches %s: route missing from v3/openapi.json: %s", name, r)
		}
		for _, r := range unserved {
			t.Errorf("switches %s: v3/openapi.json lists a route that is not served: %s", name, r)
		}
	}
}
