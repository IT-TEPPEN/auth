//go:build integration

package main

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// A stopped app signs nobody in, and its refresh and access tokens are refused at once. After it is
// resumed, people sign in anew (ADR-026 §4, ADR-027 §5).
func TestAdministratorsStopApps(t *testing.T) {
	t.Setenv("OIDC_ENABLED", "true")
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	admin := signedInAdmin(newClient)
	owner, _ := signedUp(newClient, "owner@example.com", "A001")
	id := approvedApp(t, newClient, owner, "経費")
	other := approvedApp(t, newClient, owner, "在庫")
	for _, app := range []string{id, other} {
		owner.ok("POST", "/api/v3/apps/"+app+"/sso", map[string]any{"client_type": "public", "redirect_uris": []string{expenseCallback}}, nil)
	}
	user, _ := signedUp(newClient, "user@example.com", "A002")
	user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)
	app := newClient()
	codeOf := func(id string) string {
		t.Helper()
		status, to := browse(t, user, authorizePath(id, nil))
		if status != http.StatusFound || to.Query().Get("code") == "" {
			t.Fatalf("authorize = %d %v", status, to)
		}
		return to.Query().Get("code")
	}
	refused := func(what string, form url.Values) {
		t.Helper()
		if status, _, answer := exchange(t, app, form, "", ""); status != http.StatusBadRequest || answer.Error != "invalid_grant" {
			t.Errorf("%s = %d %+v", what, status, answer)
		}
	}
	userinfo := func(token string) int {
		t.Helper()
		status, _, _ := app.send("GET", "/oauth2/userinfo", nil, map[string]string{"Authorization": "Bearer " + token})
		return status
	}
	_, _, held := exchange(t, app, codeForm(codeOf(id), url.Values{"client_id": {id}}), "", "")
	_, _, others := exchange(t, app, codeForm(codeOf(other), url.Values{"client_id": {other}}), "", "")
	code := codeOf(id)
	if got := userinfo(held.AccessToken); got != http.StatusOK {
		t.Fatalf("userinfo = %d", got)
	}

	if status, body := owner.do("POST", "/api/v3/apps/"+id+"/stop", nil, nil); status != http.StatusForbidden || !strings.Contains(string(body), "UCA009") {
		t.Errorf("an owner stops = %d %s", status, body)
	}
	if status, _ := admin.do("POST", "/api/v3/apps/app-unknown1/stop", nil, nil); status != http.StatusNotFound {
		t.Errorf("unknown = %d", status)
	}
	admin.ok("POST", "/api/v3/apps/"+id+"/stop", nil, nil)
	admin.ok("POST", "/api/v3/apps/"+id+"/stop", nil, nil)
	type stoppedApp struct {
		Stopped *struct {
			StoppedBy int64 `json:"stopped_by"`
		} `json:"stopped"`
	}
	if got := readJSON[stoppedApp](t, owner.ok("GET", "/api/v3/apps/"+id, nil, nil)); got.Stopped == nil || got.Stopped.StoppedBy == 0 {
		t.Errorf("stopped = %+v", got)
	}

	if got := userinfo(held.AccessToken); got != http.StatusUnauthorized {
		t.Errorf("userinfo when stopped = %d", got)
	}
	refused("refresh", refreshForm(held.RefreshToken, id, nil))
	refused("the code from before", codeForm(code, url.Values{"client_id": {id}}))
	if status, to := browse(t, user, authorizePath(id, nil)); status != http.StatusFound || to.Path != "/stopped-app" {
		t.Errorf("authorize when stopped = %d %v", status, to)
	}
	if _, to := browse(t, user, authorizePath(id, url.Values{"prompt": {"none"}})); to == nil || to.Query().Get("error") != "unauthorized_client" {
		t.Errorf("prompt=none when stopped = %v", to)
	}
	if got := userinfo(others.AccessToken); got != http.StatusOK {
		t.Errorf("the other app's userinfo = %d", got)
	}
	if status, _, answer := exchange(t, app, refreshForm(others.RefreshToken, other, nil), "", ""); status != http.StatusOK {
		t.Errorf("the other app's refresh = %d %+v", status, answer)
	}

	if status, _ := owner.do("POST", "/api/v3/apps/"+id+"/resume", nil, nil); status != http.StatusForbidden {
		t.Errorf("an owner resumes = %d", status)
	}
	admin.ok("POST", "/api/v3/apps/"+id+"/resume", nil, nil)
	admin.ok("POST", "/api/v3/apps/"+id+"/resume", nil, nil)
	refused("the refresh token from before", refreshForm(held.RefreshToken, id, nil))
	if status, _, answer := exchange(t, app, codeForm(codeOf(id), url.Values{"client_id": {id}}), "", ""); status != http.StatusOK {
		t.Errorf("signing in again = %d %+v", status, answer)
	}

	var stopped, resumed, denied int
	if err := pool.QueryRow(t.Context(), `
		SELECT count(*) FILTER (WHERE action = 'apps:stop' AND result = 'success'),
		       count(*) FILTER (WHERE action = 'apps:resume' AND result = 'success'),
		       count(*) FILTER (WHERE action IN ('apps:stop', 'apps:resume') AND result = 'denied')
		  FROM audit_events WHERE target_id = $1`, id).Scan(&stopped, &resumed, &denied); err != nil || stopped != 1 || resumed != 1 || denied != 2 {
		t.Errorf("recorded: stopped %d, resumed %d, denied %d, %v", stopped, resumed, denied, err)
	}
}

// A system user of a stopped app takes out no secret, not even with the token it holds.
func TestStoppedAppsTakeOutNothing(t *testing.T) {
	f := newTakeOuts(t)
	batch := f.systemUser("batch", readsSecrets)
	item := f.item(f.group("経理", batch), "振込", nil, "s3cret")
	token := f.tokenFor(batch, f.secretsAPI())
	takeOut := func() int {
		status, _, _ := f.post(token, "/api/v3/secrets/"+item+"/take-out", nil)
		return status
	}
	if got := takeOut(); got != http.StatusOK {
		t.Fatalf("before = %d", got)
	}
	f.admin.ok("POST", "/api/v3/apps/"+f.app+"/stop", nil, nil)
	if got := takeOut(); got != http.StatusUnauthorized {
		t.Errorf("stopped = %d", got)
	}
	ask := func() (int, string) {
		status, _, body := f.newClient().form("/oauth2/token", url.Values{
			"grant_type": {jwtBearer}, "assertion": {f.key.asking(f.app, batch, f.issuer+"/oauth2/token")}, "resource": {f.secretsAPI()},
		})
		return status, string(body)
	}
	if status, body := ask(); status != http.StatusBadRequest || !strings.Contains(body, "invalid_grant") {
		t.Errorf("a new token when stopped = %d %s", status, body)
	}
	f.admin.ok("POST", "/api/v3/apps/"+f.app+"/resume", nil, nil)
	if status, body := ask(); status != http.StatusOK {
		t.Errorf("a new token after resuming = %d %s", status, body)
	}
}
