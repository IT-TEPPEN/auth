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

// Changing the password ends every sign-in: the other browser, a copy of this one's cookies, and the
// apps used from them. This browser goes on with a new sign-in, and so do the apps allowed to act while
// the person is away. Deactivating the user stops those too, and for good (ADR-027 §5).
func TestChangingThePasswordEndsEverySignIn(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	here, userID := signedUp(newClient, "owner@example.com", "A001")
	clientID := approvedApp(t, newClient, here, "経費")
	here.ok("POST", "/api/v3/apps/"+clientID+"/sso", map[string]any{"client_type": "public", "redirect_uris": []string{expenseCallback}}, nil)
	elsewhere := newClient()
	elsewhere.ok("POST", "/api/auth/sign-in", map[string]any{"email": "owner@example.com", "password": "user-password"}, nil)
	app := newClient()
	present := authorizePath(clientID, url.Values{"scope": {"openid"}})
	away := authorizePath(clientID, url.Values{"scope": {"openid offline_access"}})
	codeFrom := func(c *client, path string) string {
		t.Helper()
		status, to := browse(t, c, path)
		if status != http.StatusFound || to.Query().Get("code") == "" {
			t.Fatalf("authorize = %d %v", status, to)
		}
		return to.Query().Get("code")
	}
	trade := func(code string) (int, tokenAnswer) {
		t.Helper()
		status, _, answer := exchange(t, app, codeForm(code, url.Values{"client_id": {clientID}}), "", "")
		return status, answer
	}
	refreshTokenFrom := func(c *client, path string) string {
		t.Helper()
		status, answer := trade(codeFrom(c, path))
		if status != http.StatusOK || answer.RefreshToken == "" {
			t.Fatalf("exchange = %d %+v", status, answer)
		}
		return answer.RefreshToken
	}
	stopped := func(when, token string) {
		t.Helper()
		if status, _, answer := exchange(t, app, refreshForm(token, clientID, nil), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
			t.Errorf("%s = %d %+v", when, status, answer)
		}
	}

	_, consent := browse(t, elsewhere, away)
	request := consent.Query().Get("authorization_request")
	elsewhere.ok("POST", "/api/v3/authorization-requests/"+request+"/allow", nil, nil)
	whileAway := refreshTokenFrom(elsewhere, "/oauth2/authorize/callback?id="+request)
	whilePresent := refreshTokenFrom(elsewhere, present)
	untraded := codeFrom(elsewhere, present)
	u, _ := url.Parse(here.base)
	copied := newClient()
	copied.http.Jar.SetCookies(u, here.http.Jar.Cookies(u))

	here.ok("PATCH", "/api/auth/password", map[string]any{"password": "user-password", "new_password": "another-password"}, nil)

	for name, c := range map[string]*client{"the other browser": elsewhere, "the copied cookies": copied} {
		if status, body := c.do("POST", "/api/auth/refresh", nil, nil); status != http.StatusUnauthorized {
			t.Errorf("%s: refresh = %d %s", name, status, body)
		}
		if status, to := browse(t, c, present); to == nil || to.Path != "/sign-in" {
			t.Errorf("%s: authorize = %d %v, want the sign-in screen", name, status, to)
		}
	}
	stopped("the app on the other browser", whilePresent)
	if status, answer := trade(untraded); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("code from before = %d %+v", status, answer)
	}

	here.ok("POST", "/api/auth/refresh", nil, nil)
	refreshTokenFrom(here, present)
	status, _, answer := exchange(t, app, refreshForm(whileAway, clientID, nil), "", "")
	if status != http.StatusOK || answer.RefreshToken == "" {
		t.Fatalf("while away = %d %+v", status, answer)
	}

	admin := newClient()
	admin.ok("POST", "/api/auth/sign-in", map[string]any{"email": "admin@example.com", "password": "admin-password"}, nil)
	admin.ok("PATCH", fmt.Sprintf("/api/users/%d/active/0?force=1", userID), nil, nil)
	stopped("while away, deactivated", answer.RefreshToken)
	admin.ok("PATCH", fmt.Sprintf("/api/users/%d/active/1", userID), nil, nil)
	stopped("while away, active again", answer.RefreshToken)
}
