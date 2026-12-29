//go:build integration

package main

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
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

	// With POST (OIDC Core §3.1.2.1), sent on as GET.
	form := strings.TrimPrefix(authorizePath(app, nil), "/oauth2/authorize?")
	res, err := (&http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).
		Post(user.base+"/oauth2/authorize", "application/x-www-form-urlencoded", strings.NewReader(form))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("POST = %d", res.StatusCode)
	}
	codeOf(browse(t, user, res.Header.Get("Location")))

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
	if got := errorOf(browse(t, user, authorizePath(app, url.Values{"request": {"eyJhbGciOiJub25lIn0.e30."}}))); got != "request_not_supported" {
		t.Errorf("request object = %s", got)
	}
	if got := errorOf(browse(t, user, authorizePath(app, url.Values{"scope": {"profile"}}))); got != "invalid_scope" {
		t.Errorf("without openid = %s", got)
	}

	// Errors no app is sent: the request names no app, or a redirect_uri it did not register.
	for _, path := range []string{
		authorizePath("no-such-app", nil),
		authorizePath(app, url.Values{"redirect_uri": {"https://evil.example/cb"}}),
		authorizePath(app, url.Values{"redirect_uri": {"https://evil.example/cb"}, "request": {"eyJhbGciOiJub25lIn0.e30."}}),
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
	cleanup := sessionapp.NewDeleteExpiredAuthorizationRequestsInternalUsecase(sessionapp.DeleteExpiredAuthorizationRequestsInternalDeps{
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
// An app no administrator approved gets a code once the person allows it on the consent screen,
// and access_denied if they refuse (ADR-026 §5).
func TestUnapprovedAppsAskForConsent(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	ctx := context.Background()
	pool, newClient, _ := startApp(t)
	owner, ownerID := signedUp(newClient, "owner@example.com", "A001")
	app := readJSON[appBody](t, owner.ok("POST", "/api/v3/apps", map[string]any{"name": "在庫"}, nil)).ID
	owner.ok("POST", "/api/v3/apps/"+app+"/sso", map[string]any{"client_type": "confidential", "redirect_uris": []string{expenseCallback}}, nil)
	user, userID := signedUp(newClient, "user@example.com", "A002")
	user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)

	consentFor := func(status int, to *url.URL) string {
		t.Helper()
		if status != http.StatusFound || to == nil || to.Path != "/consent" || to.Query().Get("authorization_request") == "" {
			t.Fatalf("redirect = %d %v, want the consent screen", status, to)
		}
		return to.Query().Get("authorization_request")
	}
	back := func(status int, to *url.URL) url.Values {
		t.Helper()
		if status != http.StatusFound || to == nil || !strings.HasPrefix(to.String(), expenseCallback+"?") || to.Query().Get("state") != "xyz" {
			t.Fatalf("redirect = %d %v, want the app", status, to)
		}
		return to.Query()
	}

	// No other site may show the screens in a frame.
	if _, header, _ := user.send("GET", "/api/health-check", nil, nil); header.Get("X-Frame-Options") != "DENY" ||
		header.Get("Content-Security-Policy") != "frame-ancestors 'none'" {
		t.Errorf("framing: %v", header)
	}

	// prompt=none cannot show the screen.
	if got := back(browse(t, user, authorizePath(app, url.Values{"prompt": {"none"}}))).Get("error"); got != "consent_required" {
		t.Errorf("prompt=none = %s", got)
	}

	// The screen shows the app, its owners and what it gets; refusing tells the app access_denied.
	request := consentFor(browse(t, user, authorizePath(app, nil)))
	shown := readJSON[struct {
		App struct {
			ID     string  `json:"id"`
			Name   string  `json:"name"`
			Owners []int64 `json:"owners"`
		} `json:"app"`
		Scopes []string `json:"scopes"`
	}](t, user.ok("GET", "/api/v3/authorization-requests/"+request, nil, nil))
	if shown.App.ID != app || shown.App.Name != "在庫" || len(shown.App.Owners) != 1 || shown.App.Owners[0] != ownerID ||
		strings.Join(shown.Scopes, " ") != "openid profile" {
		t.Errorf("shown = %+v", shown)
	}
	if status, _ := newClient().do("GET", "/api/v3/authorization-requests/"+request, nil, nil); status != http.StatusUnauthorized {
		t.Errorf("not signed in = %d", status)
	}
	user.ok("POST", "/api/v3/authorization-requests/"+request+"/refuse", nil, nil)
	if q := back(browse(t, user, "/oauth2/authorize/callback?id="+request)); q.Get("error") != "access_denied" || q.Get("code") != "" {
		t.Errorf("refused = %v", q)
	}
	for _, path := range []string{"", "/allow", "/refuse"} {
		method := "POST"
		if path == "" {
			method = "GET"
		}
		if status, body := user.do(method, "/api/v3/authorization-requests/"+request+path, nil, nil); status != http.StatusNotFound || !strings.Contains(string(body), "UAZ001") {
			t.Errorf("%s %s after refusing = %d %s", method, path, status, body)
		}
	}

	// Allowing gives a code, and the next sign-in to the app needs no screen.
	request = consentFor(browse(t, user, authorizePath(app, nil)))
	user.ok("POST", "/api/v3/authorization-requests/"+request+"/allow", nil, nil)
	if q := back(browse(t, user, "/oauth2/authorize/callback?id="+request)); q.Get("code") == "" {
		t.Errorf("allowed = %v", q)
	}
	if q := back(browse(t, user, authorizePath(app, url.Values{"prompt": {"none"}}))); q.Get("code") == "" {
		t.Errorf("after allowing = %v", q)
	}
	var scopes []string
	if err := pool.QueryRow(ctx, `SELECT scopes FROM consents WHERE app_id = $1 AND user_id = $2`, app, userID).Scan(&scopes); err != nil ||
		strings.Join(scopes, " ") != "openid profile" {
		t.Errorf("consent = %v, %v", scopes, err)
	}

	// Asking for more shows the screen again; the record keeps only what was added.
	request = consentFor(browse(t, user, authorizePath(app, url.Values{"scope": {"openid profile email"}})))
	user.ok("POST", "/api/v3/authorization-requests/"+request+"/allow", nil, nil)
	back(browse(t, user, "/oauth2/authorize/callback?id="+request))
	var added []string
	if err := pool.QueryRow(ctx, `SELECT ARRAY(SELECT s->>'api_id' || ' ' || (s->>'scope') FROM jsonb_array_elements(details->'added_scopes') s) FROM audit_events WHERE action = 'apps:consent' AND actor_id = $1
		ORDER BY occurred_at DESC LIMIT 1`, strconv.FormatInt(userID, 10)).Scan(&added); err != nil || strings.Join(added, ",") != "api-selfauth email" {
		t.Errorf("added = %v, %v", added, err)
	}

	// Another person sees the screen for themselves.
	other, _ := signedUp(newClient, "other@example.com", "A003")
	other.ok("POST", "/api/auth/sign-in", map[string]any{"email": "other@example.com", "password": "user-password"}, nil)
	consentFor(browse(t, other, authorizePath(app, nil)))
}

func TestAuthorizeStaysOffWithoutOIDC(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "")
	_, newClient, _ := startApp(t)
	if status, to := browse(t, newClient(), authorizePath("app", nil)); status == http.StatusFound || to != nil {
		t.Errorf("switched off = %d %v", status, to)
	}
	user, _ := signedUp(newClient, "user@example.com", "A002")
	if status, _ := user.do("GET", "/api/v3/authorization-requests/x", nil, nil); status != http.StatusNotFound {
		t.Errorf("consent screen's API switched off = %d", status)
	}
	if status, header, _ := user.send("GET", "/api/health-check", nil, nil); status != http.StatusOK || header.Get("X-Frame-Options") != "" {
		t.Errorf("switched off: X-Frame-Options %q", header.Get("X-Frame-Options"))
	}
	status, _, answer := exchange(t, newClient(), codeForm("code", url.Values{"client_id": {"app"}}), "", "")
	if status != http.StatusBadRequest || answer.Error != "unsupported_grant_type" {
		t.Errorf("code exchange switched off = %d %+v", status, answer)
	}
	status, _, answer = exchange(t, newClient(), url.Values{"grant_type": {"refresh_token"}, "refresh_token": {"x"}, "client_id": {"app"}}, "", "")
	if status != http.StatusBadRequest || answer.Error != "unsupported_grant_type" {
		t.Errorf("refresh switched off = %d %+v", status, answer)
	}
	if status, _ := newClient().do("GET", "/oauth2/userinfo", nil, nil); status != http.StatusNotFound {
		t.Errorf("userinfo switched off = %d", status)
	}
	if status, _ := newClient().do("GET", "/oauth2/logout", nil, nil); status != http.StatusNotFound {
		t.Errorf("logout switched off = %d", status)
	}
}
