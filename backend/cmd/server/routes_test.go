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
