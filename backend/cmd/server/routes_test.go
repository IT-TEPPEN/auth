package main

import (
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

// Other apps call the routes of the published API (openapi.json, ported from the Python version);
// removing one is a major change. Added routes are not checked here: routeAudit lists every route.
func TestPublishedRoutesAreServed(t *testing.T) {
	missing, _ := httpx.RouteDifferences(newRouter(config.Config{}, services{}))
	for _, r := range missing {
		t.Errorf("missing route: %s", r)
	}
}

// The API document of /api/v3 is written by hand (ADR-018 §6); it must list exactly the routes served.
func TestV3RoutesAreDocumented(t *testing.T) {
	undocumented, unserved := httpx.V3RouteDifferences(newRouter(config.Config{}, services{}))
	for _, r := range undocumented {
		t.Errorf("route missing from v3/openapi.json: %s", r)
	}
	for _, r := range unserved {
		t.Errorf("v3/openapi.json lists a route that is not served: %s", r)
	}
}
