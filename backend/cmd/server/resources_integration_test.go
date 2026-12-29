//go:build integration

package main

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
)

type describedAPI struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Scopes []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	} `json:"scopes"`
}

// An app asks for other apps' APIs as it signs a person in (ADR-010 §2.1, RFC 8707). The person allows
// it the scopes of each API, and is asked again when it asks for one more (ADR-026 §5).
func TestAppsAskForOtherAPIsAtSignIn(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	ctx := context.Background()
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	issuer := os.Getenv("ISSUER_URL")
	owner, _ := signedUp(newClient, "owner@example.com", "A001")
	newApp := func(name string) string {
		return readJSON[appBody](t, owner.ok("POST", "/api/v3/apps", map[string]any{"name": name}, nil)).ID
	}
	apiOf := func(name, description string) string {
		return readJSON[apiBody](t, owner.ok("POST", "/api/v3/apis", map[string]any{"app_id": newApp(name), "name": name, "scopes": []any{
			map[string]any{"name": "items:read", "description": description, "grant_policy": "on_request"},
		}}, nil)).ID
	}
	expenses, stock := apiOf("経費", "経費の明細を読む"), apiOf("在庫", "在庫の数を読む")
	app := newApp("勤怠")
	owner.ok("POST", "/api/v3/apps/"+app+"/sso", map[string]any{"client_type": "public", "redirect_uris": []string{expenseCallback}}, nil)
	grant := func(api, scope string) {
		t.Helper()
		owner.ok("POST", "/api/v3/apps/"+app+"/grants", map[string]any{"api_id": api, "scope": scope, "mode": "delegated"}, nil)
	}
	grant(expenses, "items:read")
	grant("api-selfauth", "sites:read")

	user, _ := signedUp(newClient, "user@example.com", "A002")
	user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)
	const scope = "openid items:read sites:read"
	authorize := func(more url.Values) *url.URL {
		t.Helper()
		q := url.Values{"scope": {scope}, "resource": {issuer + "/apis/" + expenses, issuer + "/apis/" + stock}}
		for k, v := range more {
			q[k] = v
		}
		status, to := browse(t, user, authorizePath(app, q))
		if status != http.StatusFound || to == nil {
			t.Fatalf("authorize = %d %v", status, to)
		}
		return to
	}
	// shown is what the consent screen shows: the auth app's own scopes, then "API: descriptions".
	shown := func(to *url.URL) (request, what string) {
		t.Helper()
		request = to.Query().Get("authorization_request")
		if to.Path != "/consent" || request == "" {
			t.Fatalf("redirect = %v, want the consent screen", to)
		}
		body := readJSON[struct {
			Scopes []string       `json:"scopes"`
			APIs   []describedAPI `json:"apis"`
		}](t, user.ok("GET", "/api/v3/authorization-requests/"+request, nil, nil))
		return request, strings.Join(body.Scopes, " ") + describe(body.APIs)
	}
	allow := func(request string) *url.URL {
		t.Helper()
		user.ok("POST", "/api/v3/authorization-requests/"+request+"/allow", nil, nil)
		_, to := browse(t, user, "/oauth2/authorize/callback?id="+request)
		return to
	}

	// An API that granted the app nothing is left out. sites:read is not asked of the auth app's API.
	request, what := shown(authorize(nil))
	if what != "openid / 経費: 経費の明細を読む" {
		t.Errorf("first screen = %q", what)
	}
	to := allow(request)
	status, _, answer := exchange(t, newClient(), codeForm(to.Query().Get("code"), url.Values{"client_id": {app}}), "", "")
	if status != http.StatusOK || answer.Scope != "openid" {
		t.Fatalf("exchange = %d %+v", status, answer)
	}
	if _, claims := verified(t, newClient(), answer.AccessToken, issuer+"/api"); claims["aud"] != issuer+"/api" || claims["scope"] != "openid" {
		t.Errorf("access token = %v", claims)
	}
	if to := authorize(url.Values{"prompt": {"none"}}); to.Query().Get("code") == "" {
		t.Errorf("allowed before = %v", to)
	}

	// The refresh token keeps the APIs, also when the app repeats the scope of its request.
	status, _, answer = exchange(t, newClient(), refreshForm(answer.RefreshToken, app, url.Values{"scope": {"openid items:read"}}), "", "")
	if status != http.StatusOK || answer.Scope != "openid" {
		t.Errorf("refresh = %d %+v", status, answer)
	}
	var kept string
	if err := pool.QueryRow(ctx, `SELECT api_scopes->>$2 FROM refresh_tokens WHERE client_id = $1`, app, expenses).Scan(&kept); err != nil || kept != "items:read" {
		t.Errorf("kept = %q, %v", kept, err)
	}

	// Another API with a scope of the same name: the person is asked again.
	grant(stock, "items:read")
	if to := authorize(url.Values{"prompt": {"none"}}); to.Query().Get("error") != "consent_required" {
		t.Errorf("one more API = %v", to)
	}
	request, what = shown(authorize(url.Values{"resource": {issuer + "/api", issuer + "/apis/" + stock, "", issuer + "/apis/" + stock}}))
	if what != "openid sites:read / 在庫: 在庫の数を読む" {
		t.Errorf("second screen = %q", what)
	}
	allow(request)
	if to := authorize(url.Values{"prompt": {"none"}}); to.Query().Get("code") == "" {
		t.Errorf("both allowed = %v", to)
	}
	var added []string
	if err := pool.QueryRow(ctx, `SELECT ARRAY(SELECT s->>'api_id' || ' ' || (s->>'scope') FROM jsonb_array_elements(details->'added_scopes') s)
		FROM audit_events WHERE action = 'apps:consent' ORDER BY occurred_at DESC LIMIT 1`).Scan(&added); err != nil ||
		len(added) != 2 || !slices.Contains(added, stock+" items:read") || !slices.Contains(added, "api-selfauth sites:read") {
		t.Errorf("added = %v, %v", added, err)
	}
	list := readJSON[struct {
		Items []struct {
			Scopes []string       `json:"scopes"`
			APIs   []describedAPI `json:"apis"`
		} `json:"items"`
	}](t, user.ok("GET", "/api/v3/authorized-apps", nil, nil)).Items
	if len(list) != 1 || strings.Join(list[0].Scopes, " ") != "openid sites:read" || len(list[0].APIs) != 2 {
		t.Errorf("authorized apps = %+v", list)
	}

	for name, resources := range map[string][]string{
		"unknown":      {issuer + "/apis/api-unknown1"},
		"not an API's": {issuer + "/apis/" + expenses, "https://elsewhere.example"},
		"too many":     slices.Repeat([]string{issuer + "/apis/" + expenses}, 21),
		"not a URI":    {"items"},
	} {
		if to := authorize(url.Values{"resource": resources}); to.Query().Get("error") != "invalid_target" || to.Query().Get("state") != "xyz" {
			t.Errorf("%s = %v", name, to)
		}
	}
}

func describe(apis []describedAPI) string {
	var b strings.Builder
	for _, a := range apis {
		b.WriteString(" / " + a.Name + ":")
		for _, s := range a.Scopes {
			b.WriteString(" " + s.Description)
		}
	}
	return b.String()
}
