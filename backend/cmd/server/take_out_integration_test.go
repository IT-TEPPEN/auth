//go:build integration

package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

// A system user of an approved app takes out the secrets its group may use, with a token for the
// secrets service's API and secrets:read (ADR-016 §7, §8); every take-out is in the audit log.
func TestSystemUsersTakeOutTheirGroupsSecrets(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	issuer := os.Getenv("ISSUER_URL")
	admin := signedInAdmin(newClient)

	key := newAppKey(t)
	app := approvedAppWithKey(t, newClient, admin, "経費", key)
	admin.ok("POST", "/api/v3/apps/"+app+"/grants", map[string]any{"api_id": "api-secrets", "scope": "secrets:read", "mode": "system_user"}, nil)
	admin.ok("POST", "/api/v3/apps/"+app+"/grants", map[string]any{"api_id": "api-selfauth", "scope": "sites:read", "mode": "system_user"}, nil)
	systemUser := func(name string, scopes ...map[string]any) string {
		id := systemUserOf(t, admin, app, name)
		admin.ok("PATCH", "/api/v3/system-users/"+id, map[string]any{"version": 1, "scopes": scopes}, nil)
		return id
	}
	reads := map[string]any{"api_id": "api-secrets", "scope": "secrets:read"}
	batch, outsider := systemUser("batch", reads), systemUser("outsider", reads)
	sites := systemUser("sites", map[string]any{"api_id": "api-selfauth", "scope": "sites:read"})

	var team, other, item, otherItem struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(admin.ok("POST", "/api/v3/groups", map[string]any{"name": "決済チーム"}, nil), &team)
	_ = json.Unmarshal(admin.ok("POST", "/api/v3/groups", map[string]any{"name": "在庫チーム"}, nil), &other)
	admin.ok("POST", "/api/v3/groups/"+team.ID+"/system-users", map[string]any{"system_user_id": batch}, nil)
	admin.ok("POST", "/api/v3/groups/"+team.ID+"/system-users", map[string]any{"system_user_id": sites}, nil)
	_ = json.Unmarshal(admin.ok("POST", "/api/v3/secrets", map[string]any{
		"group_id": team.ID, "kind": "generic", "name": "決済 API", "usage": "system",
		"attributes": map[string]string{"url": "https://pay.example"}, "secrets": map[string]string{"token": "pay-s3cret"},
	}, nil), &item)
	_ = json.Unmarshal(admin.ok("POST", "/api/v3/secrets", map[string]any{
		"group_id": other.ID, "kind": "generic", "name": "在庫 API", "usage": "system", "secrets": map[string]string{"token": "stock-s3cret"},
	}, nil), &otherItem)

	tokenFor := func(systemUser, resource string) string {
		t.Helper()
		status, _, body := newClient().form("/oauth2/token", url.Values{
			"grant_type": {jwtBearer}, "assertion": {key.asking(app, systemUser, issuer+"/oauth2/token")}, "resource": {resource},
		})
		got := readJSON[oauthAnswer](t, body)
		if status != http.StatusOK {
			t.Fatalf("token for %s = %d %+v", systemUser, status, got)
		}
		return got.AccessToken
	}
	secretsAPI := issuer + "/apis/api-secrets"
	takeOut := func(token, id string) (int, http.Header, string) {
		t.Helper()
		header := map[string]string{}
		if token != "" {
			header["Authorization"] = "Bearer " + token
		}
		status, h, body := newClient().send("POST", "/api/v3/secrets/"+id+"/take-out", nil, header)
		return status, h, string(body)
	}

	batchToken := tokenFor(batch, secretsAPI)
	status, header, body := takeOut(batchToken, item.ID)
	var got struct {
		Kind       string            `json:"kind"`
		Attributes map[string]string `json:"attributes"`
		Secrets    map[string]string `json:"secrets"`
		Version    int64             `json:"version"`
		MaxAge     int               `json:"max_age"`
	}
	_ = json.Unmarshal([]byte(body), &got)
	if status != http.StatusOK || header.Get("Cache-Control") != "no-store" || got.Secrets["token"] != "pay-s3cret" ||
		got.Attributes["url"] != "https://pay.example" || got.Kind != "generic" || got.Version != 1 || got.MaxAge != 300 {
		t.Fatalf("take-out = %d %v %s", status, header, body)
	}

	// Shared with the other group, the item is the outsider's to take out once it joins that group.
	admin.ok("POST", "/api/v3/groups/"+other.ID+"/system-users", map[string]any{"system_user_id": outsider}, nil)
	outsiderToken := tokenFor(outsider, secretsAPI)
	if status, _, body := takeOut(outsiderToken, item.ID); status != http.StatusForbidden || !strings.Contains(body, "USE015") {
		t.Errorf("before the share = %d %s", status, body)
	}
	admin.ok("PUT", "/api/v3/secrets/"+item.ID+"/shares/"+other.ID, map[string]any{}, nil)
	if status, _, body := takeOut(outsiderToken, item.ID); status != http.StatusOK || !strings.Contains(body, "pay-s3cret") {
		t.Errorf("after the share = %d %s", status, body)
	}

	for name, tc := range map[string]struct {
		token, id string
		status    int
		code      string
	}{
		"another group's item":    {batchToken, otherItem.ID, http.StatusForbidden, "USE015"},
		"no token":                {"", item.ID, http.StatusUnauthorized, "UTK203"},
		"a token for another API": {tokenFor(sites, issuer+"/api"), item.ID, http.StatusUnauthorized, "UTK201"},
		"an unknown item":         {batchToken, "secret-unknown1", http.StatusNotFound, "USE001"},
		// A token without secrets:read for the API is not issued; the guard's test covers one.
	} {
		if status, _, body := takeOut(tc.token, tc.id); status != tc.status || !strings.Contains(body, tc.code) || strings.Contains(body, "s3cret") {
			t.Errorf("%s = %d %s", name, status, body)
		}
	}
	// A person's cookie does not take out.
	if status, _, _ := admin.send("POST", "/api/v3/secrets/"+item.ID+"/take-out", nil, nil); status != http.StatusUnauthorized {
		t.Errorf("an administrator's cookie = %d", status)
	}

	admin.ok("POST", "/api/v3/secrets/"+item.ID+"/suspend", nil, nil)
	if status, _, body := takeOut(batchToken, item.ID); status != http.StatusForbidden || !strings.Contains(body, "USE016") {
		t.Errorf("a suspended item = %d %s", status, body)
	}

	records := readJSON[struct {
		Items []struct {
			ActorID  string         `json:"actor_id"`
			Result   string         `json:"result"`
			TargetID string         `json:"target_id"`
			Details  map[string]any `json:"details"`
		} `json:"items"`
	}](t, admin.ok("GET", "/api/v3/audit-events?action=secrets:take_out", nil, nil))
	results := map[string]int{}
	for _, r := range records.Items {
		results[r.ActorID+" "+r.Result]++
		if r.Result == "success" && (r.TargetID != item.ID || r.Details["version"] != float64(1)) {
			t.Errorf("record = %+v", r)
		}
	}
	if results[batch+" success"] != 1 || results[outsider+" success"] != 1 || results[outsider+" denied"] != 1 ||
		results[batch+" denied"] != 2 || len(results) != 4 {
		t.Errorf("records = %v", results)
	}
}
