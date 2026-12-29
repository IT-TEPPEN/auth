//go:build integration

package main

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"
)

// A request of a person goes from app to app: an approved app trades the token it was called with, to
// call the next app as the person (ADR-010 §2.1, RFC 8693).
func TestApprovedAppsGoOnToOtherAPIs(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	ctx := context.Background()
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	issuer := os.Getenv("ISSUER_URL")
	owner, _ := signedUp(newClient, "owner@example.com", "A001")
	admin := signedInAdmin(newClient)
	server := newClient()

	serve := func(name, app string) (id, resource string) {
		t.Helper()
		api := readJSON[apiBody](t, owner.ok("POST", "/api/v3/apis", map[string]any{"app_id": app, "name": name, "scopes": []any{
			map[string]any{"name": "items:read", "description": "読む", "grant_policy": "on_request"},
			map[string]any{"name": "items:write", "description": "書く", "grant_policy": "on_request"},
		}}, nil)).ID
		return api, issuer + "/apis/" + api
	}
	newApp := func(name string) string {
		return readJSON[appBody](t, owner.ok("POST", "/api/v3/apps", map[string]any{"name": name}, nil)).ID
	}
	grant := func(app, api, scope, mode string) string {
		t.Helper()
		return readJSON[grantBody](t, owner.ok("POST", "/api/v3/apps/"+app+"/grants", map[string]any{"api_id": api, "scope": scope, "mode": mode}, nil)).ID
	}
	expensesKey, accountingKey, idleKey, unapprovedKey := newAppKey(t), newAppKey(t), newAppKey(t), newAppKey(t)
	attendance := newApp("勤怠")
	expenses := approvedAppWithKey(t, newClient, owner, "経費", expensesKey)
	accounting := approvedAppWithKey(t, newClient, owner, "会計", accountingKey)
	idle := approvedAppWithKey(t, newClient, owner, "API のないアプリ", idleKey)
	unapproved := newApp("承認されていないアプリ")
	expensesAPI, toExpenses := serve("経費", expenses)
	accountingAPI, toAccounting := serve("会計", accounting)
	staffAPI, toStaff := serve("人事", newApp("人事"))
	unapprovedAPI, toUnapproved := serve("承認されていないアプリ", unapproved)

	owner.ok("POST", "/api/v3/apps/"+attendance+"/sso", map[string]any{"client_type": "confidential", "redirect_uris": []string{expenseCallback}}, nil)
	clientSecret := readJSON[struct {
		Value string `json:"value"`
	}](t, owner.ok("POST", "/api/v3/apps/"+attendance+"/sso/client-secrets", map[string]any{"name": "本番", "expires_in_days": 30}, nil)).Value
	grant(attendance, expensesAPI, "items:read", "delegated")
	grant(attendance, unapprovedAPI, "items:read", "delegated")
	reads := grant(expenses, accountingAPI, "items:read", "delegated")
	grant(expenses, accountingAPI, "items:write", "delegated")
	grant(expenses, staffAPI, "items:read", "system_user") // not on behalf of a person
	grant(accounting, staffAPI, "items:read", "delegated")
	grant(accounting, expensesAPI, "items:read", "delegated")
	grant(unapproved, accountingAPI, "items:read", "delegated")

	user, number := signedUp(newClient, "user@example.com", "A002")
	userID := strconv.FormatInt(number, 10)
	signIn := func() tokenAnswer {
		t.Helper()
		user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)
		_, to := browse(t, user, authorizePath(attendance, url.Values{"scope": {"openid items:read"}, "resource": {toExpenses, toUnapproved}}))
		if request := to.Query().Get("authorization_request"); request != "" {
			user.ok("POST", "/api/v3/authorization-requests/"+request+"/allow", nil, nil)
			_, to = browse(t, user, "/oauth2/authorize/callback?id="+request)
		}
		status, _, answer := exchange(t, server, codeForm(to.Query().Get("code"), url.Values{"client_id": {attendance}}), attendance, clientSecret)
		if status != http.StatusOK {
			t.Fatalf("sign in = %d %+v", status, answer)
		}
		return answer
	}
	form := func(token, resource string, more url.Values) url.Values {
		f := url.Values{
			"grant_type": {"urn:ietf:params:oauth:grant-type:token-exchange"}, "subject_token": {token},
			"subject_token_type": {accessTokenType}, "resource": {resource},
		}
		maps.Copy(f, more)
		return f
	}
	// call is the token attendance calls resource with.
	call := func(signedIn tokenAnswer, resource string) string {
		t.Helper()
		status, _, answer := exchange(t, server, form(signedIn.AccessToken, resource, nil), attendance, clientSecret)
		if status != http.StatusOK {
			t.Fatalf("attendance calls %s = %d %+v", resource, status, answer)
		}
		return answer.AccessToken
	}
	signed := func(key appKey, app, subject string) url.Values {
		return url.Values{
			"client_assertion_type": {"urn:ietf:params:oauth:client-assertion-type:jwt-bearer"},
			"client_assertion":      {key.asking(app, subject, issuer+"/oauth2/token")},
		}
	}
	goOn := func(name string, f, proof url.Values, wantStatus int, wantError string) tokenAnswer {
		t.Helper()
		f = maps.Clone(f)
		maps.Copy(f, proof)
		status, _, answer := exchange(t, server, f, "", "")
		if status != wantStatus || answer.Error != wantError {
			t.Errorf("%s = %d %+v, want %d %s", name, status, answer, wantStatus, wantError)
		}
		return answer
	}
	asExpenses := func() url.Values { return signed(expensesKey, expenses, expenses) }
	asAccounting := func() url.Values { return signed(accountingKey, accounting, accounting) }

	signedIn := signIn()
	received := call(signedIn, toExpenses)
	time.Sleep(1100 * time.Millisecond) // exp is in seconds: a token with a full lifetime would end later
	second := goOn("to accounting", form(received, toAccounting, nil), asExpenses(), http.StatusOK, "")
	if second.IssuedTokenType != accessTokenType || second.TokenType != "Bearer" || second.Scope != "items:read items:write" || second.RefreshToken != "" {
		t.Errorf("answer = %+v", second)
	}
	act := func(claims map[string]any) string {
		b, _ := json.Marshal(claims["act"])
		return string(b)
	}
	_, of := verified(t, server, received, toExpenses)
	_, claims := verified(t, server, second.AccessToken, toAccounting)
	if want := `{"act":{"sub":"` + attendance + `"},"sub":"` + expenses + `"}`; claims["sub"] != userID || claims["client_id"] != expenses || act(claims) != want {
		t.Errorf("claims = %v, want act %s", claims, want)
	}
	if of["act"] != nil || claims["exp"].(float64) > of["exp"].(float64) {
		t.Errorf("claims = %v, traded for %v", claims, of)
	}
	var recorded int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE action = 'user_tokens:issue' AND result = 'success' AND actor_id = $1
		AND details->>'client_id' = $2 AND details->>'jti' = $3 AND details->>'subject_jti' = $4 AND details->'actors' = $5::jsonb`,
		userID, expenses, claims["jti"], of["jti"], `["`+expenses+`","`+attendance+`"]`).Scan(&recorded); err != nil || recorded != 1 {
		t.Errorf("audit = %d, %v", recorded, err)
	}
	third := goOn("to staff", form(second.AccessToken, toStaff, nil), asAccounting(), http.StatusOK, "")
	_, claims = verified(t, server, third.AccessToken, toStaff)
	if want := `{"act":{"act":{"sub":"` + attendance + `"},"sub":"` + expenses + `"},"sub":"` + accounting + `"}`; claims["sub"] != userID || act(claims) != want {
		t.Errorf("claims = %v, want act %s", claims, want)
	}
	if answer := goOn("one scope", form(received, toAccounting, url.Values{"scope": {"items:read"}, "client_id": {expenses}}), asExpenses(), http.StatusOK, ""); answer.Scope != "items:read" {
		t.Errorf("one scope = %+v", answer)
	}

	for name, c := range map[string]struct {
		form, proof url.Values
		status      int
		want        string
	}{
		"no approval":            {form(call(signedIn, toUnapproved), toAccounting, nil), signed(unapprovedKey, unapproved, unapproved), 401, "invalid_client"},
		"another app's key":      {form(received, toAccounting, nil), signed(accountingKey, expenses, expenses), 401, "invalid_client"},
		"another client_id":      {form(received, toAccounting, url.Values{"client_id": {accounting}}), asExpenses(), 401, "invalid_client"},
		"as a system user":       {form(received, toAccounting, nil), signed(expensesKey, expenses, systemUserOf(t, owner, expenses, "batch")), 401, "invalid_client"},
		"another app's token":    {form(second.AccessToken, toStaff, nil), asExpenses(), 400, "invalid_request"},
		"the token of a sign-in": {form(signedIn.AccessToken, toAccounting, nil), asExpenses(), 400, "invalid_request"},
		"an app without an API":  {form(received, toAccounting, nil), signed(idleKey, idle, idle), 400, "invalid_request"},
		"the API not granted":    {form(received, toStaff, nil), asExpenses(), 400, "invalid_target"},
		"the auth app's API":     {form(received, issuer+"/api", nil), asExpenses(), 400, "invalid_target"},
		"an unknown API":         {form(received, issuer+"/apis/api-unknown1", nil), asExpenses(), 400, "invalid_target"},
		"a scope not granted":    {form(received, toAccounting, url.Values{"scope": {"items:delete"}}), asExpenses(), 400, "invalid_scope"},
		"another grant":          {url.Values{"grant_type": {"refresh_token"}, "refresh_token": {signedIn.RefreshToken}}, asExpenses(), 401, "invalid_client"},
	} {
		goOn(name, c.form, c.proof, c.status, c.want)
	}
	// The app that signs people in cannot go on with a token it was not called with.
	if status, _, answer := exchange(t, server, form(received, toAccounting, nil), attendance, clientSecret); status != http.StatusBadRequest || answer.Error != "invalid_request" {
		t.Errorf("attendance trades what it sent = %d %+v", status, answer)
	}

	// Accounting and expenses call each other: five apps at most.
	token := goOn("back to expenses", form(second.AccessToken, toExpenses, nil), asAccounting(), http.StatusOK, "")
	token = goOn("the fourth app", form(token.AccessToken, toAccounting, nil), asExpenses(), http.StatusOK, "")
	token = goOn("the fifth app", form(token.AccessToken, toExpenses, nil), asAccounting(), http.StatusOK, "")
	goOn("the sixth app", form(token.AccessToken, toAccounting, nil), asExpenses(), http.StatusBadRequest, "invalid_request")

	owner.ok("DELETE", "/api/v3/grants/"+reads, nil, nil)
	if answer := goOn("one grant left", form(received, toAccounting, nil), asExpenses(), http.StatusOK, ""); answer.Scope != "items:write" {
		t.Errorf("one grant left = %+v", answer)
	}

	// Stopping an app stops what went through it, also from the apps after it.
	admin.ok("POST", "/api/v3/apps/"+expenses+"/stop", nil, nil)
	goOn("a stopped app", form(received, toAccounting, nil), asExpenses(), http.StatusUnauthorized, "invalid_client")
	goOn("after a stopped app", form(second.AccessToken, toStaff, nil), asAccounting(), http.StatusBadRequest, "invalid_request")
	admin.ok("POST", "/api/v3/apps/"+expenses+"/resume", nil, nil)
	goOn("after the app goes on", form(second.AccessToken, toStaff, nil), asAccounting(), http.StatusOK, "")

	// The person's sign-out ends it for every app.
	user.ok("DELETE", "/api/auth/sign-in", nil, nil)
	goOn("signed out", form(received, toAccounting, nil), asExpenses(), http.StatusBadRequest, "invalid_request")
	goOn("signed out, further on", form(second.AccessToken, toStaff, nil), asAccounting(), http.StatusBadRequest, "invalid_request")

	// So does taking the permission away from the app they signed in to, and the approval of one between.
	again := call(signIn(), toExpenses)
	further := goOn("signed in again", form(again, toAccounting, nil), asExpenses(), http.StatusOK, "")
	admin.ok("DELETE", "/api/v3/apps/"+expenses+"/approval", nil, nil)
	goOn("approval withdrawn", form(again, toAccounting, nil), asExpenses(), http.StatusUnauthorized, "invalid_client")
	goOn("after an app without approval", form(further.AccessToken, toStaff, nil), asAccounting(), http.StatusBadRequest, "invalid_request")
	admin.ok("POST", requestApproval(owner, expenses, expensesKey)+"/approve", nil, nil)
	goOn("approved again", form(again, toAccounting, nil), asExpenses(), http.StatusOK, "")
	user.ok("DELETE", "/api/v3/authorized-apps/"+attendance, nil, nil)
	goOn("permission taken away", form(again, toAccounting, nil), asExpenses(), http.StatusBadRequest, "invalid_request")
}
