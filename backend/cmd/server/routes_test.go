package main

import (
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

// The Go version serves exactly the Python version's routes (its openapi.json), no more and no less.
func TestRoutesMatchPythonVersion(t *testing.T) {
	missing, extra := httpx.RouteDifferences(newRouter(config.Config{}, services{}))
	for _, r := range missing {
		t.Errorf("missing route: %s", r)
	}
	for _, r := range extra {
		t.Errorf("route not in the Python version: %s", r)
	}
}
