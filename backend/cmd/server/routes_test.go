package main

import (
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

// newRoutes are the routes the Go version adds to the Python version's, with the decision that added them.
// They follow the Python version's conventions but are not in its openapi.json, so a wrong method
// on them answers 404 instead of 405.
var newRoutes = map[string]string{
	"PATCH /api/users/{}/active/{}": "ADR-013",
}

// The Go version serves every route of the Python version (its openapi.json), and beyond them only newRoutes.
func TestRoutesMatchPythonVersion(t *testing.T) {
	missing, extra := httpx.RouteDifferences(newRouter(config.Config{}, services{}))
	for _, r := range missing {
		t.Errorf("missing route: %s", r)
	}
	served := map[string]bool{}
	for _, r := range extra {
		served[r] = true
		if _, ok := newRoutes[r]; !ok {
			t.Errorf("route not in the Python version: %s (add it to newRoutes with its decision)", r)
		}
	}
	for r := range newRoutes {
		if !served[r] {
			t.Errorf("newRoutes has %s, which is no longer served", r)
		}
	}
}
