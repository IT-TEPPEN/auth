//go:build integration

package main

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
)

type ssoSettingsBody struct {
	ClientID               string   `json:"client_id"`
	ClientType             string   `json:"client_type"`
	RedirectURIs           []string `json:"redirect_uris"`
	PostLogoutRedirectURIs []string `json:"post_logout_redirect_uris"`
	Version                int64    `json:"version"`
}

// The owners of an app set it up for SSO through /api/v3/apps/{id}/sso, served only while
// OIDC_ENABLED is on.
func TestOwnersSetUpSSOThroughTheAPI(t *testing.T) {
	pool := signingKeysDB(t)
	t.Setenv("OIDC_ENABLED", "")
	off := signedInAdmin(startServer(t, pool, ""))
	created := readJSON[appBody](t, off.ok("POST", "/api/v3/apps", map[string]any{"name": "経費"}, nil))
	path := "/api/v3/apps/" + created.ID + "/sso"
	if status, out := off.do("GET", path, nil, nil); status != http.StatusNotFound || strings.Contains(string(out), "UCS001") {
		t.Errorf("switched off: %d %s", status, out)
	}

	t.Setenv("OIDC_ENABLED", "true")
	admin := signedInAdmin(startServer(t, pool, ""))
	expect := func(method string, body any, status int, contains ...string) []byte {
		t.Helper()
		got, out := admin.do(method, path, body, nil)
		if got != status {
			t.Errorf("%s %s = %d %s, want %d", method, path, got, out, status)
		}
		for _, want := range contains {
			if !strings.Contains(string(out), want) {
				t.Errorf("%s %s = %s, want %s", method, path, out, want)
			}
		}
		return out
	}

	expect("GET", nil, http.StatusNotFound, `"code":"UCS001"`)
	expect("POST", map[string]any{"client_type": "web", "redirect_uris": []string{"https://a.example/cb#x", "https://a.example/cb#x"}, "post_logout_redirect_uris": []string{}},
		http.StatusBadRequest, `"code":"UCM001"`,
		`{"in":"body","field":"client_type","code":"invalid_format","message":"confidential か public にしてください。"}`,
		`{"in":"body","field":"redirect_uris.0","code":"invalid_format"`)
	expect("POST", map[string]any{"client_type": "confidential"}, http.StatusBadRequest,
		`{"in":"body","field":"redirect_uris","code":"too_short","message":"1 つ以上入れてください。"}`)
	expect("POST", map[string]any{"client_type": "confidential", "redirect_uris": []string{"https://a.example/cb", "https://a.example/cb"}}, http.StatusBadRequest,
		`{"in":"body","field":"redirect_uris.1","code":"duplicate","message":"同じ URL があります。"}`)

	settings := readJSON[ssoSettingsBody](t, expect("POST", map[string]any{
		"client_type": "confidential", "redirect_uris": []string{"http://expense.example/cb"},
	}, http.StatusCreated))
	if settings.ClientID != created.ID || settings.ClientType != "confidential" || !slices.Equal(settings.RedirectURIs, []string{"http://expense.example/cb"}) ||
		settings.PostLogoutRedirectURIs == nil || len(settings.PostLogoutRedirectURIs) != 0 || settings.Version != 1 {
		t.Errorf("created = %+v", settings)
	}
	expect("POST", map[string]any{"client_type": "public", "redirect_uris": []string{"https://expense.example/cb"}}, http.StatusConflict, `"code":"UCS004"`)

	changed := readJSON[ssoSettingsBody](t, expect("PATCH", map[string]any{
		"version": 1, "client_type": nil, "post_logout_redirect_uris": []string{"http://expense.example/"},
	}, http.StatusOK))
	if changed.ClientType != "confidential" || !slices.Equal(changed.RedirectURIs, []string{"http://expense.example/cb"}) ||
		!slices.Equal(changed.PostLogoutRedirectURIs, []string{"http://expense.example/"}) || changed.Version != 2 {
		t.Errorf("changed = %+v", changed)
	}
	expect("PATCH", map[string]any{"version": 1, "client_type": "public"}, http.StatusConflict, `"code":"UCS003"`)
	if read := readJSON[ssoSettingsBody](t, expect("GET", nil, http.StatusOK)); read.Version != 2 {
		t.Errorf("read = %+v", read)
	}
	// client_secrets: the value is answered once, and never cached.
	secrets := path + "/client-secrets"
	call := func(method, p string, body any, status int, contains ...string) []byte {
		t.Helper()
		got, out := admin.do(method, p, body, nil)
		if got != status {
			t.Errorf("%s %s = %d %s, want %d", method, p, got, out, status)
		}
		for _, want := range contains {
			if !strings.Contains(string(out), want) {
				t.Errorf("%s %s = %s, want %s", method, p, out, want)
			}
		}
		return out
	}
	call("POST", secrets, map[string]any{"name": "", "expires_in_days": 731}, http.StatusBadRequest,
		`{"in":"body","field":"name","code":"too_short"`, `{"in":"body","field":"expires_in_days","code":"too_long","message":"730 日までにしてください。"}`)
	status, header, out := admin.send("POST", secrets, map[string]any{"name": "本番", "expires_in_days": 365}, nil)
	issued := readJSON[struct {
		ID     string `json:"id"`
		Value  string `json:"value"`
		Active bool   `json:"active"`
	}](t, out)
	if status != http.StatusCreated || header.Get("Cache-Control") != "no-store" || !strings.HasPrefix(issued.Value, "auth_cs_") || !issued.Active {
		t.Fatalf("issue = %d %v %s", status, header, out)
	}
	if got := call("GET", path, nil, http.StatusOK, `"client_secrets":[{"active":true`, `"id":"`+issued.ID+`"`); strings.Contains(string(got), issued.Value) || strings.Contains(string(got), `"hash"`) {
		t.Errorf("GET shows the value: %s", got)
	}
	call("PATCH", secrets+"/"+issued.ID, map[string]any{"active": false}, http.StatusOK, `"active":false`)
	call("PATCH", secrets+"/cs-unknown1", map[string]any{"active": false}, http.StatusNotFound, `"code":"UCS006"`)
	call("DELETE", secrets+"/"+issued.ID, nil, http.StatusNoContent)

	var recorded string
	if err := pool.QueryRow(context.Background(), `SELECT string_agg(action || ' ' || result, ',' ORDER BY id)
		FROM audit_events WHERE action LIKE 'apps:%sso' AND target_id = $1`, created.ID).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if recorded != "apps:create_sso success,apps:update_sso success" {
		t.Errorf("audit = %s", recorded)
	}
	if err := pool.QueryRow(context.Background(), `SELECT string_agg(action, ',' ORDER BY id)
		FROM audit_events WHERE action LIKE 'apps:%client_secret' AND target_id = $1`, created.ID).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if recorded != "apps:issue_client_secret,apps:disable_client_secret,apps:remove_client_secret" {
		t.Errorf("audit = %s", recorded)
	}
}
