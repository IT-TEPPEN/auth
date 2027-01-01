//go:build integration

package main

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"testing"

	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessioninfra "github.com/IT-TEPPEN/auth/internal/session/infra"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

const accessTokenType = "urn:ietf:params:oauth:token-type:access_token"

// An app trades the access token of a sign-in for one token of each API the person allowed, and calls
// the APIs as that person (ADR-010 §2.1, RFC 8693).
func TestAppsTradeAccessTokensForOtherAPIs(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	ctx := context.Background()
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	issuer := os.Getenv("ISSUER_URL")
	owner, _ := signedUp(newClient, "owner@example.com", "A001")
	newApp := func(name string) string {
		return readJSON[appBody](t, owner.ok("POST", "/api/v3/apps", map[string]any{"name": name}, nil)).ID
	}
	apiOf := func(name string) string {
		return readJSON[apiBody](t, owner.ok("POST", "/api/v3/apis", map[string]any{"app_id": newApp(name), "name": name, "scopes": []any{
			map[string]any{"name": "items:read", "description": "読む", "grant_policy": "on_request"},
			map[string]any{"name": "items:write", "description": "書く", "grant_policy": "on_request"},
		}}, nil)).ID
	}
	expenses, stock, unasked := apiOf("経費"), apiOf("在庫"), apiOf("人事")
	grant := func(app, api, scope string) string {
		t.Helper()
		return readJSON[grantBody](t, owner.ok("POST", "/api/v3/apps/"+app+"/grants", map[string]any{"api_id": api, "scope": scope, "mode": "delegated"}, nil)).ID
	}
	// confidentialApp may use both APIs, and returns its client_secret.
	confidentialApp := func(name string) (id, clientSecret string) {
		t.Helper()
		id = newApp(name)
		owner.ok("POST", "/api/v3/apps/"+id+"/sso", map[string]any{"client_type": "confidential", "redirect_uris": []string{expenseCallback}}, nil)
		return id, readJSON[struct {
			Value string `json:"value"`
		}](t, owner.ok("POST", "/api/v3/apps/"+id+"/sso/client-secrets", map[string]any{"name": "本番", "expires_in_days": 30}, nil)).Value
	}
	app, clientSecret := confidentialApp("勤怠")
	other, otherSecret := confidentialApp("別のアプリ")
	public := newApp("ブラウザーのアプリ")
	owner.ok("POST", "/api/v3/apps/"+public+"/sso", map[string]any{"client_type": "public", "redirect_uris": []string{expenseCallback}}, nil)
	readsExpenses := grant(app, expenses, "items:read")
	writesExpenses := grant(app, expenses, "items:write")
	grant(app, stock, "items:read")
	grant(app, unasked, "items:read")
	grant(public, expenses, "items:read")

	user, number := signedUp(newClient, "user@example.com", "A002")
	userID := strconv.FormatInt(number, 10)
	server := newClient()
	// signIn signs the person in to the app, allowing it what it asks for.
	signIn := func(app, clientSecret string) tokenAnswer {
		t.Helper()
		user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)
		_, to := browse(t, user, authorizePath(app, url.Values{
			"scope": {"openid items:read items:write"}, "resource": {issuer + "/apis/" + expenses, issuer + "/apis/" + stock},
		}))
		if request := to.Query().Get("authorization_request"); request != "" {
			user.ok("POST", "/api/v3/authorization-requests/"+request+"/allow", nil, nil)
			_, to = browse(t, user, "/oauth2/authorize/callback?id="+request)
		}
		code := func(resource string) url.Values {
			return codeForm(to.Query().Get("code"), url.Values{"client_id": {app}, "resource": {resource}})
		}
		// The code is for the auth app's API alone, and refusing another does not use it up.
		if status, _, answer := exchange(t, server, code(issuer+"/apis/"+expenses), app, clientSecret); status != http.StatusBadRequest || answer.Error != "invalid_target" {
			t.Errorf("code for another API = %d %+v", status, answer)
		}
		status, _, answer := exchange(t, server, code(issuer+"/api"), app, clientSecret)
		if status != http.StatusOK {
			t.Fatalf("sign in to %s = %d %+v", app, status, answer)
		}
		return answer
	}
	form := func(token, api string, more url.Values) url.Values {
		f := url.Values{
			"grant_type": {"urn:ietf:params:oauth:grant-type:token-exchange"}, "subject_token": {token},
			"subject_token_type": {accessTokenType}, "resource": {issuer + "/apis/" + api},
		}
		for k, v := range more {
			f[k] = v
		}
		return f
	}
	trade := func(name string, f url.Values, wantStatus int, wantError string) tokenAnswer {
		t.Helper()
		status, _, answer := exchange(t, server, f, app, clientSecret)
		if status != wantStatus || answer.Error != wantError {
			t.Errorf("%s = %d %+v, want %d %s", name, status, answer, wantStatus, wantError)
		}
		return answer
	}

	signedIn := signIn(app, clientSecret)
	for api, want := range map[string]string{expenses: "items:read items:write", stock: "items:read"} {
		answer := trade(api, form(signedIn.AccessToken, api, nil), http.StatusOK, "")
		if answer.IssuedTokenType != accessTokenType || answer.TokenType != "Bearer" || answer.Scope != want ||
			answer.ExpiresIn <= 0 || answer.RefreshToken != "" || answer.IDToken != "" {
			t.Errorf("answer = %+v", answer)
		}
		header, claims := verified(t, server, answer.AccessToken, issuer+"/apis/"+api)
		if header["typ"] != "at+jwt" || claims["sub"] != userID || claims["client_id"] != app || claims["scope"] != want {
			t.Errorf("token = %v %v", header, claims)
		}
		var recorded int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE action = 'user_tokens:issue' AND result = 'success' AND actor_id = $1
			AND details->>'grant_type' = 'urn:ietf:params:oauth:grant-type:token-exchange' AND details->>'aud' = $2 AND details->>'scope' = $3
			AND details->>'jti' = $4 AND details->>'subject_jti' <> $4`, userID, issuer+"/apis/"+api, want, claims["jti"]).Scan(&recorded); err != nil || recorded != 1 {
			t.Errorf("audit = %d, %v", recorded, err)
		}
		// A token of another API is no token of a sign-in.
		trade("traded again", form(answer.AccessToken, stock, nil), http.StatusBadRequest, "invalid_request")
	}
	if answer := trade("one scope", form(signedIn.AccessToken, expenses, url.Values{"scope": {"items:read"}, "requested_token_type": {accessTokenType}}), http.StatusOK, ""); answer.Scope != "items:read" {
		t.Errorf("one scope = %+v", answer)
	}

	for name, c := range map[string]struct {
		form url.Values
		want string
	}{
		"scope not granted":     {form(signedIn.AccessToken, stock, url.Values{"scope": {"items:write"}}), "invalid_scope"},
		"API not asked for":     {form(signedIn.AccessToken, unasked, nil), "invalid_target"},
		"the auth app's API":    {form(signedIn.AccessToken, "", url.Values{"resource": {issuer + "/api"}}), "invalid_target"},
		"unknown API":           {form(signedIn.AccessToken, "api-unknown1", nil), "invalid_target"},
		"no resource":           {form(signedIn.AccessToken, "", url.Values{"resource": nil}), "invalid_target"},
		"two resources":         {form(signedIn.AccessToken, "", url.Values{"resource": {issuer + "/apis/" + expenses, issuer + "/apis/" + stock}}), "invalid_target"},
		"audience":              {form(signedIn.AccessToken, expenses, url.Values{"audience": {expenses}}), "invalid_request"},
		"an actor":              {form(signedIn.AccessToken, expenses, url.Values{"actor_token": {signedIn.AccessToken}, "actor_token_type": {accessTokenType}}), "invalid_request"},
		"for an ID token":       {form(signedIn.AccessToken, expenses, url.Values{"requested_token_type": {"urn:ietf:params:oauth:token-type:id_token"}}), "invalid_request"},
		"the ID token":          {form(signedIn.IDToken, expenses, nil), "invalid_request"},
		"the refresh token":     {form(signedIn.RefreshToken, expenses, nil), "invalid_request"},
		"refresh token by type": {form(signedIn.RefreshToken, expenses, url.Values{"subject_token_type": {"urn:ietf:params:oauth:token-type:refresh_token"}}), "invalid_request"},
	} {
		trade(name, c.form, http.StatusBadRequest, c.want)
	}

	// Recorded: what the app may not have, and each token of another API above.
	for record, want := range map[string]int{"denied resource": 4, "denied scope": 1, "failure ": 2} {
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE action = 'user_tokens:issue' AND result || ' ' || coalesce(details->>'refused', '') = $1
			AND target_id = $2 AND details->>'client_id' = $3 AND (result = 'denied' AND actor_id = $2 OR reason = 'token_of_another_api' AND details->>'issued_to' = $3)`,
			record, userID, app).Scan(&n); err != nil || n != want {
			t.Errorf("audit of %s = %d, %v, want %d", record, n, err, want)
		}
	}

	// The app proves itself, and trades only its own tokens.
	if status, _, answer := exchange(t, server, form(signedIn.AccessToken, expenses, nil), app, "wrong"); status != http.StatusUnauthorized || answer.Error != "invalid_client" {
		t.Errorf("wrong client_secret = %d %+v", status, answer)
	}
	if status, _, answer := exchange(t, server, form(signedIn.AccessToken, expenses, url.Values{"client_id": {app}}), "", ""); status != http.StatusUnauthorized || answer.Error != "invalid_client" {
		t.Errorf("no client_secret = %d %+v", status, answer)
	}
	if status, _, answer := exchange(t, server, form(signedIn.AccessToken, expenses, nil), other, otherSecret); status != http.StatusBadRequest || answer.Error != "invalid_request" {
		t.Errorf("another app = %d %+v", status, answer)
	}
	var stolen int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE action = 'user_tokens:issue' AND result = 'failure' AND reason = 'token_of_another_app'
		AND target_id = $1 AND details->>'client_id' = $2 AND details->>'issued_to' = $3`, userID, other, app).Scan(&stolen); err != nil || stolen != 1 {
		t.Errorf("audit of another app's = %d, %v", stolen, err)
	}
	ofPublic := signIn(public, "")
	if status, _, answer := exchange(t, server, form(ofPublic.AccessToken, expenses, url.Values{"client_id": {public}}), "", ""); status != http.StatusBadRequest || answer.Error != "unauthorized_client" {
		t.Errorf("public app = %d %+v", status, answer)
	}

	// The refresh token was not touched. A refresh that narrows the scopes narrows the trade too.
	if status, _, answer := exchange(t, server, refreshForm(signedIn.RefreshToken, app, url.Values{"resource": {issuer + "/apis/" + stock}}), app, clientSecret); status != http.StatusBadRequest || answer.Error != "invalid_target" {
		t.Errorf("refresh for another API = %d %+v", status, answer)
	}
	status, _, refreshed := exchange(t, server, refreshForm(signedIn.RefreshToken, app, nil), app, clientSecret)
	if status != http.StatusOK {
		t.Fatalf("refresh = %d %+v", status, refreshed)
	}
	trade("after a refresh", form(refreshed.AccessToken, stock, nil), http.StatusOK, "")
	status, _, narrowed := exchange(t, server, refreshForm(refreshed.RefreshToken, app, url.Values{"scope": {"openid items:write"}}), app, clientSecret)
	if status != http.StatusOK {
		t.Fatalf("narrowed = %d %+v", status, narrowed)
	}
	if answer := trade("narrowed", form(narrowed.AccessToken, expenses, nil), http.StatusOK, ""); answer.Scope != "items:write" {
		t.Errorf("narrowed = %+v", answer)
	}
	trade("narrowed away", form(narrowed.AccessToken, stock, nil), http.StatusBadRequest, "invalid_target")

	// Only the scopes the app may use now.
	owner.ok("DELETE", "/api/v3/grants/"+writesExpenses, nil, nil)
	if answer := trade("one grant left", form(refreshed.AccessToken, expenses, nil), http.StatusOK, ""); answer.Scope != "items:read" {
		t.Errorf("one grant left = %+v", answer)
	}
	owner.ok("DELETE", "/api/v3/grants/"+readsExpenses, nil, nil)
	trade("no grant left", form(refreshed.AccessToken, expenses, nil), http.StatusBadRequest, "invalid_target")

	// Nothing once the person takes the permission away, or signs out.
	trade("before the stop", form(refreshed.AccessToken, stock, nil), http.StatusOK, "")
	user.ok("DELETE", "/api/v3/authorized-apps/"+app, nil, nil)
	trade("permission taken away", form(refreshed.AccessToken, stock, nil), http.StatusBadRequest, "invalid_request")
	again := signIn(app, clientSecret)
	trade("allowed again", form(again.AccessToken, stock, nil), http.StatusOK, "")
	trade("a token of before", form(refreshed.AccessToken, stock, nil), http.StatusBadRequest, "invalid_request")
	user.ok("DELETE", "/api/auth/sign-in", nil, nil)
	trade("signed out", form(again.AccessToken, stock, nil), http.StatusBadRequest, "invalid_request")

	// What is kept of a token goes once it expired.
	var before, after int
	if err := pool.QueryRow(ctx, `WITH expired AS (UPDATE issued_access_tokens SET expires_at = now() - interval '1 minute' WHERE id IN (SELECT id FROM issued_access_tokens LIMIT 1))
		SELECT count(*) FROM issued_access_tokens`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if err := sessionapp.NewDeleteExpiredAccessTokensInternalUsecase(sessionapp.DeleteExpiredAccessTokensInternalDeps{
		IssuedAccessTokenRepository: sessioninfra.NewPostgresIssuedAccessTokenRepository(database.NewDB(pool)),
	}).Run(ctx); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM issued_access_tokens`).Scan(&after); err != nil || after != before-1 {
		t.Errorf("kept %d of %d, %v", after, before, err)
	}
}
