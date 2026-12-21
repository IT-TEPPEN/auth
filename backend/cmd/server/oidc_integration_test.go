//go:build integration

package main

import (
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"testing"
)

// The JWKS lists the keys of the administrators' key list that other applications may see (the
// signing and the next key), whatever OIDC_ENABLED: the tokens of A and E are verified with it too.
func TestJWKSServesThePublishedKeys(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "")
	newClient := startServer(t, signingKeysDB(t), testLocalKey)

	var kids []string
	for _, k := range readKeys(t, signedInAdmin(newClient).ok("GET", "/api/v3/signing-keys", nil, nil)).Items {
		kids = append(kids, k.KID)
	}
	var jwks struct {
		Keys []struct{ Kid, Kty, Alg, Use, N, E string }
	}
	if err := json.Unmarshal(newClient().ok("GET", "/.well-known/jwks.json", nil, nil), &jwks); err != nil {
		t.Fatal(err)
	}
	var served []string
	for _, k := range jwks.Keys {
		served = append(served, k.Kid)
		if k.Kty != "RSA" || k.Alg != "RS256" || k.Use != "sig" || k.N == "" || k.E == "" {
			t.Errorf("key %+v", k)
		}
	}
	if len(kids) != 2 || !slices.Equal(served, kids) {
		t.Errorf("served %v, key list %v", served, kids)
	}
}

// The discovery document advertises the OIDC routes, so it follows OIDC_ENABLED.
func TestDiscoveryFollowsTheSwitch(t *testing.T) {
	pool := signingKeysDB(t)

	t.Setenv("OIDC_ENABLED", "")
	if status, _ := startServer(t, pool, testLocalKey)().do("GET", "/.well-known/openid-configuration", nil, nil); status != http.StatusNotFound {
		t.Errorf("switched off: %d", status)
	}

	t.Setenv("OIDC_ENABLED", "true")
	var d struct {
		Issuer  string `json:"issuer"`
		JwksURI string `json:"jwks_uri"`
	}
	if err := json.Unmarshal(startServer(t, pool, testLocalKey)().ok("GET", "/.well-known/openid-configuration", nil, nil), &d); err != nil {
		t.Fatal(err)
	}
	issuer := os.Getenv("ISSUER_URL")
	if d.Issuer != issuer || d.JwksURI != issuer+"/.well-known/jwks.json" {
		t.Errorf("issuer %q, jwks_uri %q; ISSUER_URL %q", d.Issuer, d.JwksURI, issuer)
	}
}
