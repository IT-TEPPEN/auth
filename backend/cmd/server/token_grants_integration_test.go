//go:build integration

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	grantapp "github.com/IT-TEPPEN/auth/internal/grant/app"
	grantinfra "github.com/IT-TEPPEN/auth/internal/grant/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

// tokenGrantScene is an app whose system user may read a wiki, and the auth app's users.
type tokenGrantScene struct {
	newClient         func() *client
	admin             *client
	issuer, wiki      string // wiki is the identifier of its API
	app, orchestrator string
	asOrchestrator    func() string
	asIdle            func() string // a system user of the app without a scope
}

func newTokenGrantScene(t *testing.T, newClient func() *client) tokenGrantScene {
	t.Helper()
	issuer := os.Getenv("ISSUER_URL")
	admin, key := signedInAdmin(newClient), newAppKey(t)
	app := approvedAppWithKey(t, newClient, admin, "AI 基盤", key)
	serving := readJSON[appBody](t, admin.ok("POST", "/api/v3/apps", map[string]any{"name": "Wiki"}, nil)).ID
	wiki := readJSON[apiBody](t, admin.ok("POST", "/api/v3/apis", map[string]any{"app_id": serving, "name": "Wiki", "scopes": []any{
		map[string]any{"name": "pages:read", "grant_policy": "on_request_by_approved_app"},
	}}, nil)).ID
	var assigned []any
	for api, scope := range map[string]string{wiki: "pages:read", "api-selfauth": "users:read"} {
		grant := readJSON[grantBody](t, admin.ok("POST", "/api/v3/apps/"+app+"/grants", map[string]any{"api_id": api, "scope": scope, "mode": "system_user"}, nil))
		if grant.Status == "requested" {
			admin.ok("POST", "/api/v3/grants/"+grant.ID+"/approve", nil, nil)
		}
		assigned = append(assigned, map[string]any{"api_id": api, "scope": scope})
	}
	orchestrator, idle := systemUserOf(t, admin, app, "orchestrator"), systemUserOf(t, admin, app, "idle")
	admin.ok("PATCH", "/api/v3/system-users/"+orchestrator, map[string]any{"version": 1, "scopes": assigned}, nil)
	return tokenGrantScene{
		newClient: newClient, admin: admin, issuer: issuer, wiki: issuer + "/apis/" + wiki, app: app, orchestrator: orchestrator,
		asOrchestrator: func() string { return key.asking(app, orchestrator, issuer) },
		asIdle:         func() string { return key.asking(app, idle, issuer) },
	}
}

// ask asks for a token for the wiki; more replaces the parameters, and nil leaves one out.
func (s tokenGrantScene) ask(t *testing.T, more url.Values) (int, map[string]any) {
	t.Helper()
	form := url.Values{"grant_type": {jwtBearer}, "assertion": {s.asOrchestrator()}, "resource": {s.wiki}}
	for name, values := range more {
		if values == nil {
			delete(form, name)
			continue
		}
		form[name] = values
	}
	status, _, body := s.newClient().form("/oauth2/token", form)
	return status, readJSON[map[string]any](t, body)
}

func (s tokenGrantScene) reading(pages string) string {
	return `[{"version": 1, "type": "` + s.wiki + `", "actions": ["read"], "targets": {"pages": [` + pages + `]}, "conditions": {"source_networks": ["10.20.0.0/16"]}}]`
}

// An app gets a token to hand to others: what it allows, and from where, is kept and recorded, and is
// not in the token, which gives nothing to an API that does not ask (ADR-015).
func TestAppsIssueTokensToHandToOthers(t *testing.T) {
	t.Setenv("TOKEN_GRANTS_ENABLED", "true")
	ctx, pool := context.Background(), signingKeysDB(t)
	scene := newTokenGrantScene(t, startServer(t, pool, testLocalKey))
	details := func(pages string) url.Values { return url.Values{"authorization_details": {scene.reading(pages)}} }

	status, got := scene.ask(t, details("12"))
	granted, _ := json.Marshal(got["authorization_details"])
	want := `[{"actions":["read"],"conditions":{"source_networks":["10.20.0.0/16"]},"targets":{"pages":[12]},"type":"` + scene.wiki + `","version":1}]`
	if _, hasScope := got["scope"]; status != http.StatusOK || got["token_type"] != "Bearer" || got["expires_in"] != 3600.0 || string(granted) != want || hasScope {
		t.Fatalf("token = %d %v", status, got)
	}
	token := got["access_token"].(string)
	jose, claims := verified(t, scene.newClient(), token, scene.wiki)
	if jose["typ"] != "at+jwt" || claims["sub"] != scene.orchestrator || claims["client_id"] != scene.app {
		t.Errorf("header %v, claims %v", jose, claims)
	}
	for _, name := range []string{"scope", "authorization_details", "actions"} {
		if _, ok := claims[name]; ok {
			t.Errorf("the token has %s: %v", name, claims)
		}
	}

	var app, systemUser, api, kept string
	var expiresAt time.Time
	if err := pool.QueryRow(ctx, `SELECT app_id, system_user_id, api_identifier, authorization_details, expires_at FROM token_grants WHERE id = $1`, claims["jti"]).
		Scan(&app, &systemUser, &api, &kept, &expiresAt); err != nil {
		t.Fatal(err)
	}
	if app != scene.app || systemUser != scene.orchestrator || api != scene.wiki || kept != want || float64(expiresAt.Unix()) != claims["exp"] {
		t.Errorf("kept = %s %s %s %s %s", app, systemUser, api, kept, expiresAt)
	}

	if status, got := scene.ask(t, url.Values{"authorization_details": {scene.reading("12")}, "expires_in": {"600"}}); status != http.StatusOK || got["expires_in"] != 600.0 {
		t.Errorf("ten minutes = %d %v", status, got)
	}

	// The auth app's own API does not ask what a token allows: the system user's scope there does not help.
	self := scene.issuer + "/api"
	status, got = scene.ask(t, url.Values{"resource": {self}, "authorization_details": {strings.ReplaceAll(scene.reading("12"), scene.wiki, self)}})
	if status != http.StatusOK {
		t.Fatalf("token for the auth app = %d %v", status, got)
	}
	status, body := scene.newClient().do("GET", "/api/users", nil, map[string]string{"Authorization": "Bearer " + got["access_token"].(string)})
	if status != http.StatusForbidden {
		t.Errorf("users with a token without scopes = %d %s", status, body)
	}

	rows, err := pool.Query(ctx, `SELECT coalesce(actor_id, ''), details FROM audit_events WHERE action = 'system_user_tokens:issue' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for first := true; rows.Next(); first = false {
		var actor, recorded string
		if err := rows.Scan(&actor, &recorded); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(recorded, token) {
			t.Error("the token is in the audit log")
		}
		if !first {
			continue
		}
		record := readJSON[map[string]any](t, []byte(recorded))
		allowed, _ := json.Marshal(record["authorization_details"])
		_, hasScope := record["scope"]
		if actor != scene.orchestrator || record["jti"] != claims["jti"] || record["client_id"] != scene.app || record["aud"] != scene.wiki ||
			string(allowed) != want || record["expires_at"] != expiresAt.UTC().Format(time.RFC3339) || hasScope {
			t.Errorf("record = %s %s", actor, recorded)
		}
	}

	cleanUp := grantapp.NewDeleteExpiredTokenGrantsInternalUsecase(grantapp.DeleteExpiredTokenGrantsInternalDeps{
		TokenGrantRepository: grantinfra.NewPostgresTokenGrantRepository(database.NewDB(pool)),
		Now:                  func() time.Time { return time.Now().Add(30 * time.Minute) },
	})
	if err := cleanUp.Run(ctx); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM token_grants`).Scan(&left); err != nil || left != 2 {
		t.Errorf("after half an hour, %d grants are left, want the 2 of an hour (%v)", left, err)
	}
}

func TestAppsMayNotHandOverWhatTheyLack(t *testing.T) {
	t.Setenv("TOKEN_GRANTS_ENABLED", "true")
	ctx, pool := context.Background(), signingKeysDB(t)
	scene := newTokenGrantScene(t, startServer(t, pool, testLocalKey))
	refused := func(name, code string, more url.Values) {
		t.Helper()
		if _, ok := more["authorization_details"]; !ok {
			more["authorization_details"] = []string{scene.reading("12")}
		}
		status, got := scene.ask(t, more)
		if status != http.StatusBadRequest || got["error"] != code || got["access_token"] != nil {
			t.Errorf("%s = %d %v, want 400 %s", name, status, got, code)
		}
	}
	const invalidDetails = "invalid_authorization_details"
	refused("not JSON", invalidDetails, url.Values{"authorization_details": {"pages:read"}})
	for name, change := range map[string][2]string{
		"another version": {`"version": 1`, `"version": 2`},
		"another API":     {scene.wiki, scene.issuer + "/api"},
		"any place":       {"10.20.0.0/16", "0.0.0.0/0"},
	} {
		refused(name, invalidDetails, url.Values{"authorization_details": {strings.Replace(scene.reading("12"), change[0], change[1], 1)}})
	}
	refused("details twice", "invalid_request", url.Values{"authorization_details": {scene.reading("12"), scene.reading("13")}})
	refused("with a scope", "invalid_scope", url.Values{"scope": {"pages:read"}})
	for _, expiresIn := range []string{"0", "-1", "3601", "9223372037", "600s"} {
		refused("expires_in="+expiresIn, "invalid_request", url.Values{"expires_in": {expiresIn}})
	}
	// Refusals of what is not the app's to give are recorded.
	refused("no resource", "invalid_target", url.Values{"resource": nil})
	refused("an unknown API", "invalid_target", url.Values{"resource": {scene.issuer + "/apis/api-unknown1"}})
	refused("a system user without the scope", "invalid_scope", url.Values{"assertion": {scene.asIdle()}})
	scene.admin.ok("PATCH", "/api/v3/system-users/"+scene.orchestrator, map[string]any{"version": 2, "is_active": false}, nil)
	refused("a stopped system user", "invalid_grant", url.Values{})

	var kept int
	var recorded []string
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM token_grants),
		(SELECT array_agg(result || ' ' || (details->>'refused') ORDER BY id) FROM audit_events WHERE action = 'system_user_tokens:issue')`).Scan(&kept, &recorded); err != nil {
		t.Fatal(err)
	}
	if want := []string{"denied resource", "denied resource", "denied scope", "denied sub"}; kept != 0 || !slices.Equal(recorded, want) {
		t.Errorf("kept %d grants; recorded %v, want %v", kept, recorded, want)
	}
}

// Ignoring authorization_details would answer a token that allows everything.
func TestTokenGrantsAreRefusedWhileOff(t *testing.T) {
	scene := newTokenGrantScene(t, startServer(t, signingKeysDB(t), testLocalKey))
	if status, got := scene.ask(t, url.Values{"authorization_details": {scene.reading("12")}}); status != http.StatusBadRequest || got["error"] != "invalid_authorization_details" {
		t.Errorf("token grant = %d %v", status, got)
	}
	if status, got := scene.ask(t, nil); status != http.StatusOK || got["scope"] != "pages:read" {
		t.Errorf("its own token = %d %v", status, got)
	}
}
