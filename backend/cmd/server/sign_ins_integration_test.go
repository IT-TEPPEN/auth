//go:build integration

package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"testing"
)

func cookieOf(c *client, name string) string {
	u, _ := url.Parse(c.base)
	for _, cookie := range c.http.Jar.Cookies(u) {
		if cookie.Name == name {
			return cookie.Value
		}
	}
	return ""
}

// withoutSignIn is a browser that kept the cookies of c but not the sign-in cookie, like one
// signed in before OIDC_ENABLED was turned on.
func withoutSignIn(c *client) *client {
	u, _ := url.Parse(c.base)
	var kept []*http.Cookie
	for _, cookie := range c.http.Jar.Cookies(u) {
		if cookie.Name != "sign_in" {
			kept = append(kept, cookie)
		}
	}
	jar, _ := cookiejar.New(nil)
	jar.SetCookies(u, kept)
	return &client{t: c.t, base: c.base, http: &http.Client{Jar: jar}, secrets: c.secrets}
}

// Without OIDC_ENABLED, signing in makes no sign-in, and nothing checks one (ADR-027 §3).
func TestSignInsStayOffWithoutOIDC(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "")
	pool, newClient, expect := startApp(t)
	user, _ := signedUp(newClient, "user@example.com", "A001")
	if cookieOf(user, "sign_in") != "" {
		t.Error("sign_in cookie without OIDC_ENABLED")
	}
	expect(user, "POST", "/api/auth/refresh", nil, nil, http.StatusCreated, "")
	expect(user, "POST", "/api/tokens", map[string]any{"usecase": "app1"}, nil, http.StatusOK, "refresh_token")
	var count int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM sign_ins`).Scan(&count); err != nil || count != 0 {
		t.Errorf("sign_ins = %d, %v", count, err)
	}
}

// With OIDC_ENABLED, the password starts a sign-in; refreshing and handing tokens to other
// applications need it, and they end with it (ADR-027 §2–5).
func TestSignIns(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	ctx := context.Background()
	pool, newClient, expect := startApp(t)
	user, userID := signedUp(newClient, "user@example.com", "A001")
	key := cookieOf(user, "sign_in")
	if len(key) != 32 {
		t.Fatalf("sign_in cookie = %q", key)
	}
	var (
		stored, method string
		ended          bool
	)
	if err := pool.QueryRow(ctx, `SELECT key_hash, method, ended FROM sign_ins WHERE user_id = $1`, userID).
		Scan(&stored, &method, &ended); err != nil || stored == key || len(stored) != 64 || method != "pwd" || ended {
		t.Fatalf("sign_ins = %q %q %v, %v", stored, method, ended, err)
	}

	// Refreshing keeps it going.
	if _, err := pool.Exec(ctx, `UPDATE sign_ins SET last_used_at = now() - interval '6 days' WHERE user_id = $1`, userID); err != nil {
		t.Fatal(err)
	}
	expect(user, "POST", "/api/auth/refresh", nil, nil, http.StatusCreated, "")
	var recent bool
	if err := pool.QueryRow(ctx, `SELECT last_used_at > now() - interval '1 minute' FROM sign_ins WHERE user_id = $1`, userID).Scan(&recent); err != nil || !recent {
		t.Errorf("last_used_at not moved: %v", err)
	}
	expect(user, "POST", "/api/tokens", map[string]any{"usecase": "app1"}, nil, http.StatusOK, "refresh_token")

	// A browser without it signs in again; so does one whose sign-in has expired.
	stale := withoutSignIn(user)
	expect(stale, "POST", "/api/auth/refresh", nil, nil, http.StatusUnauthorized, "UTK105")
	expect(stale, "POST", "/api/tokens", map[string]any{"usecase": "app1"}, nil, http.StatusUnauthorized, "UTK105")
	for _, expired := range []string{
		`UPDATE sign_ins SET last_used_at = now() - interval '7 days 1 minute' WHERE user_id = $1`,
		`UPDATE sign_ins SET last_used_at = now(), signed_in_at = now() - interval '30 days 1 minute' WHERE user_id = $1`,
	} {
		if _, err := pool.Exec(ctx, expired, userID); err != nil {
			t.Fatal(err)
		}
		expect(user, "POST", "/api/auth/refresh", nil, nil, http.StatusUnauthorized, "UTK105")
	}

	// Signing out ends it, and a copy of the cookie no longer works.
	again := newClient()
	again.ok("POST", "/api/auth/sign-in", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)
	copied := withoutSignIn(again)
	u, _ := url.Parse(again.base)
	copied.http.Jar.SetCookies(u, []*http.Cookie{{Name: "sign_in", Value: cookieOf(again, "sign_in")}})
	expect(again, "DELETE", "/api/auth/sign-in", nil, nil, http.StatusNoContent, "")
	if cookieOf(again, "sign_in") != "" {
		t.Error("sign_in cookie kept after signing out")
	}
	expect(copied, "POST", "/api/auth/refresh", nil, nil, http.StatusUnauthorized, "")

	// Deactivating the user ends every sign-in.
	third := newClient()
	third.ok("POST", "/api/auth/sign-in", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)
	admin := newClient()
	admin.ok("POST", "/api/auth/sign-in", map[string]any{"email": "admin@example.com", "password": "admin-password"}, nil)
	admin.ok("PATCH", fmt.Sprintf("/api/users/%d/active/0", userID), nil, nil)
	var open int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM sign_ins WHERE user_id = $1 AND NOT ended`, userID).Scan(&open); err != nil || open != 0 {
		t.Errorf("%d sign-ins left open, %v", open, err)
	}
}
