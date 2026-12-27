//go:build integration

package main

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/secret"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessioninfra "github.com/IT-TEPPEN/auth/internal/session/infra"
)

const (
	expenseCallback = "https://expense.example/cb"
	challenge       = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
)

// browse requests path with c's cookies without following the redirect, and returns the status and
// where it points to.
func browse(t *testing.T, c *client, path string) (int, *url.URL) {
	t.Helper()
	noFollow := &http.Client{Jar: c.http.Jar, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	res, err := noFollow.Get(c.base + path)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	location, _ := res.Location()
	return res.StatusCode, location
}

func authorizePath(client string, extra url.Values) string {
	q := url.Values{
		"client_id": {client}, "redirect_uri": {expenseCallback}, "response_type": {"code"},
		"scope": {"openid profile users:read"}, "state": {"xyz"}, "nonce": {"n-1"},
		"code_challenge": {challenge}, "code_challenge_method": {"S256"},
	}
	for k, v := range extra {
		q[k] = v
	}
	return "/oauth2/authorize?" + q.Encode()
}

// An app signs a person in with the authorization code and PKCE (ADR-010 §2). A user who is not
// signed in signs in on the way; the server keeps the request meanwhile.
func TestAppsSignPeopleIn(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	ctx := context.Background()
	pool, newClient, _ := startApp(t)
	owner, _ := signedUp(newClient, "owner@example.com", "A001")
	app := approvedApp(t, newClient, owner, "経費")
	owner.ok("POST", "/api/v3/apps/"+app+"/sso", map[string]any{"client_type": "confidential", "redirect_uris": []string{expenseCallback}}, nil)
	unapproved := readJSON[appBody](t, owner.ok("POST", "/api/v3/apps", map[string]any{"name": "在庫"}, nil)).ID
	owner.ok("POST", "/api/v3/apps/"+unapproved+"/sso", map[string]any{"client_type": "confidential", "redirect_uris": []string{expenseCallback}}, nil)

	codeOf := func(status int, to *url.URL) string {
		t.Helper()
		if status != http.StatusFound || to == nil || !strings.HasPrefix(to.String(), expenseCallback+"?") || to.Query().Get("state") != "xyz" {
			t.Fatalf("redirect = %d %v", status, to)
		}
		code := to.Query().Get("code")
		var scopes string
		var userID int64
		if err := pool.QueryRow(ctx, `SELECT scopes, user_id FROM authorization_requests WHERE code_hash = $1`, secret.Hash(code)).
			Scan(&scopes, &userID); err != nil || scopes != "openid profile" || userID == 0 {
			t.Errorf("stored code = %q %d, %v", scopes, userID, err)
		}
		return code
	}
	signInFor := func(status int, to *url.URL) string {
		t.Helper()
		if status != http.StatusFound || to == nil || to.Path != "/sign-in" || to.Query().Get("authorization_request") == "" {
			t.Fatalf("redirect = %d %v, want the sign-in screen", status, to)
		}
		return to.Query().Get("authorization_request")
	}
	errorOf := func(status int, to *url.URL) string {
		t.Helper()
		if status != http.StatusFound || to == nil || !strings.HasPrefix(to.String(), expenseCallback+"?") || to.Query().Get("state") != "xyz" {
			t.Fatalf("redirect = %d %v, want an error for the app", status, to)
		}
		for _, r := range to.Query().Get("error_description") {
			if r < 0x20 || r > 0x7e {
				t.Errorf("error_description %q is not ASCII (RFC 6749 §4.1.2.1)", to.Query().Get("error_description"))
				break
			}
		}
		return to.Query().Get("error")
	}

	// Not signed in: to the sign-in screen, then back with a code. users:read is not granted, so it goes.
	user := newClient()
	request := signInFor(browse(t, user, authorizePath(app, nil)))
	if status, _ := browse(t, user, "/oauth2/authorize/callback?id="+request); status != http.StatusFound {
		t.Errorf("callback before signing in = %d", status)
	}
	user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "owner@example.com", "password": "user-password"}, nil)
	codeOf(browse(t, user, "/oauth2/authorize/callback?id="+request))
	if status, _ := browse(t, user, "/oauth2/authorize/callback?id="+request); status != http.StatusBadRequest {
		t.Errorf("second callback = %d", status)
	}

	// Signed in: a code at once, also with prompt=none.
	codeOf(browse(t, user, authorizePath(app, nil)))
	codeOf(browse(t, user, authorizePath(app, url.Values{"prompt": {"none"}})))

	// prompt=login: the sign-in before the request will not do, a new one will.
	request = signInFor(browse(t, user, authorizePath(app, url.Values{"prompt": {"login"}})))
	signInFor(browse(t, user, "/oauth2/authorize/callback?id="+request))
	user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "owner@example.com", "password": "user-password"}, nil)
	codeOf(browse(t, user, "/oauth2/authorize/callback?id="+request))

	// Errors the app is told of.
	if got := errorOf(browse(t, newClient(), authorizePath(app, url.Values{"prompt": {"none"}}))); got != "login_required" {
		t.Errorf("prompt=none without signing in = %s", got)
	}
	if got := errorOf(browse(t, user, authorizePath(app, url.Values{"code_challenge": {""}}))); got != "invalid_request" {
		t.Errorf("without PKCE = %s", got)
	}
	if got := errorOf(browse(t, user, authorizePath(app, url.Values{"code_challenge_method": {"plain"}}))); got != "invalid_request" {
		t.Errorf("plain PKCE = %s", got)
	}
	if got := errorOf(browse(t, user, authorizePath(app, url.Values{"scope": {"profile"}}))); got != "invalid_scope" {
		t.Errorf("without openid = %s", got)
	}
	if got := errorOf(browse(t, user, authorizePath(unapproved, nil))); got != "access_denied" {
		t.Errorf("unapproved app = %s", got)
	}

	// Errors no app is sent: the request names no app, or a redirect_uri it did not register.
	for _, path := range []string{
		authorizePath("no-such-app", nil),
		authorizePath(app, url.Values{"redirect_uri": {"https://evil.example/cb"}}),
		"/oauth2/authorize/callback?id=no-such-request",
	} {
		if status, to := browse(t, user, path); status != http.StatusBadRequest || to != nil {
			t.Errorf("%s = %d %v", path, status, to)
		}
	}

	// Requests that expired more than a day ago go.
	if _, err := pool.Exec(ctx, `UPDATE authorization_requests SET expires_at = now() - interval '25 hours'
		WHERE id = (SELECT min(id) FROM authorization_requests)`); err != nil {
		t.Fatal(err)
	}
	var before, after int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM authorization_requests`).Scan(&before)
	cleanup := sessionapp.NewDeleteExpiredAuthorizationRequestsUsecase(sessionapp.DeleteExpiredAuthorizationRequestsDeps{
		AuthorizationRequestRepository: sessioninfra.NewPostgresAuthorizationRequestRepository(database.NewDB(pool)),
	})
	if err := cleanup.Run(ctx); err != nil {
		t.Fatal(err)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM authorization_requests`).Scan(&after)
	if after != before-1 {
		t.Errorf("rows %d -> %d", before, after)
	}
}

// Without OIDC_ENABLED, /oauth2/authorize is not served.
func TestAuthorizeStaysOffWithoutOIDC(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "")
	_, newClient, _ := startApp(t)
	if status, to := browse(t, newClient(), authorizePath("app", nil)); status == http.StatusFound || to != nil {
		t.Errorf("switched off = %d %v", status, to)
	}
}
