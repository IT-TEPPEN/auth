//go:build integration

package main

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
)

// verifier is the code_verifier of challenge (RFC 7636 Appendix B).
const verifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"

type tokenAnswer struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	Scope       string `json:"scope"`
	IDToken     string `json:"id_token"`
	Error       string `json:"error"`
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
