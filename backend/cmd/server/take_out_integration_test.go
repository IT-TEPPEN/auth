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

// takeOuts is a server with SECRETS_ENABLED and an approved app that may ask for secrets:read and
// sites:read for its system users.
type takeOuts struct {
	t         *testing.T
	newClient func() *client
	admin     *client
	issuer    string
	key       appKey
	app       string
}

func newTakeOuts(t *testing.T) *takeOuts {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	admin := signedInAdmin(newClient)
	key := newAppKey(t)
	app := approvedAppWithKey(t, newClient, admin, "経費", key)
	admin.ok("POST", "/api/v3/apps/"+app+"/grants", map[string]any{"api_id": "api-secrets", "scope": "secrets:read", "mode": "system_user"}, nil)
	admin.ok("POST", "/api/v3/apps/"+app+"/grants", map[string]any{"api_id": "api-selfauth", "scope": "sites:read", "mode": "system_user"}, nil)
	return &takeOuts{t: t, newClient: newClient, admin: admin, issuer: os.Getenv("ISSUER_URL"), key: key, app: app}
}

var readsSecrets = map[string]any{"api_id": "api-secrets", "scope": "secrets:read"}

func (f *takeOuts) secretsAPI() string { return f.issuer + "/apis/api-secrets" }

func (f *takeOuts) systemUser(name string, scopes ...map[string]any) string {
	id := systemUserOf(f.t, f.admin, f.app, name)
	f.admin.ok("PATCH", "/api/v3/system-users/"+id, map[string]any{"version": 1, "scopes": scopes}, nil)
	return id
}

// group makes a group with the system users in it.
func (f *takeOuts) group(name string, systemUsers ...string) string {
	id := readJSON[struct{ ID string }](f.t, f.admin.ok("POST", "/api/v3/groups", map[string]any{"name": name}, nil)).ID
	for _, systemUser := range systemUsers {
		f.admin.ok("POST", "/api/v3/groups/"+id+"/system-users", map[string]any{"system_user_id": systemUser}, nil)
	}
	return id
}

func (f *takeOuts) item(group, name string, attributes map[string]string, token string) string {
	return readJSON[struct{ ID string }](f.t, f.admin.ok("POST", "/api/v3/secrets", map[string]any{
		"group_id": group, "kind": "generic", "name": name, "usage": "system", "attributes": attributes, "secrets": map[string]string{"token": token},
	}, nil)).ID
}

func (f *takeOuts) tokenFor(systemUser, resource string) string {
	f.t.Helper()
	status, _, body := f.newClient().form("/oauth2/token", url.Values{
		"grant_type": {jwtBearer}, "assertion": {f.key.asking(f.app, systemUser, f.issuer+"/oauth2/token")}, "resource": {resource},
	})
	got := readJSON[oauthAnswer](f.t, body)
	if status != http.StatusOK {
		f.t.Fatalf("token for %s = %d %+v", systemUser, status, got)
	}
	return got.AccessToken
}

func (f *takeOuts) post(token, path string, body any) (int, http.Header, string) {
	f.t.Helper()
	header := map[string]string{}
	if token != "" {
		header["Authorization"] = "Bearer " + token
	}
	status, h, out := f.newClient().send("POST", path, body, header)
	return status, h, string(out)
}

type takeOutRecord struct {
	ActorID  string         `json:"actor_id"`
	Result   string         `json:"result"`
	TargetID string         `json:"target_id"`
	Details  map[string]any `json:"details"`
}

func (f *takeOuts) records() []takeOutRecord {
	return readJSON[struct{ Items []takeOutRecord }](f.t, f.admin.ok("GET", "/api/v3/audit-events?action=secrets:take_out", nil, nil)).Items
}

// A system user of an approved app takes out the secrets its group may use, with a token for the
// secrets service's API and secrets:read (ADR-016 §7, §8); every take-out is in the audit log.
func TestSystemUsersTakeOutTheirGroupsSecrets(t *testing.T) {
	f := newTakeOuts(t)
	batch, outsider := f.systemUser("batch", readsSecrets), f.systemUser("outsider", readsSecrets)
	sites := f.systemUser("sites", map[string]any{"api_id": "api-selfauth", "scope": "sites:read"})
	team, other := f.group("決済チーム", batch, sites), f.group("在庫チーム")
	item := f.item(team, "決済 API", map[string]string{"url": "https://pay.example"}, "pay-s3cret")
	otherItem := f.item(other, "在庫 API", nil, "stock-s3cret")
	takeOut := func(token, id string) (int, http.Header, string) {
		t.Helper()
		return f.post(token, "/api/v3/secrets/"+id+"/take-out", nil)
	}

	batchToken := f.tokenFor(batch, f.secretsAPI())
	status, header, body := takeOut(batchToken, item)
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
	f.admin.ok("POST", "/api/v3/groups/"+other+"/system-users", map[string]any{"system_user_id": outsider}, nil)
	outsiderToken := f.tokenFor(outsider, f.secretsAPI())
	if status, _, body := takeOut(outsiderToken, item); status != http.StatusForbidden || !strings.Contains(body, "USE015") {
		t.Errorf("before the share = %d %s", status, body)
	}
	f.admin.ok("PUT", "/api/v3/secrets/"+item+"/shares/"+other, map[string]any{}, nil)
	if status, _, body := takeOut(outsiderToken, item); status != http.StatusOK || !strings.Contains(body, "pay-s3cret") {
		t.Errorf("after the share = %d %s", status, body)
	}

	for name, tc := range map[string]struct {
		token, id string
		status    int
		code      string
	}{
		"another group's item":    {batchToken, otherItem, http.StatusForbidden, "USE015"},
		"no token":                {"", item, http.StatusUnauthorized, "UTK203"},
		"a token for another API": {f.tokenFor(sites, f.issuer+"/api"), item, http.StatusUnauthorized, "UTK201"},
		"an unknown item":         {batchToken, "secret-unknown1", http.StatusNotFound, "USE001"},
		// A token without secrets:read for the API is not issued; the guard's test covers one.
	} {
		if status, _, body := takeOut(tc.token, tc.id); status != tc.status || !strings.Contains(body, tc.code) || strings.Contains(body, "s3cret") {
			t.Errorf("%s = %d %s", name, status, body)
		}
	}
	// A person's cookie does not take out.
	if status, _, _ := f.admin.send("POST", "/api/v3/secrets/"+item+"/take-out", nil, nil); status != http.StatusUnauthorized {
		t.Errorf("an administrator's cookie = %d", status)
	}

	f.admin.ok("POST", "/api/v3/secrets/"+item+"/suspend", nil, nil)
	if status, _, body := takeOut(batchToken, item); status != http.StatusForbidden || !strings.Contains(body, "USE016") {
		t.Errorf("a suspended item = %d %s", status, body)
	}

	results := map[string]int{}
	for _, r := range f.records() {
		results[r.ActorID+" "+r.Result]++
		if r.Result == "success" && (r.TargetID != item || r.Details["version"] != float64(1)) {
			t.Errorf("record = %+v", r)
		}
	}
	if results[batch+" success"] != 1 || results[outsider+" success"] != 1 || results[outsider+" denied"] != 1 ||
		results[batch+" denied"] != 2 || len(results) != 4 {
		t.Errorf("records = %v", results)
	}
}

// A system user chooses the item to take out by its kind and attributes; a suspended item gives way
// to an active one that matches (ADR-016 §8).
func TestSystemUsersTakeOutTheItemTheyChoose(t *testing.T) {
	f := newTakeOuts(t)
	batch, loner := f.systemUser("batch", readsSecrets), f.systemUser("loner", readsSecrets)
	team, other := f.group("決済チーム", batch), f.group("在庫チーム")
	pay := f.item(team, "決済 API", map[string]string{"url": "https://pay.example", "env": "prod"}, "pay-s3cret")
	f.item(team, "決済 API（検証）", map[string]string{"url": "https://pay.example", "env": "staging"}, "staging-s3cret")
	shared := f.item(other, "在庫 API", map[string]string{"url": "https://stock.example"}, "stock-s3cret")
	f.admin.ok("PUT", "/api/v3/secrets/"+shared+"/shares/"+team, map[string]any{}, nil)
	f.item(other, "経理 API", map[string]string{"url": "https://books.example"}, "books-s3cret")

	token := f.tokenFor(batch, f.secretsAPI())
	takeOut := func(token string, condition map[string]any) (int, string) {
		t.Helper()
		status, header, body := f.post(token, "/api/v3/secrets/take-out", condition)
		if status == http.StatusOK && header.Get("Cache-Control") != "no-store" {
			t.Errorf("Cache-Control = %q", header.Get("Cache-Control"))
		}
		return status, body
	}
	chosen := func(condition map[string]any) string {
		t.Helper()
		status, body := takeOut(token, condition)
		got := struct {
			ID      string            `json:"id"`
			Secrets map[string]string `json:"secrets"`
			MaxAge  int               `json:"max_age"`
		}{}
		_ = json.Unmarshal([]byte(body), &got)
		if status != http.StatusOK || got.MaxAge != 300 {
			t.Fatalf("take-out %v = %d %s", condition, status, body)
		}
		return got.ID + " " + got.Secrets["token"]
	}

	if got := chosen(map[string]any{"kind": "generic", "attributes": map[string]string{"url": "https://pay.example", "env": "prod"}}); got != pay+" pay-s3cret" {
		t.Errorf("by url and env = %s", got)
	}
	if got := chosen(map[string]any{"kind": "generic", "attributes": map[string]string{"url": "https://stock.example"}}); got != shared+" stock-s3cret" {
		t.Errorf("a shared item = %s", got)
	}

	for name, tc := range map[string]struct {
		token     string
		condition map[string]any
		status    int
		code      string
	}{
		"two match":            {token, map[string]any{"kind": "generic", "attributes": map[string]string{"url": "https://pay.example"}}, http.StatusConflict, "USE018"},
		"none match":           {token, map[string]any{"kind": "generic", "attributes": map[string]string{"env": "dev"}}, http.StatusNotFound, "USE017"},
		"another group's item": {token, map[string]any{"kind": "generic", "attributes": map[string]string{"url": "https://books.example"}}, http.StatusNotFound, "USE017"},
		"another kind":         {token, map[string]any{"kind": "db:postgres", "attributes": map[string]string{"host": "pay.example"}}, http.StatusNotFound, "USE017"},
		"an unknown kind":      {token, map[string]any{"kind": "unknown"}, http.StatusBadRequest, "kind"},
		"an empty value":       {token, map[string]any{"kind": "generic", "attributes": map[string]string{"env": ""}}, http.StatusBadRequest, "attributes.env"},
		"no kind":              {token, map[string]any{}, http.StatusBadRequest, "kind"},
		"no token":             {"", map[string]any{"kind": "generic"}, http.StatusUnauthorized, "UTK203"},
		"in no group":          {f.tokenFor(loner, f.secretsAPI()), map[string]any{"kind": "generic"}, http.StatusForbidden, "USE015"},
	} {
		if status, body := takeOut(tc.token, tc.condition); status != tc.status || !strings.Contains(body, tc.code) || strings.Contains(body, "s3cret") {
			t.Errorf("%s = %d %s", name, status, body)
		}
	}

	// An item replaced by a new one and suspended gives way; alone, it is refused as suspended.
	prod := map[string]any{"kind": "generic", "attributes": map[string]string{"url": "https://pay.example", "env": "prod"}}
	f.admin.ok("POST", "/api/v3/secrets/"+pay+"/suspend", nil, nil)
	if status, body := takeOut(token, prod); status != http.StatusForbidden || !strings.Contains(body, "USE016") {
		t.Errorf("only a suspended item matches = %d %s", status, body)
	}
	replacement := f.item(team, "決済 API（新）", map[string]string{"url": "https://pay.example", "env": "prod"}, "new-s3cret")
	if got := chosen(prod); got != replacement+" new-s3cret" {
		t.Errorf("after the replacement = %s", got)
	}

	results := map[string]int{}
	for _, r := range f.records() {
		results[r.ActorID+" "+r.Result+" "+r.TargetID]++
	}
	want := map[string]int{
		batch + " success " + pay: 1, batch + " success " + shared: 1, batch + " success " + replacement: 1,
		batch + " denied " + pay: 1, loner + " denied ": 1,
	}
	if len(results) != len(want) {
		t.Errorf("records = %v", results)
	}
	for key, n := range want {
		if results[key] != n {
			t.Errorf("records = %v, want %v", results, want)
			break
		}
	}
}
