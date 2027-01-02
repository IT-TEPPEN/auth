//go:build integration

package main

import (
	"context"
	"maps"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessioninfra "github.com/IT-TEPPEN/auth/internal/session/infra"
)

// temporaryTokenScene is an app whose system user may read a wiki, and the auth app's users.
type temporaryTokenScene struct {
	newClient         func() *client
	admin             *client
	issuer, wiki      string // wiki is the identifier of its API, and serving the app that has it
	serving           string
	servingKey        appKey
	app, orchestrator string
	asOrchestrator    func() string
	asIdle            func() string // a system user of the app without a scope
}

func newTemporaryTokenScene(t *testing.T, newClient func() *client) temporaryTokenScene {
	t.Helper()
	issuer := os.Getenv("ISSUER_URL")
	admin, key, servingKey := signedInAdmin(newClient), newAppKey(t), newAppKey(t)
	app := approvedAppWithKey(t, newClient, admin, "AI 基盤", key)
	serving := approvedAppWithKey(t, newClient, admin, "Wiki", servingKey)
	wiki := readJSON[apiBody](t, admin.ok("POST", "/api/v3/apis", map[string]any{"app_id": serving, "name": "Wiki", "scopes": []any{
		map[string]any{"name": "pages:read", "grant_policy": "on_request_by_approved_app"}, map[string]any{"name": "pages:write", "grant_policy": "on_request_by_approved_app"},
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
	return temporaryTokenScene{
		newClient: newClient, admin: admin, issuer: issuer, wiki: issuer + "/apis/" + wiki, serving: serving, servingKey: servingKey, app: app, orchestrator: orchestrator,
		asOrchestrator: func() string { return key.asking(app, orchestrator, issuer) },
		asIdle:         func() string { return key.asking(app, idle, issuer) },
	}
}

// ask asks for a token for the wiki; more replaces the parameters, and nil leaves one out.
func (s temporaryTokenScene) ask(t *testing.T, more url.Values) (int, map[string]any) {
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

func (s temporaryTokenScene) reading(pages string) string {
	return `[{"version":1,"type":"` + s.wiki + `","actions":["read"],"targets":{"pages":[` + pages + `]},"conditions":{"source_networks":["10.20.0.0/16"]}}]`
}

// handOver returns a token that lets others read a page of the wiki.
func (s temporaryTokenScene) handOver(t *testing.T, more url.Values) string {
	t.Helper()
	form := url.Values{"authorization_details": {s.reading("12")}}
	maps.Copy(form, more)
	status, got := s.ask(t, form)
	if status != http.StatusOK {
		t.Fatalf("temporary token = %d %v", status, got)
	}
	return got["access_token"].(string)
}

// introspect asks about token as the wiki does; more replaces the parameters, and nil leaves one out.
func (s temporaryTokenScene) introspect(token string, more url.Values) (int, http.Header, string) {
	form := url.Values{"token": {token}, "client_assertion_type": {clientAssertionType}, "client_assertion": {s.servingKey.asking(s.serving, s.serving, s.issuer)}}
	for name, values := range more {
		if values == nil {
			delete(form, name)
			continue
		}
		form[name] = values
	}
	status, header, body := s.newClient().form("/oauth2/introspect", form)
	return status, header, strings.TrimSpace(string(body))
}

const clientAssertionType = "urn:ietf:params:oauth:client-assertion-type:jwt-bearer"

// An app gets a token to hand to others: what it allows, and from where, is kept and recorded, and is
// not in the token, which gives nothing to an API that does not ask (ADR-015).
func TestAppsIssueTokensToHandToOthers(t *testing.T) {
	t.Setenv("TEMPORARY_TOKENS_ENABLED", "true")
	ctx, pool := context.Background(), signingKeysDB(t)
	scene := newTemporaryTokenScene(t, startServer(t, pool, testLocalKey))
	details := func(pages string) url.Values { return url.Values{"authorization_details": {scene.reading(pages)}} }

	status, got := scene.ask(t, details("12"))
	want := readJSON[any](t, []byte(scene.reading("12")))
	if _, hasScope := got["scope"]; status != http.StatusOK || got["token_type"] != "Bearer" || got["expires_in"] != 3600.0 || !reflect.DeepEqual(got["authorization_details"], want) || hasScope {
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
	if err := pool.QueryRow(ctx, `SELECT app_id, system_user_id, api_identifier, authorization_details, expires_at FROM issued_temporary_tokens WHERE id = $1`, claims["jti"]).
		Scan(&app, &systemUser, &api, &kept, &expiresAt); err != nil {
		t.Fatal(err)
	}
	if app != scene.app || systemUser != scene.orchestrator || api != scene.wiki || kept != scene.reading("12") || float64(expiresAt.Unix()) != claims["exp"] {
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
		_, hasScope := record["scope"]
		if actor != scene.orchestrator || record["jti"] != claims["jti"] || record["client_id"] != scene.app || record["aud"] != scene.wiki ||
			!reflect.DeepEqual(record["authorization_details"], want) || record["expires_at"] != expiresAt.UTC().Format(time.RFC3339) || hasScope {
			t.Errorf("record = %s %s", actor, recorded)
		}
	}

	cleanUp := sessionapp.NewDeleteExpiredTemporaryTokensInternalUsecase(sessionapp.DeleteExpiredTemporaryTokensInternalDeps{
		TemporaryTokenRepository: sessioninfra.NewPostgresTemporaryTokenRepository(database.NewDB(pool)),
		Now:                      func() time.Time { return time.Now().Add(30 * time.Minute) },
	})
	if err := cleanUp.Run(ctx); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM issued_temporary_tokens`).Scan(&left); err != nil || left != 2 {
		t.Errorf("after half an hour, %d tokens are left, want the 2 of an hour (%v)", left, err)
	}
}

func TestAppsMayNotHandOverWhatTheyLack(t *testing.T) {
	t.Setenv("TEMPORARY_TOKENS_ENABLED", "true")
	ctx, pool := context.Background(), signingKeysDB(t)
	scene := newTemporaryTokenScene(t, startServer(t, pool, testLocalKey))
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
		"another version": {`"version":1`, `"version":2`},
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
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM issued_temporary_tokens),
		(SELECT array_agg(result || ' ' || (details->>'refused') ORDER BY id) FROM audit_events WHERE action = 'system_user_tokens:issue')`).Scan(&kept, &recorded); err != nil {
		t.Fatal(err)
	}
	if want := []string{"denied resource", "denied resource", "denied scope", "denied sub"}; kept != 0 || !slices.Equal(recorded, want) {
		t.Errorf("kept %d tokens; recorded %v, want %v", kept, recorded, want)
	}
}

// Ignoring authorization_details would answer a token that allows everything.
func TestTemporaryTokensAreRefusedWhileOff(t *testing.T) {
	scene := newTemporaryTokenScene(t, startServer(t, signingKeysDB(t), testLocalKey))
	if status, got := scene.ask(t, url.Values{"authorization_details": {scene.reading("12")}}); status != http.StatusBadRequest || got["error"] != "invalid_authorization_details" {
		t.Errorf("temporary token = %d %v", status, got)
	}
	if status, got := scene.ask(t, nil); status != http.StatusOK || got["scope"] != "pages:read" {
		t.Errorf("its own token = %d %v", status, got)
	}
	if status, _, body := scene.introspect("any", nil); status != http.StatusNotFound {
		t.Errorf("introspection = %d %s", status, body)
	}
}

// The API asks, each time it is called, what the token allows, and is told what the app wrote and the
// scopes its system user has now (ADR-015).
func TestAPIsAskWhatATemporaryTokenAllows(t *testing.T) {
	t.Setenv("TEMPORARY_TOKENS_ENABLED", "true")
	scene := newTemporaryTokenScene(t, startServer(t, signingKeysDB(t), testLocalKey))
	token := scene.handOver(t, url.Values{"expires_in": {"600"}})
	_, claims := verified(t, scene.newClient(), token, scene.wiki)

	status, header, body := scene.introspect(token, nil)
	want := map[string]any{
		"active": true, "iss": scene.issuer, "sub": scene.orchestrator, "client_id": scene.app, "aud": []any{scene.wiki}, "token_type": "Bearer",
		"jti": claims["jti"], "iat": claims["iat"], "exp": claims["exp"], "scope": "pages:read", "authorization_details": readJSON[any](t, []byte(scene.reading("12"))),
	}
	if got := readJSON[map[string]any](t, []byte(body)); status != http.StatusOK || !reflect.DeepEqual(got, want) || header.Get("Cache-Control") != "no-store" {
		t.Fatalf("introspection = %d %v %s, want %v", status, header, body, want)
	}

	_, wiki, _ := strings.Cut(scene.wiki, "/apis/")
	scene.admin.ok("POST", "/api/v3/apps/"+scene.app+"/grants", map[string]any{"api_id": wiki, "scope": "pages:write", "mode": "system_user"}, nil)
	scene.admin.ok("PATCH", "/api/v3/system-users/"+scene.orchestrator, map[string]any{"version": 2, "scopes": []any{map[string]any{"api_id": wiki, "scope": "pages:write"}}}, nil)
	if _, _, body := scene.introspect(token, nil); readJSON[map[string]any](t, []byte(body))["scope"] != "pages:write" {
		t.Errorf("after the scopes changed = %s", body)
	}
}

// Whatever makes a token unusable, the API is told nothing more (RFC 7662 §2.2), from the next call on.
func TestUnusableTemporaryTokensAreInactive(t *testing.T) {
	t.Setenv("TEMPORARY_TOKENS_ENABLED", "true")
	ctx, pool := context.Background(), signingKeysDB(t)
	scene := newTemporaryTokenScene(t, startServer(t, pool, testLocalKey))
	token := scene.handOver(t, nil)
	inactive := func(name, token string, more url.Values) {
		t.Helper()
		if status, _, body := scene.introspect(token, more); status != http.StatusOK || body != `{"active":false}` {
			t.Errorf("%s = %d %s", name, status, body)
		}
	}
	active := func(name string) {
		t.Helper()
		if status, _, body := scene.introspect(token, nil); status != http.StatusOK || readJSON[map[string]any](t, []byte(body))["active"] != true {
			t.Errorf("%s = %d %s", name, status, body)
		}
	}
	active("at first")

	expiring := scene.handOver(t, url.Values{"expires_in": {"1"}})
	time.Sleep(1100 * time.Millisecond)
	inactive("expired", expiring, nil)
	inactive("no token", "x", nil)
	inactive("signed by another", token[:strings.LastIndex(token, ".")+1]+"AAAA", nil)
	_, own := scene.ask(t, nil)
	inactive("the system user's own", own["access_token"].(string), nil)

	// Another API is not told, and the token may have been stolen.
	otherKey := newAppKey(t)
	other := approvedAppWithKey(t, scene.newClient, scene.admin, "課題管理", otherKey)
	asOther := func() url.Values {
		return url.Values{"client_assertion": {otherKey.asking(other, other, scene.issuer)}}
	}
	inactive("asked by an app without an API", token, asOther())
	issues := readJSON[apiBody](t, scene.admin.ok("POST", "/api/v3/apis", map[string]any{"app_id": other, "name": "課題管理", "scopes": []any{}}, nil)).ID
	inactive("asked by another API", token, asOther())
	rows, err := pool.Query(ctx, `SELECT concat_ws(' ', result, reason, actor_type, target_type, target_id, details->>'client_id', details->>'issued_to', details->>'issued_for')
		FROM audit_events WHERE action = 'tokens:introspect'`)
	if err != nil {
		t.Fatal(err)
	}
	recorded, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if want := []string{strings.Join([]string{"failure token_of_another_api anonymous system_users", scene.orchestrator, other, scene.app, scene.wiki}, " ")}; err != nil || !slices.Equal(recorded, want) {
		t.Errorf("recorded %q, want %q (%v); the other API is %s", recorded, want, err, issues)
	}

	version := 2
	change := func(body map[string]any) {
		t.Helper()
		body["version"] = version
		scene.admin.ok("PATCH", "/api/v3/system-users/"+scene.orchestrator, body, nil)
		version++
	}
	_, wiki, _ := strings.Cut(scene.wiki, "/apis/")
	change(map[string]any{"is_active": false})
	inactive("the system user stopped", token, nil)
	change(map[string]any{"is_active": true})
	active("the system user started again")
	change(map[string]any{"scopes": []any{}})
	inactive("the scopes taken away", token, nil)
	change(map[string]any{"scopes": []any{map[string]any{"api_id": wiki, "scope": "pages:read"}}})
	active("the scope given back")
	app := "/api/v3/apps/" + scene.app
	scene.admin.ok("POST", app+"/stop", nil, nil)
	inactive("the app stopped", token, nil)
	scene.admin.ok("POST", app+"/resume", nil, nil)
	active("the app resumed")
	scene.admin.ok("DELETE", app+"/approval", nil, nil)
	inactive("the approval withdrawn", token, nil)
}

func TestOnlyApprovedAppsAskAboutTokens(t *testing.T) {
	t.Setenv("TEMPORARY_TOKENS_ENABLED", "true")
	scene := newTemporaryTokenScene(t, startServer(t, signingKeysDB(t), testLocalKey))
	token := scene.handOver(t, nil)
	unapproved := readJSON[appBody](t, scene.admin.ok("POST", "/api/v3/apps", map[string]any{"name": "在庫"}, nil)).ID
	refused := func(name string, wantStatus int, code string, more url.Values) {
		t.Helper()
		status, _, body := scene.introspect(token, more)
		if got := readJSON[map[string]any](t, []byte(body)); status != wantStatus || got["error"] != code || got["active"] != nil {
			t.Errorf("%s = %d %s, want %d %s", name, status, body, wantStatus, code)
		}
	}
	refused("nobody", http.StatusBadRequest, "invalid_request", url.Values{"client_assertion": nil, "client_assertion_type": nil})
	refused("only its name", http.StatusBadRequest, "invalid_client", url.Values{"client_assertion": nil, "client_assertion_type": nil, "client_id": {scene.serving}})
	for name, more := range map[string]url.Values{
		"a secret":          {"client_assertion": nil, "client_assertion_type": nil, "client_id": {scene.serving}, "client_secret": {"secret"}},
		"another key":       {"client_assertion": {newAppKey(t).asking(scene.serving, scene.serving, scene.issuer)}},
		"another client_id": {"client_id": {scene.app}},
		"a system user":     {"client_assertion": {scene.asOrchestrator()}},
		"an unapproved app": {"client_assertion": {scene.servingKey.asking(unapproved, unapproved, scene.issuer)}},
		"another addressee": {"client_assertion": {scene.servingKey.asking(scene.serving, scene.serving, "https://other.example")}},
	} {
		refused(name, http.StatusUnauthorized, "invalid_client", more)
	}
	refused("without a token", http.StatusBadRequest, "invalid_request", url.Values{"token": nil})
	refused("two tokens", http.StatusBadRequest, "invalid_request", url.Values{"token": {token, token}})
	scene.admin.ok("POST", "/api/v3/apps/"+scene.serving+"/stop", nil, nil)
	refused("a stopped app", http.StatusUnauthorized, "invalid_client", nil)
}
