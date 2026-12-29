//go:build integration

package main

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type authorizedApp struct {
	App struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Approved bool   `json:"approved"`
	} `json:"app"`
	Consented  bool     `json:"consented"`
	Scopes     []string `json:"scopes"`
	LastUsedAt *string  `json:"last_used_at"`
}

// A person sees every app that can act for them, whoever allowed it, and stops it. A token from before
// does not work again when they allow the app again (ADR-026 §5, ADR-027 §5).
func TestPeopleStopTheAppsThatActForThem(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	ctx := context.Background()
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	owner, _ := signedUp(newClient, "owner@example.com", "A001")
	approved := approvedApp(t, newClient, owner, "経費")
	consented := readJSON[appBody](t, owner.ok("POST", "/api/v3/apps", map[string]any{"name": "在庫"}, nil)).ID
	for _, app := range []string{approved, consented} {
		owner.ok("POST", "/api/v3/apps/"+app+"/sso", map[string]any{"client_type": "public", "redirect_uris": []string{expenseCallback}}, nil)
	}
	user, _ := signedUp(newClient, "user@example.com", "A002")
	user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)
	app := newClient()
	list := func(c *client) map[string]authorizedApp {
		t.Helper()
		byName := map[string]authorizedApp{}
		for _, a := range readJSON[struct {
			Items []authorizedApp `json:"items"`
		}](t, c.ok("GET", "/api/v3/authorized-apps", nil, nil)).Items {
			byName[a.App.Name] = a
		}
		return byName
	}
	// signIn signs the person in to the app, allowing it on the consent screen if asked.
	signIn := func(id, scope string) (token string, asked bool) {
		t.Helper()
		_, to := browse(t, user, authorizePath(id, url.Values{"scope": {scope}}))
		if to != nil && to.Path == "/consent" {
			asked = true
			request := to.Query().Get("authorization_request")
			shown := readJSON[struct {
				App struct {
					Approved bool `json:"approved"`
				} `json:"app"`
			}](t, user.ok("GET", "/api/v3/authorization-requests/"+request, nil, nil))
			if shown.App.Approved != (id == approved) {
				t.Errorf("the consent screen of %s: approved = %v", id, shown.App.Approved)
			}
			user.ok("POST", "/api/v3/authorization-requests/"+request+"/allow", nil, nil)
			_, to = browse(t, user, "/oauth2/authorize/callback?id="+request)
		}
		status, _, answer := exchange(t, app, codeForm(to.Query().Get("code"), url.Values{"client_id": {id}}), "", "")
		if status != http.StatusOK {
			t.Fatalf("exchange = %d %+v", status, answer)
		}
		return answer.RefreshToken, asked
	}
	refused := func(what, token, id string) {
		t.Helper()
		if status, _, answer := exchange(t, app, refreshForm(token, id, nil), "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
			t.Errorf("%s = %d %+v", what, status, answer)
		}
	}

	if got := list(user); len(got) != 0 {
		t.Errorf("before = %+v", got)
	}
	first, _ := signIn(consented, "openid email")
	other, asked := signIn(approved, "openid profile")
	if asked {
		t.Error("an approved app asked for consent")
	}
	got := list(user)
	if a := got["在庫"]; len(got) != 2 || a.App.ID != consented || a.App.Approved || !a.Consented || strings.Join(a.Scopes, " ") != "email openid" || a.LastUsedAt == nil {
		t.Errorf("consented = %+v", got)
	}
	if a := got["経費"]; !a.App.Approved || a.Consented || strings.Join(a.Scopes, " ") != "openid profile" || a.LastUsedAt == nil {
		t.Errorf("approved = %+v", a)
	}
	if got := list(owner); len(got) != 0 {
		t.Errorf("another person's = %+v", got)
	}
	if status, body := owner.do("DELETE", "/api/v3/authorized-apps/"+consented, nil, nil); status != http.StatusNotFound || !strings.Contains(string(body), "UAZ002") {
		t.Errorf("another person = %d %s", status, body)
	}

	// Taking back the consent stops the token for good, and leaves the other app alone.
	user.ok("DELETE", "/api/v3/authorized-apps/"+consented, nil, nil)
	if got := list(user); len(got) != 1 || got["経費"].App.ID != approved {
		t.Errorf("after stopping = %+v", got)
	}
	refused("stopped", first, consented)
	if _, asked := signIn(consented, "openid email"); !asked {
		t.Error("signed in without asking again")
	}
	refused("the token from before", first, consented)
	status, _, answer := exchange(t, app, refreshForm(other, approved, nil), "", "")
	if status != http.StatusOK {
		t.Fatalf("the other app = %d %+v", status, answer)
	}

	// An approved app with offline_access: the list shows it; stopped, it signs in again without
	// asking, but asks for offline_access.
	offline, asked := signIn(approved, "openid offline_access")
	if a := list(user)["経費"]; !asked || !a.Consented || strings.Join(a.Scopes, " ") != "offline_access openid profile" {
		t.Errorf("offline = %v %+v", asked, a)
	}
	user.ok("DELETE", "/api/v3/authorized-apps/"+approved, nil, nil)
	refused("offline", offline, approved)
	refused("approved", answer.RefreshToken, approved)
	if _, asked := signIn(approved, "openid profile"); asked {
		t.Error("the approved app asked for consent")
	}
	if _, asked := signIn(approved, "openid offline_access"); !asked {
		t.Error("offline_access without asking")
	}

	// A consent stays after signing out, when the app can do nothing until the person signs in.
	user.ok("DELETE", "/api/auth/sign-in", nil, nil)
	user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)
	got = list(user)
	if a := got["在庫"]; !a.Consented || a.LastUsedAt != nil {
		t.Errorf("after signing out = %+v", a)
	}
	if a := got["経費"]; a.LastUsedAt == nil || strings.Join(a.Scopes, " ") != "offline_access openid" {
		t.Errorf("offline after signing out = %+v", a)
	}
	if status, body := user.do("DELETE", "/api/v3/authorized-apps/app-unknown1", nil, nil); status != http.StatusNotFound || !strings.Contains(string(body), "UAZ002") {
		t.Errorf("unknown = %d %s", status, body)
	}

	var revoked, stopped int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE action = 'apps:revoke_consent'), count(*) FILTER (WHERE action = 'user_tokens:stop' AND details->>'client_id' IN ($1, $2))
		FROM audit_events`, consented, approved).Scan(&revoked, &stopped); err != nil || revoked != 2 || stopped != 2 {
		t.Errorf("recorded: revoked %d, stopped %d, %v", revoked, stopped, err)
	}
}
