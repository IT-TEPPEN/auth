//go:build integration

package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

// verifier is the code_verifier of challenge (RFC 7636 Appendix B).
const verifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"

type tokenAnswer struct {
	AccessToken     string `json:"access_token"`
	TokenType       string `json:"token_type"`
	IssuedTokenType string `json:"issued_token_type"`
	ExpiresIn       int64  `json:"expires_in"`
	Scope           string `json:"scope"`
	IDToken         string `json:"id_token"`
	RefreshToken    string `json:"refresh_token"`
	Error           string `json:"error"`
}

// exchange posts form to the token endpoint, with the client_secret in the Authorization header
// (client_secret_basic) when basic is not "".
func exchange(t *testing.T, c *client, form url.Values, clientID, basic string) (int, http.Header, tokenAnswer) {
	t.Helper()
	req, err := http.NewRequest("POST", c.base+"/oauth2/token", strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if basic != "" {
		req.SetBasicAuth(url.QueryEscape(clientID), url.QueryEscape(basic))
	}
	res, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	checkErrorDescription(t, body)
	return res.StatusCode, res.Header, readJSON[tokenAnswer](t, body)
}

func codeForm(code string, extra url.Values) url.Values {
	form := url.Values{
		"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {expenseCallback}, "code_verifier": {verifier},
	}
	for k, v := range extra {
		form[k] = v
	}
	return form
}

// An app trades the authorization code for the person's ID token and access token, once, proving
// itself with its client_secret or, if public, with PKCE alone (ADR-010 §2).
func TestAppsTradeCodesForTokens(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	ctx := context.Background()
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey) // with keys to sign the tokens
	owner, ownerNumber := signedUp(newClient, "owner@example.com", "A001")
	ownerID := strconv.FormatInt(ownerNumber, 10)
	confidential := approvedApp(t, newClient, owner, "経費")
	public := approvedApp(t, newClient, owner, "勤怠")
	for app, clientType := range map[string]string{confidential: "confidential", public: "public"} {
		owner.ok("POST", "/api/v3/apps/"+app+"/sso", map[string]any{"client_type": clientType, "redirect_uris": []string{expenseCallback}}, nil)
	}
	clientSecret := readJSON[struct {
		Value string `json:"value"`
	}](t, owner.ok("POST", "/api/v3/apps/"+confidential+"/sso/client-secrets", map[string]any{"name": "本番", "expires_in_days": 30}, nil)).Value

	user := newClient()
	user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "owner@example.com", "password": "user-password"}, nil)
	codeFor := func(app string) string {
		t.Helper()
		status, to := browse(t, user, authorizePath(app, url.Values{"scope": {"openid profile email"}}))
		if status != http.StatusFound || to.Query().Get("code") == "" {
			t.Fatalf("authorize = %d %v", status, to)
		}
		return to.Query().Get("code")
	}
	app := newClient()

	// client_secret_post.
	code := codeFor(confidential)
	status, header, answer := exchange(t, app, codeForm(code, url.Values{"client_id": {confidential}, "client_secret": {clientSecret}}), "", "")
	if status != http.StatusOK || answer.TokenType != "Bearer" || answer.Scope != "email openid profile" || answer.ExpiresIn <= 0 {
		t.Fatalf("exchange = %d %+v", status, answer)
	}
	if header.Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q", header.Get("Cache-Control"))
	}
	issuer := os.Getenv("ISSUER_URL")
	idHeader, id := verified(t, app, answer.IDToken, confidential)
	if idHeader["typ"] != "JWT" || id["sub"] != ownerID || id["nonce"] != "n-1" || id["name"] != "山田 太郎" ||
		id["email"] != "owner@example.com" || id["email_verified"] != false || id["auth_time"] == nil || id["employee_num"] != nil {
		t.Errorf("ID token = %v %v", idHeader, id)
	}
	if amr, _ := id["amr"].([]any); len(amr) != 1 || amr[0] != "pwd" {
		t.Errorf("amr = %v", id["amr"])
	}
	accessHeader, access := verified(t, app, answer.AccessToken, issuer+"/api")
	if accessHeader["typ"] != "at+jwt" || access["sub"] != ownerID || access["client_id"] != confidential || access["scope"] != "email openid profile" {
		t.Errorf("access token = %v %v", accessHeader, access)
	}

	// The same code again: refused and recorded; the sign-in goes on.
	status, _, answer = exchange(t, app, codeForm(code, url.Values{"client_id": {confidential}, "client_secret": {clientSecret}}), "", "")
	if status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("second exchange = %d %+v", status, answer)
	}
	var issued, reused int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE result = 'success' AND actor_id = $1 AND details->>'client_id' = $2),
		       count(*) FILTER (WHERE result = 'failure' AND reason = 'code_reused' AND target_id = $1 AND details->>'issued_to' = $2)
		FROM audit_events WHERE action = 'user_tokens:issue'`, ownerID, confidential).Scan(&issued, &reused); err != nil || issued != 1 || reused != 1 {
		t.Errorf("audit: issued %d, reused %d, %v", issued, reused, err)
	}
	codeFor(confidential)

	// client_secret_basic. A wrong code_verifier, redirect_uri or app does not use up the code.
	code = codeFor(confidential)
	for name, form := range map[string]url.Values{
		"wrong code_verifier":  codeForm(code, url.Values{"code_verifier": {verifier[:42] + "A"}}),
		"no code_verifier":     codeForm(code, url.Values{"code_verifier": {""}}),
		"another redirect_uri": codeForm(code, url.Values{"redirect_uri": {"https://expense.example/other"}}),
		"unknown code":         codeForm("not-a-code", nil),
	} {
		if status, _, answer := exchange(t, app, form, confidential, clientSecret); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
			t.Errorf("%s = %d %+v", name, status, answer)
		}
	}
	if status, _, answer := exchange(t, app, codeForm(code, url.Values{"client_id": {public}}), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("another app's code = %d %+v", status, answer)
	}
	for name, basic := range map[string]string{"wrong client_secret": "auth_cs_wrong", "no client_secret": ""} {
		form := codeForm(code, url.Values{"client_id": {confidential}})
		status, header, answer := exchange(t, app, form, confidential, basic)
		if status != http.StatusUnauthorized || answer.Error != "invalid_client" {
			t.Errorf("%s = %d %+v", name, status, answer)
		}
		if challenge := header.Get("WWW-Authenticate"); (basic != "") != strings.HasPrefix(challenge, "Basic ") {
			t.Errorf("%s: WWW-Authenticate %q", name, challenge)
		}
	}
	if status, _, answer := exchange(t, app, codeForm(code, nil), confidential, clientSecret); status != http.StatusOK || answer.IDToken == "" {
		t.Errorf("client_secret_basic = %d %+v", status, answer)
	}

	// A public app sends no client_secret.
	code = codeFor(public)
	if status, _, answer := exchange(t, app, codeForm(code, url.Values{"client_id": {public}, "client_secret": {clientSecret}}), "", ""); status != http.StatusUnauthorized || answer.Error != "invalid_client" {
		t.Errorf("public app with a client_secret = %d %+v", status, answer)
	}
	if status, _, answer := exchange(t, app, codeForm(code, url.Values{"client_id": {public}}), "", ""); status != http.StatusOK || answer.IDToken == "" {
		t.Errorf("public app = %d %+v", status, answer)
	}

	// Signed out since the code was issued: refused.
	code = codeFor(public)
	user.ok("DELETE", "/api/auth/sign-in", nil, nil)
	if status, _, answer := exchange(t, app, codeForm(code, url.Values{"client_id": {public}}), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("after signing out = %d %+v", status, answer)
	}
}

func refreshForm(token, clientID string, extra url.Values) url.Values {
	form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {token}, "client_id": {clientID}}
	for k, v := range extra {
		form[k] = v
	}
	return form
}

// The code is traded for a refresh token too. Each use replaces it; an old one that comes back after
// the grace stops the refresh tokens of the sign-in (ADR-027 §7).
func TestAppsRefreshTheTokens(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	ctx := context.Background()
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	owner, ownerNumber := signedUp(newClient, "owner@example.com", "A001")
	ownerID := strconv.FormatInt(ownerNumber, 10)
	confidential := approvedApp(t, newClient, owner, "経費")
	public := approvedApp(t, newClient, owner, "勤怠")
	for app, clientType := range map[string]string{confidential: "confidential", public: "public"} {
		owner.ok("POST", "/api/v3/apps/"+app+"/sso", map[string]any{"client_type": clientType, "redirect_uris": []string{expenseCallback}}, nil)
	}
	clientSecret := readJSON[struct {
		Value string `json:"value"`
	}](t, owner.ok("POST", "/api/v3/apps/"+confidential+"/sso/client-secrets", map[string]any{"name": "本番", "expires_in_days": 30}, nil)).Value
	user := newClient()
	user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "owner@example.com", "password": "user-password"}, nil)
	app := newClient()
	traded := func(clientID string, extra url.Values) (string, tokenAnswer) {
		t.Helper()
		status, to := browse(t, user, authorizePath(clientID, url.Values{"scope": {"openid profile email"}}))
		if status != http.StatusFound || to.Query().Get("code") == "" {
			t.Fatalf("authorize = %d %v", status, to)
		}
		code := to.Query().Get("code")
		form := codeForm(code, url.Values{"client_id": {clientID}})
		for k, v := range extra {
			form[k] = v
		}
		status, _, answer := exchange(t, app, form, "", "")
		if status != http.StatusOK || answer.RefreshToken == "" {
			t.Fatalf("exchange = %d %+v", status, answer)
		}
		return code, answer
	}

	_, first := traded(public, nil)
	var lastUsed time.Time
	if err := pool.QueryRow(ctx, `
		SELECT s.last_used_at FROM sign_ins s JOIN refresh_tokens t ON t.sign_in_id = s.id LIMIT 1`).Scan(&lastUsed); err != nil {
		t.Fatal(err)
	}
	status, header, second := exchange(t, app, refreshForm(first.RefreshToken, public, nil), "", "")
	if status != http.StatusOK || second.RefreshToken == "" || second.RefreshToken == first.RefreshToken || second.Scope != "email openid profile" {
		t.Fatalf("refresh = %d %+v", status, second)
	}
	if header.Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q", header.Get("Cache-Control"))
	}
	_, firstID := verified(t, app, first.IDToken, public)
	_, id := verified(t, app, second.IDToken, public)
	if id["sub"] != ownerID || id["nonce"] != nil || id["auth_time"] != firstID["auth_time"] || id["name"] != "山田 太郎" {
		t.Errorf("refreshed ID token = %v", id)
	}
	_, access := verified(t, app, second.AccessToken, os.Getenv("ISSUER_URL")+"/api")
	if access["sub"] != ownerID || access["client_id"] != public {
		t.Errorf("refreshed access token = %v", access)
	}
	var usedNow time.Time
	if err := pool.QueryRow(ctx, `
		SELECT s.last_used_at FROM sign_ins s JOIN refresh_tokens t ON t.sign_in_id = s.id LIMIT 1`).Scan(&usedNow); err != nil || !usedNow.After(lastUsed) {
		t.Errorf("the sign-in is not used: %v -> %v, %v", lastUsed, usedNow, err)
	}

	// Within the grace, the token just replaced is taken too.
	status, _, third := exchange(t, app, refreshForm(first.RefreshToken, public, nil), "", "")
	if status != http.StatusOK || third.RefreshToken == "" {
		t.Fatalf("within the grace = %d %+v", status, third)
	}
	// Narrower scopes only.
	status, _, fourth := exchange(t, app, refreshForm(third.RefreshToken, public, url.Values{"scope": {"openid email"}}), "", "")
	if status != http.StatusOK || fourth.Scope != "email openid" {
		t.Errorf("narrower = %d %+v", status, fourth)
	}
	if status, _, answer := exchange(t, app, refreshForm(fourth.RefreshToken, public, url.Values{"scope": {"openid offline_access"}}), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_scope" {
		t.Errorf("wider = %d %+v", status, answer)
	}
	// The refused request left the token as it was.
	if status, _, fourth = exchange(t, app, refreshForm(fourth.RefreshToken, public, url.Values{"scope": {"openid email"}}), "", ""); status != http.StatusOK {
		t.Errorf("after the refused scope = %d %+v", status, fourth)
	}
	if status, _, answer := exchange(t, app, refreshForm(fourth.RefreshToken, confidential, nil), confidential, clientSecret); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("another app's token = %d %+v", status, answer)
	}
	if status, _, answer := exchange(t, app, refreshForm("not-a-token", public, nil), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("unknown token = %d %+v", status, answer)
	}

	// A confidential app authenticates as for the code.
	_, secretFirst := traded(confidential, url.Values{"client_secret": {clientSecret}})
	if status, _, answer := exchange(t, app, refreshForm(secretFirst.RefreshToken, confidential, nil), "", ""); status != http.StatusUnauthorized || answer.Error != "invalid_client" {
		t.Errorf("no client_secret = %d %+v", status, answer)
	}
	status, _, secretSecond := exchange(t, app, refreshForm(secretFirst.RefreshToken, confidential, nil), confidential, clientSecret)
	if status != http.StatusOK {
		t.Fatalf("confidential refresh = %d %+v", status, secretSecond)
	}

	// After the grace, an old token stops every refresh token of the sign-in, the other app's too.
	if _, err := pool.Exec(ctx, `UPDATE refresh_tokens SET rotated_at = rotated_at - interval '1 minute'`); err != nil {
		t.Fatal(err)
	}
	if status, _, answer := exchange(t, app, refreshForm(second.RefreshToken, public, nil), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("reused = %d %+v", status, answer)
	}
	if status, _, answer := exchange(t, app, refreshForm(fourth.RefreshToken, public, nil), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("current after reuse = %d %+v", status, answer)
	}
	if status, _, answer := exchange(t, app, refreshForm(secretSecond.RefreshToken, confidential, nil), confidential, clientSecret); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("other app after reuse = %d %+v", status, answer)
	}
	var reused, refreshed int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE result = 'failure' AND reason = 'refresh_token_reused' AND target_id = $1 AND details->>'issued_to' = $2),
		       count(*) FILTER (WHERE result = 'success' AND details->>'grant_type' = 'refresh_token')
		FROM audit_events WHERE action = 'user_tokens:issue'`, ownerID, public).Scan(&reused, &refreshed); err != nil || reused != 1 || refreshed != 5 {
		t.Errorf("audit: reused %d, refreshed %d, %v", reused, refreshed, err)
	}

	// The sign-in goes on: a new code gives a new refresh token.
	code, again := traded(public, nil)
	// The same code again stops the refresh token of its first trade.
	if status, _, answer := exchange(t, app, codeForm(code, url.Values{"client_id": {public}}), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("code reused = %d %+v", status, answer)
	}
	if status, _, answer := exchange(t, app, refreshForm(again.RefreshToken, public, nil), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("after the code was reused = %d %+v", status, answer)
	}

	// An app whose approval is withdrawn stops at its next refresh, and gets nothing for a code it holds.
	_, approved := traded(public, nil)
	_, last := traded(confidential, url.Values{"client_secret": {clientSecret}})
	_, held := browse(t, user, authorizePath(public, url.Values{"scope": {"openid"}}))
	signedInAdmin(newClient).ok("DELETE", "/api/v3/apps/"+public+"/approval", nil, nil)
	if status, _, answer := exchange(t, app, codeForm(held.Query().Get("code"), url.Values{"client_id": {public}}), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("code after the approval was withdrawn = %d %+v", status, answer)
	}
	// Trying again long after is no reuse of an old token: the other app's token still works.
	for range 2 {
		if status, _, answer := exchange(t, app, refreshForm(approved.RefreshToken, public, nil), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
			t.Errorf("approval withdrawn = %d %+v", status, answer)
		}
		if _, err := pool.Exec(ctx, `UPDATE refresh_tokens SET rotated_at = rotated_at - interval '1 minute'`); err != nil {
			t.Fatal(err)
		}
	}
	status, _, last = exchange(t, app, refreshForm(last.RefreshToken, confidential, nil), confidential, clientSecret)
	if status != http.StatusOK {
		t.Errorf("the other app = %d %+v", status, last)
	}

	// Signing out stops them too.
	user.ok("DELETE", "/api/auth/sign-in", nil, nil)
	if status, _, answer := exchange(t, app, refreshForm(last.RefreshToken, confidential, nil), confidential, clientSecret); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("after signing out = %d %+v", status, answer)
	}
}

// offline_access: only an approved app gets it, once the person allows it on the consent screen. Its
// refresh token outlives the sign-in; the consent lasts a year (ADR-027 §6).
func TestApprovedAppsActWhileThePersonIsAway(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	ctx := context.Background()
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	owner, ownerNumber := signedUp(newClient, "owner@example.com", "A001")
	approved := approvedApp(t, newClient, owner, "経費")
	unapproved := readJSON[appBody](t, owner.ok("POST", "/api/v3/apps", map[string]any{"name": "在庫"}, nil)).ID
	for _, app := range []string{approved, unapproved} {
		owner.ok("POST", "/api/v3/apps/"+app+"/sso", map[string]any{"client_type": "public", "redirect_uris": []string{expenseCallback}}, nil)
	}
	user := newClient()
	user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "owner@example.com", "password": "user-password"}, nil)
	app := newClient()
	offline := url.Values{"scope": {"openid offline_access"}}
	consentFor := func(status int, to *url.URL) string {
		t.Helper()
		if status != http.StatusFound || to == nil || to.Path != "/consent" {
			t.Fatalf("redirect = %d %v, want the consent screen", status, to)
		}
		return to.Query().Get("authorization_request")
	}
	trade := func(clientID, path string) tokenAnswer {
		t.Helper()
		status, to := browse(t, user, path)
		if status != http.StatusFound || to.Query().Get("code") == "" {
			t.Fatalf("authorize = %d %v", status, to)
		}
		status, _, answer := exchange(t, app, codeForm(to.Query().Get("code"), url.Values{"client_id": {clientID}}), "", "")
		if status != http.StatusOK || answer.RefreshToken == "" {
			t.Fatalf("exchange = %d %+v", status, answer)
		}
		return answer
	}

	// The approved app asks for it: the consent screen first, even though the app is approved.
	request := consentFor(browse(t, user, authorizePath(approved, offline)))
	user.ok("POST", "/api/v3/authorization-requests/"+request+"/allow", nil, nil)
	first := trade(approved, "/oauth2/authorize/callback?id="+request)
	if first.Scope != "offline_access openid" {
		t.Errorf("scope = %q", first.Scope)
	}
	// Allowed once, the next sign-in needs no screen.
	trade(approved, authorizePath(approved, offline))

	// An app no administrator approved does not get it: it is dropped, as other scopes are.
	request = consentFor(browse(t, user, authorizePath(unapproved, offline)))
	user.ok("POST", "/api/v3/authorization-requests/"+request+"/allow", nil, nil)
	if answer := trade(unapproved, "/oauth2/authorize/callback?id="+request); answer.Scope != "openid" {
		t.Errorf("unapproved scope = %q", answer.Scope)
	}

	// Signing out stops the others, not the offline one; nor does refreshing it keep the sign-in going.
	var signIn string
	var lastUsed time.Time
	if err := pool.QueryRow(ctx, `SELECT s.id, s.last_used_at FROM sign_ins s JOIN refresh_tokens t ON t.sign_in_id = s.id
		WHERE t.offline LIMIT 1`).Scan(&signIn, &lastUsed); err != nil {
		t.Fatal(err)
	}
	user.ok("DELETE", "/api/auth/sign-in", nil, nil)
	status, _, second := exchange(t, app, refreshForm(first.RefreshToken, approved, nil), "", "")
	if status != http.StatusOK || second.Scope != "offline_access openid" {
		t.Fatalf("offline refresh after signing out = %d %+v", status, second)
	}
	var usedNow time.Time
	if err := pool.QueryRow(ctx, `SELECT last_used_at FROM sign_ins WHERE id = $1`, signIn).Scan(&usedNow); err != nil || !usedNow.Equal(lastUsed) {
		t.Errorf("the sign-in was used: %v -> %v, %v", lastUsed, usedNow, err)
	}

	// A year after the consent screen, it stops, and the next sign-in shows the screen again.
	if _, err := pool.Exec(ctx, `UPDATE consents SET offline_access_given_at = offline_access_given_at - interval '366 days'
		WHERE app_id = $1 AND user_id = $2`, approved, ownerNumber); err != nil {
		t.Fatal(err)
	}
	if status, _, answer := exchange(t, app, refreshForm(second.RefreshToken, approved, nil), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("a year later = %d %+v", status, answer)
	}
	user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "owner@example.com", "password": "user-password"}, nil)
	request = consentFor(browse(t, user, authorizePath(approved, offline)))
	user.ok("POST", "/api/v3/authorization-requests/"+request+"/allow", nil, nil)
	renewed := trade(approved, "/oauth2/authorize/callback?id="+request)

	// Unused for 90 days, it stops too.
	if _, err := pool.Exec(ctx, `UPDATE refresh_tokens SET created_at = created_at - interval '91 days' WHERE offline AND rotated_at IS NULL`); err != nil {
		t.Fatal(err)
	}
	if status, _, answer := exchange(t, app, refreshForm(renewed.RefreshToken, approved, nil), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("unused for 90 days = %d %+v", status, answer)
	}
}

// userinfo answers the person's claims as they are now, for the scopes of the app's access token
// (ADR-028).
func TestAppsReadUserInfo(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	owner, ownerNumber := signedUp(newClient, "owner@example.com", "A001")
	ownerID := strconv.FormatInt(ownerNumber, 10)
	app := approvedApp(t, newClient, owner, "経費")
	owner.ok("POST", "/api/v3/apps/"+app+"/sso", map[string]any{"client_type": "public", "redirect_uris": []string{expenseCallback}}, nil)
	user := newClient()
	user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "owner@example.com", "password": "user-password"}, nil)
	caller := newClient()
	tokensFor := func(scope string) tokenAnswer {
		t.Helper()
		status, to := browse(t, user, authorizePath(app, url.Values{"scope": {scope}}))
		if status != http.StatusFound || to.Query().Get("code") == "" {
			t.Fatalf("authorize = %d %v", status, to)
		}
		status, _, answer := exchange(t, caller, codeForm(to.Query().Get("code"), url.Values{"client_id": {app}}), "", "")
		if status != http.StatusOK {
			t.Fatalf("exchange = %d %+v", status, answer)
		}
		return answer
	}
	read := func(method, token string) (int, http.Header, map[string]any) {
		t.Helper()
		var body io.Reader
		req, err := http.NewRequest(method, caller.base+"/oauth2/userinfo", nil)
		if method == "POST" {
			body = strings.NewReader(url.Values{"access_token": {token}}.Encode())
			req, err = http.NewRequest(method, caller.base+"/oauth2/userinfo", body)
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		} else if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if err != nil {
			t.Fatal(err)
		}
		res, err := caller.http.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var claims map[string]any
		_ = json.NewDecoder(res.Body).Decode(&claims)
		return res.StatusCode, res.Header, claims
	}

	answer := tokensFor("openid profile email")
	status, header, claims := read("GET", answer.AccessToken)
	want := map[string]any{
		"sub": ownerID, "name": "山田 太郎", "family_name": "山田", "given_name": "太郎", "employee_num": "A001",
		"email": "owner@example.com", "email_verified": false,
	}
	if status != http.StatusOK || !reflect.DeepEqual(claims, want) || header.Get("Cache-Control") != "no-store" {
		t.Errorf("userinfo = %d %v %v", status, claims, header)
	}

	// The values of now, not of the sign-in; the token in the form works too.
	user.ok("PATCH", "/api/users", map[string]any{"employee_num": "A009", "last_name": "山田", "first_name": "花子", "phs_number": "1234"}, nil)
	if status, _, claims := read("POST", answer.AccessToken); status != http.StatusOK || claims["given_name"] != "花子" ||
		claims["employee_num"] != "A009" || claims["phs_number"] != "1234" {
		t.Errorf("after the change = %d %v", status, claims)
	}

	// Only openid: sub alone.
	if _, _, claims := read("GET", tokensFor("openid").AccessToken); !reflect.DeepEqual(claims, map[string]any{"sub": ownerID}) {
		t.Errorf("openid = %v", claims)
	}

	// A token narrowed to leave openid out was not given for signing in.
	status, _, narrowed := exchange(t, caller, refreshForm(answer.RefreshToken, app, url.Values{"scope": {"profile"}}), "", "")
	if status != http.StatusOK {
		t.Fatalf("narrowing = %d %+v", status, narrowed)
	}
	if status, header, claims := read("GET", narrowed.AccessToken); status != http.StatusForbidden || claims["error"] != "insufficient_scope" ||
		header.Get("WWW-Authenticate") != `Bearer error="insufficient_scope", scope="openid"` {
		t.Errorf("without openid = %d %v %v", status, claims, header)
	}

	// No token, a broken one, and a deactivated person's.
	if status, _, claims := read("GET", ""); status != http.StatusUnauthorized || claims["error"] != "invalid_request" {
		t.Errorf("no token = %d %v", status, claims)
	}
	if status, header, claims := read("GET", answer.AccessToken+"x"); status != http.StatusUnauthorized || claims["error"] != "invalid_token" ||
		header.Get("WWW-Authenticate") != `Bearer error="invalid_token"` {
		t.Errorf("broken token = %d %v %v", status, claims, header)
	}
	admin := newClient()
	admin.ok("POST", "/api/auth/sign-in", map[string]any{"email": "admin@example.com", "password": "admin-password"}, nil)
	admin.ok("PATCH", "/api/users/"+ownerID+"/active/0?force=1", nil, nil) // the app's only owner
	if status, _, claims := read("GET", answer.AccessToken); status != http.StatusUnauthorized || claims["error"] != "invalid_token" {
		t.Errorf("deactivated = %d %v", status, claims)
	}
}

// An app signs the person out with the ID token it got for them (RP-Initiated Logout). The browser's
// sign-in and the screen's session both stop, as the screen's sign-out does (ADR-027 §3, §5).
func TestAppsSignPeopleOut(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	ctx := context.Background()
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	owner, ownerNumber := signedUp(newClient, "owner@example.com", "A001")
	_, _ = signedUp(newClient, "other@example.com", "A002")
	signedOut := "https://expense.example/signed-out"
	app := approvedApp(t, newClient, owner, "経費")
	owner.ok("POST", "/api/v3/apps/"+app+"/sso", map[string]any{
		"client_type": "public", "redirect_uris": []string{expenseCallback}, "post_logout_redirect_uris": []string{signedOut},
	}, nil)
	caller := newClient()
	signIn := func(email string) (*client, tokenAnswer) {
		t.Helper()
		browser := newClient()
		browser.ok("POST", "/api/auth/sign-in", map[string]any{"email": email, "password": "user-password"}, nil)
		status, to := browse(t, browser, authorizePath(app, nil))
		if status != http.StatusFound || to.Query().Get("code") == "" {
			t.Fatalf("authorize = %d %v", status, to)
		}
		status, _, answer := exchange(t, caller, codeForm(to.Query().Get("code"), url.Values{"client_id": {app}}), "", "")
		if status != http.StatusOK {
			t.Fatalf("exchange = %d %+v", status, answer)
		}
		return browser, answer
	}
	logout := func(browser *client, q url.Values) (int, http.Header, string) {
		t.Helper()
		noFollow := &http.Client{Jar: browser.http.Jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		res, err := noFollow.Get(browser.base + "/oauth2/logout?" + q.Encode())
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		return res.StatusCode, res.Header, string(body)
	}
	stillSignedIn := func(browser *client) bool {
		t.Helper()
		status, to := browse(t, browser, authorizePath(app, url.Values{"prompt": {"none"}}))
		return status == http.StatusFound && to.Query().Get("code") != ""
	}
	user, tokens := signIn("owner@example.com")
	_, others := signIn("other@example.com")

	// Refused before anything changes: no ID token, a broken one, another app's client_id, a
	// post_logout_redirect_uri the app did not register.
	for name, q := range map[string]url.Values{
		"no id_token_hint":  {"post_logout_redirect_uri": {signedOut}},
		"broken":            {"id_token_hint": {tokens.IDToken + "x"}},
		"another client_id": {"id_token_hint": {tokens.IDToken}, "client_id": {"app-other"}},
		"unregistered":      {"id_token_hint": {tokens.IDToken}, "post_logout_redirect_uri": {"https://evil.example/"}},
	} {
		if status, header, body := logout(user, q); status != http.StatusBadRequest || header.Get("Location") != "" || !strings.Contains(body, "invalid_request") {
			t.Errorf("%s = %d %v %s", name, status, header, body)
		}
	}
	if !stillSignedIn(user) {
		t.Fatal("signed out by a refused request")
	}

	// Another person's ID token signs nobody out of this browser, and still goes back to the app.
	status, header, _ := logout(user, url.Values{"id_token_hint": {others.IDToken}, "post_logout_redirect_uri": {signedOut}})
	if status != http.StatusFound || header.Get("Location") != signedOut || header.Get("Set-Cookie") != "" || !stillSignedIn(user) {
		t.Errorf("another person's = %d %v", status, header)
	}

	// The person's: back to the app with the state, the cookies deleted, the refresh token stopped,
	// the screen's session of this browser gone (the owner's other browser keeps its own).
	screenSessions := func() int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM refresh_sessions WHERE user_id = $1`, ownerNumber).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := screenSessions()
	status, header, _ = logout(user, url.Values{"id_token_hint": {tokens.IDToken}, "post_logout_redirect_uri": {signedOut}, "state": {"s-1"}})
	if status != http.StatusFound || header.Get("Location") != signedOut+"?state=s-1" || len(header.Values("Set-Cookie")) != 3 {
		t.Errorf("logout = %d %v", status, header)
	}
	if stillSignedIn(user) {
		t.Error("still signed in")
	}
	if status, _, answer := exchange(t, caller, refreshForm(tokens.RefreshToken, app, nil), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
		t.Errorf("refresh after logout = %d %+v", status, answer)
	}
	if after := screenSessions(); after != before-1 {
		t.Errorf("the screen's sessions = %d -> %d", before, after)
	}
	var recorded int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE action = 'auth:sign_out' AND actor_id = $1
		AND target_type = 'users' AND details->>'client_id' = $2`, strconv.FormatInt(ownerNumber, 10), app).Scan(&recorded); err != nil || recorded != 1 {
		t.Errorf("recorded = %d, %v", recorded, err)
	}

	// Without post_logout_redirect_uri, to the screen. The ID token works after the sign-out too.
	if status, header, _ := logout(user, url.Values{"id_token_hint": {tokens.IDToken}}); status != http.StatusFound || header.Get("Location") != os.Getenv("ISSUER_URL")+"/" {
		t.Errorf("without a redirect = %d %v", status, header)
	}
}

// OIDC_PKCE_OPTIONAL_CLIENTS lets the confidential apps it names leave PKCE out, for the OpenID
// conformance tests; other apps and public ones still need it (ADR-010 §2).
func TestOnlyNamedConfidentialAppsLeavePKCEOut(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	owner, _ := signedUp(newClient, "owner@example.com", "A001")
	named, public, other := approvedApp(t, newClient, owner, "適合性"), approvedApp(t, newClient, owner, "公開"), approvedApp(t, newClient, owner, "経費")
	for app, clientType := range map[string]string{named: "confidential", public: "public", other: "confidential"} {
		owner.ok("POST", "/api/v3/apps/"+app+"/sso", map[string]any{"client_type": clientType, "redirect_uris": []string{expenseCallback}}, nil)
	}
	clientSecret := readJSON[struct {
		Value string `json:"value"`
	}](t, owner.ok("POST", "/api/v3/apps/"+named+"/sso/client-secrets", map[string]any{"name": "試験", "expires_in_days": 1}, nil)).Value

	t.Setenv("OIDC_PKCE_OPTIONAL_CLIENTS", named+","+public)
	newClient = startServer(t, pool, testLocalKey)
	user := newClient()
	user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "owner@example.com", "password": "user-password"}, nil)
	without := url.Values{"scope": {"openid"}, "code_challenge": nil, "code_challenge_method": nil}
	codeFor := func(extra url.Values) string {
		t.Helper()
		_, to := browse(t, user, authorizePath(named, extra))
		if to == nil || to.Query().Get("code") == "" {
			t.Fatalf("authorize = %v", to)
		}
		return to.Query().Get("code")
	}

	if status, _, answer := exchange(t, newClient(), codeForm(codeFor(without), url.Values{"code_verifier": nil}), named, clientSecret); status != http.StatusOK {
		t.Errorf("without PKCE = %d %+v", status, answer)
	}
	if status, _, answer := exchange(t, newClient(), codeForm(codeFor(without), nil), named, clientSecret); answer.Error != "invalid_grant" {
		t.Errorf("a verifier without a challenge = %d %+v", status, answer)
	}
	if status, _, answer := exchange(t, newClient(), codeForm(codeFor(url.Values{"scope": {"openid"}}), url.Values{"code_verifier": nil}), named, clientSecret); answer.Error != "invalid_grant" {
		t.Errorf("a challenge without a verifier = %d %+v", status, answer)
	}
	for _, app := range []string{public, other} {
		if _, to := browse(t, user, authorizePath(app, without)); to == nil || to.Query().Get("error") != "invalid_request" {
			t.Errorf("%s without PKCE = %v", app, to)
		}
	}
}
