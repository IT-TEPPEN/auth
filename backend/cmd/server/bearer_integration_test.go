//go:build integration

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// A system user calls the reading APIs with a token for the scope each needs; every way to call that
// worked before still answers the same, unless API_AUTH_REQUIRED refuses those without authentication.
func TestSystemUsersReadWithTheirTokens(t *testing.T) {
	for _, required := range []bool{false, true} {
		t.Run(fmt.Sprintf("API_AUTH_REQUIRED=%t", required), func(t *testing.T) {
			t.Setenv("API_AUTH_REQUIRED", strconv.FormatBool(required))
			testSystemUsersReadWithTheirTokens(t, required)
		})
	}
}

func testSystemUsersReadWithTheirTokens(t *testing.T, required bool) {
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	issuer := os.Getenv("ISSUER_URL")
	admin, key := signedInAdmin(newClient), newAppKey(t)
	app := approvedAppWithKey(t, newClient, admin, "経費", key)
	scopes := []string{"users:read", "organizations:read", "sites:read"}
	var assigned []any
	for _, scope := range scopes {
		grant := readJSON[grantBody](t, admin.ok("POST", "/api/v3/apps/"+app+"/grants",
			map[string]any{"api_id": "api-selfauth", "scope": scope, "mode": "system_user"}, nil))
		if grant.Status == "requested" {
			admin.ok("POST", "/api/v3/grants/"+grant.ID+"/approve", nil, nil)
		}
		assigned = append(assigned, map[string]any{"api_id": "api-selfauth", "scope": scope})
	}
	batch := systemUserOf(t, admin, app, "batch")
	admin.ok("PATCH", "/api/v3/system-users/"+batch, map[string]any{"version": 1, "scopes": assigned}, nil)
	_, owner := signedUp(newClient, "reader@example.com", "A001")
	organization := readJSON[struct{ ID json.Number }](t, admin.ok("POST", "/api/organizations", map[string]any{"name": "開発"}, nil)).ID.String()

	tokenFor := func(scope string) string {
		t.Helper()
		status, _, body := newClient().form("/oauth2/token", url.Values{
			"grant_type": {jwtBearer}, "assertion": {key.asking(app, batch, issuer)}, "resource": {issuer + "/api"}, "scope": {scope},
		})
		if status != http.StatusOK {
			t.Fatalf("token for %s = %d %s", scope, status, body)
		}
		return readJSON[oauthAnswer](t, body).AccessToken
	}
	tokens := map[string]string{}
	for _, scope := range scopes {
		tokens[scope] = tokenFor(scope)
	}
	call := func(c *client, method, path, token string) (int, string, string) {
		t.Helper()
		status, header, body := c.send(method, path, nil, map[string]string{"Authorization": "Bearer " + token})
		return status, header.Get("WWW-Authenticate"), string(body)
	}

	user := "/api/users/" + strconv.FormatInt(owner, 10)
	for path, scope := range map[string]string{
		"/api/users": "users:read", user: "users:read",
		"/api/organizations": "organizations:read", "/api/organizations/" + organization: "organizations:read",
		"/api/organizations/" + organization + "/parents":  "organizations:read",
		"/api/organizations/" + organization + "/children": "organizations:read",
		"/api/organizations/" + organization + "/members":  "organizations:read",
		"/api/sites": "sites:read",
	} {
		_, asAdmin := admin.do("GET", path, nil, nil)
		for held, token := range tokens {
			status, challenge, body := call(newClient(), "GET", path, token)
			if held == scope && (status != http.StatusOK || body != string(asAdmin)) {
				t.Errorf("%s with %s = %d %s, want %s", path, held, status, body, asAdmin)
			}
			if held != scope && (status != http.StatusForbidden || challenge != `Bearer error="insufficient_scope", scope="`+scope+`"`) {
				t.Errorf("%s with %s = %d %q %s", path, held, status, challenge, body)
			}
		}
		// The Bearer token decides, though the cookie alone would do.
		if status, challenge, _ := call(admin, "GET", path, tokens[scope]+"x"); status != http.StatusUnauthorized || challenge != `Bearer error="invalid_token"` {
			t.Errorf("%s with a broken token and a cookie = %d %q", path, status, challenge)
		}
		without := http.StatusOK
		if required || path == "/api/sites" {
			without = http.StatusUnauthorized
		}
		if status, body := newClient().do("GET", path, nil, nil); status != without {
			t.Errorf("%s without authentication = %d %s", path, status, body)
		}
		if status, _, body := call(newClient(), "GET", path, admin.cookie("access_token")); status != without {
			t.Errorf("%s with a legacy token = %d %s", path, status, body)
		}
	}

	// Nothing else takes the token.
	for _, route := range []string{"POST /api/organizations", "DELETE /api/organizations/" + organization, "PATCH /api/users", "POST /api/sites", "GET /api/v3/apps", "GET /api/auth/sign-in"} {
		method, path, _ := strings.Cut(route, " ")
		if status, _, body := call(newClient(), method, path, tokens["users:read"]); status != http.StatusUnauthorized {
			t.Errorf("%s = %d %s", route, status, body)
		}
	}

	rows, err := pool.Query(context.Background(), `SELECT DISTINCT action || ' ' || result || ' ' || actor_type || ' ' || actor_id
		FROM audit_events WHERE action = ANY($1) ORDER BY 1`, scopes)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var recorded []string
	for rows.Next() {
		var row string
		if err := rows.Scan(&row); err != nil {
			t.Fatal(err)
		}
		recorded = append(recorded, row)
	}
	by := " denied system_user " + batch
	if want := []string{"organizations:read" + by, "sites:read" + by, "users:read" + by}; !slices.Equal(recorded, want) {
		t.Errorf("audit = %v, want %v", recorded, want)
	}
}
