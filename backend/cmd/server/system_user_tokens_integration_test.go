//go:build integration

package main

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const jwtBearer = "urn:ietf:params:oauth:grant-type:jwt-bearer"

// asking signs an assertion that asks for a token as subject.
func (k appKey) asking(app, subject, aud string) string {
	k.t.Helper()
	now := time.Now()
	signed, err := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"iss": app, "sub": subject, "aud": aud, "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
	}).SignedString(k.private)
	if err != nil {
		k.t.Fatal(err)
	}
	return signed
}

type oauthAnswer struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	Scope       string `json:"scope"`
	Error       string `json:"error"`
	Description string `json:"error_description"`
}

// verified checks raw as a receiver does: with the JWKS (ADR-020 §3).
func verified(t *testing.T, c *client, raw, audience string) (header map[string]any, claims jwt.MapClaims) {
	t.Helper()
	jwks := readJSON[struct{ Keys []struct{ Kid, N, E string } }](t, c.ok("GET", "/.well-known/jwks.json", nil, nil))
	claims = jwt.MapClaims{}
	token, err := jwt.NewParser(jwt.WithValidMethods([]string{"RS256"}), jwt.WithAudience(audience), jwt.WithIssuer(os.Getenv("ISSUER_URL"))).
		ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
			for _, k := range jwks.Keys {
				if k.Kid == token.Header["kid"] {
					n, _ := base64.RawURLEncoding.DecodeString(k.N)
					e, _ := base64.RawURLEncoding.DecodeString(k.E)
					return &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}, nil
				}
			}
			return nil, jwt.ErrTokenUnverifiable
		})
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	return token.Header, claims
}

// An approved app gets a token as its system user, for one API and the scopes it can use there; every
// other request is refused in the form of RFC 6749 §5.2 (ADR-026 §8).
func TestAppsGetTokensAsTheirSystemUsers(t *testing.T) {
	pool := signingKeysDB(t)
	t.Setenv("OIDC_ENABLED", "")         // served whatever the switch says
	t.Setenv("ACCESS_TOKEN_LIMIT", "90") // longer than a standard-format token may live
	newClient := startServer(t, pool, testLocalKey)
	issuer := os.Getenv("ISSUER_URL")
	admin := signedInAdmin(newClient)

	key, otherKey := newAppKey(t), newAppKey(t)
	app := approvedAppWithKey(t, newClient, admin, "経費", key)
	otherApp := approvedAppWithKey(t, newClient, admin, "在庫", otherKey)
	api := func(name string) string {
		serving := readJSON[appBody](t, admin.ok("POST", "/api/v3/apps", map[string]any{"name": name}, nil)).ID
		return readJSON[apiBody](t, admin.ok("POST", "/api/v3/apis", map[string]any{"app_id": serving, "name": name, "scopes": []any{
			map[string]any{"name": "orders:read", "grant_policy": "on_request_by_approved_app"},
			map[string]any{"name": "orders:write", "grant_policy": "on_request_by_approved_app"},
		}}, nil)).ID
	}
	orders, archive := api("注文"), api("保管")
	var granted []string
	for _, scope := range []string{"orders:read", "orders:write"} {
		granted = append(granted, readJSON[grantBody](t, admin.ok("POST", "/api/v3/apps/"+app+"/grants",
			map[string]any{"api_id": orders, "scope": scope, "mode": "system_user"}, nil)).ID)
	}
	batch, others := systemUserOf(t, admin, app, "batch"), systemUserOf(t, admin, otherApp, "batch")
	admin.ok("PATCH", "/api/v3/system-users/"+batch, map[string]any{"version": 1, "scopes": []any{
		map[string]any{"api_id": orders, "scope": "orders:read"}, map[string]any{"api_id": orders, "scope": "orders:write"},
	}}, nil)
	resource := issuer + "/apis/" + orders

	ask := func(assertion string, more url.Values) (int, http.Header, oauthAnswer) {
		t.Helper()
		form := url.Values{"grant_type": {jwtBearer}, "assertion": {assertion}, "resource": {resource}}
		for name, values := range more {
			if values == nil {
				delete(form, name)
				continue
			}
			form[name] = values
		}
		status, header, body := newClient().form("/oauth2/token", form)
		return status, header, readJSON[oauthAnswer](t, body)
	}
	asBatch := func() string { return key.asking(app, batch, issuer+"/oauth2/token") }

	status, header, got := ask(asBatch(), nil)
	if status != http.StatusOK || got.TokenType != "Bearer" || got.ExpiresIn != 3600 || got.Scope != "orders:read orders:write" ||
		header.Get("Cache-Control") != "no-store" {
		t.Fatalf("token = %d %v %+v", status, header, got)
	}
	jose, claims := verified(t, newClient(), got.AccessToken, resource)
	if jose["typ"] != "at+jwt" || claims["sub"] != batch || claims["client_id"] != app || claims["aud"] != resource || claims["scope"] != got.Scope {
		t.Errorf("header %v, claims %v", jose, claims)
	}
	if status, _, got := ask(key.asking(app, batch, issuer), url.Values{"scope": {"orders:read"}}); status != http.StatusOK || got.Scope != "orders:read" {
		t.Errorf("one scope = %d %+v", status, got)
	}

	refused := func(name, assertion string, more url.Values, code string) {
		t.Helper()
		status, header, got := ask(assertion, more)
		if status != http.StatusBadRequest || got.Error != code || got.AccessToken != "" || header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s = %d %+v, want 400 %s", name, status, got, code)
		}
		if strings.Contains(got.Description, "Usecase") {
			t.Errorf("%s: the cause leaked: %s", name, got.Description)
		}
	}
	unknown := "sysuser-unknown1"
	refused("another app's key", otherKey.asking(app, batch, issuer), nil, "invalid_grant")
	refused("an unknown app", key.asking("app-unknown1", batch, issuer), nil, "invalid_grant")
	refused("another audience", key.asking(app, batch, "https://other.example"), nil, "invalid_grant")
	refused("no assertion", "", nil, "invalid_request")
	refused("two scopes parameters", asBatch(), url.Values{"scope": {"orders:read", "orders:write"}}, "invalid_request")
	refused("two resources", asBatch(), url.Values{"resource": {resource, issuer + "/apis/" + archive}}, "invalid_target")
	refused("another grant", asBatch(), url.Values{"grant_type": {"client_credentials"}, "client_id": {app}, "client_secret": {"x"}}, "unsupported_grant_type")
	// From here on the app is known, so each refusal is recorded.
	refused("the app itself", key.asking(app, app, issuer), nil, "invalid_grant")
	refused("an unknown system user", key.asking(app, unknown, issuer), nil, "invalid_grant")
	refused("another app's system user", key.asking(app, others, issuer), nil, "invalid_grant")
	refused("no resource", asBatch(), url.Values{"resource": nil}, "invalid_target")
	refused("an unknown resource", asBatch(), url.Values{"resource": {issuer + "/apis/api-unknown1"}}, "invalid_target")
	refused("an API without its scopes", asBatch(), url.Values{"resource": {issuer + "/apis/" + archive}}, "invalid_scope")
	refused("a scope it lacks", asBatch(), url.Values{"scope": {"orders:read orders:delete"}}, "invalid_scope")

	// A grant that is revoked takes its scope away at once.
	admin.ok("DELETE", "/api/v3/grants/"+granted[1], nil, nil)
	if status, _, got := ask(asBatch(), nil); status != http.StatusOK || got.Scope != "orders:read" {
		t.Errorf("after a revocation = %d %+v", status, got)
	}
	refused("a revoked scope", asBatch(), url.Values{"scope": {"orders:write"}}, "invalid_scope")
	admin.ok("PATCH", "/api/v3/system-users/"+batch, map[string]any{"version": 2, "is_active": false}, nil)
	refused("deactivated", asBatch(), nil, "invalid_grant")
	admin.ok("DELETE", "/api/v3/system-users/"+batch, nil, nil)
	refused("deleted", asBatch(), nil, "invalid_grant")
	admin.ok("DELETE", "/api/v3/apps/"+app+"/approval", nil, nil)
	refused("not approved", asBatch(), nil, "invalid_grant")

	rows, err := pool.Query(context.Background(), `SELECT result, actor_type, coalesce(actor_id, ''), coalesce(target_id, ''), details
		FROM audit_events WHERE action = 'system_user_tokens:issue' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var recorded []string
	first := true
	for rows.Next() {
		var result, actorType, actor, target string
		var raw []byte
		if err := rows.Scan(&result, &actorType, &actor, &target, &raw); err != nil {
			t.Fatal(err)
		}
		details := map[string]string{}
		if err := json.Unmarshal(raw, &details); err != nil {
			t.Fatal(err)
		}
		if details["client_id"] != app {
			t.Errorf("details = %v", details)
		}
		if first {
			first = false
			if actor != batch || target != batch || details["jti"] != claims["jti"] || details["sub"] != batch || details["aud"] != resource || details["scope"] != got.Scope {
				t.Errorf("record of the first token = %s %s %v", actor, target, details)
			}
		}
		recorded = append(recorded, strings.TrimSpace(result+" "+actorType+" "+target+" "+details["refused"]))
	}
	denied := func(target, part string) string { return "denied anonymous " + target + " " + part }
	want := []string{
		"success system_user " + batch, "success system_user " + batch,
		"denied anonymous  sub", denied(unknown, "sub"), denied(others, "sub"),
		denied(batch, "resource"), denied(batch, "resource"), denied(batch, "scope"), denied(batch, "scope"),
		"success system_user " + batch, denied(batch, "scope"), denied(batch, "sub"), denied(batch, "sub"),
	}
	if !slices.Equal(recorded, want) {
		t.Errorf("audit =\n%s\nwant\n%s", strings.Join(recorded, "\n"), strings.Join(want, "\n"))
	}
}

// Without a master key the server signs nothing: the app is told that the server failed.
func TestTokensWithoutSigningKeys(t *testing.T) {
	newClient := startServer(t, signingKeysDB(t), "")
	issuer := os.Getenv("ISSUER_URL")
	admin, key := signedInAdmin(newClient), newAppKey(t)
	app := approvedAppWithKey(t, newClient, admin, "経費", key)
	serving := readJSON[appBody](t, admin.ok("POST", "/api/v3/apps", map[string]any{"name": "注文"}, nil)).ID
	api := readJSON[apiBody](t, admin.ok("POST", "/api/v3/apis", map[string]any{"app_id": serving, "name": "注文", "scopes": []any{
		map[string]any{"name": "orders:read", "grant_policy": "on_request_by_approved_app"},
	}}, nil)).ID
	admin.ok("POST", "/api/v3/apps/"+app+"/grants", map[string]any{"api_id": api, "scope": "orders:read", "mode": "system_user"}, nil)
	batch := systemUserOf(t, admin, app, "batch")
	admin.ok("PATCH", "/api/v3/system-users/"+batch, map[string]any{"version": 1, "scopes": []any{map[string]any{"api_id": api, "scope": "orders:read"}}}, nil)
	status, _, body := newClient().form("/oauth2/token", url.Values{
		"grant_type": {jwtBearer}, "assertion": {key.asking(app, batch, issuer)}, "resource": {issuer + "/apis/" + api},
	})
	if status != http.StatusInternalServerError || strings.TrimSpace(string(body)) != `{"error":"server_error"}` {
		t.Errorf("token = %d %s", status, body)
	}
}
