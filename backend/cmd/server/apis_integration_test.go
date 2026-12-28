//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"strings"
	"testing"

	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	clientdomain "github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/logging"
)

type apiList struct {
	Items []apiBody `json:"items"`
}

type apiBody struct {
	ID         string  `json:"id"`
	AppID      *string `json:"app_id"`
	Identifier string  `json:"identifier"`
	Scopes     []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		GrantPolicy string `json:"grant_policy"`
	} `json:"scopes"`
	BuiltIn bool  `json:"built_in"`
	Version int64 `json:"version"`
}

func (a apiBody) String() string {
	var scopes []string
	for _, scope := range a.Scopes {
		scopes = append(scopes, scope.Name)
	}
	return a.ID + " " + a.Identifier + " " + strings.Join(scopes, ",")
}

func readJSON[T any](t *testing.T, body []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// The server registers its own API (ADR-025 §4), and any signed-in user reads the APIs through
// /api/v3/apis.
func TestSignedInUsersReadTheAuthAppsOwnAPI(t *testing.T) {
	pool := signingKeysDB(t)
	t.Setenv("ISSUER_URL", "http://localhost:8000")
	newClient := startServer(t, pool, "")
	user := newClient()
	user.ok("POST", "/api/auth/sign-up", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)

	list := readJSON[apiList](t, user.ok("GET", "/api/v3/apis", nil, nil))
	want := "api-selfauth http://localhost:8000/api users:read,organizations:read,sites:read,own-organization:read"
	if len(list.Items) != 1 || list.Items[0].String() != want || !list.Items[0].BuiltIn || list.Items[0].AppID != nil || list.Items[0].Version != 1 {
		t.Fatalf("apis = %+v", list.Items)
	}
	got := readJSON[apiBody](t, user.ok("GET", "/api/v3/apis/api-selfauth", nil, nil))
	if got.String() != want {
		t.Errorf("api = %s", got)
	}
	policies := map[string]string{}
	for _, scope := range got.Scopes {
		policies[scope.Name] = scope.GrantPolicy
	}
	if want := map[string]string{
		"users:read": "after_approval", "organizations:read": "after_approval", "sites:read": "on_request", "own-organization:read": "on_request",
	}; !maps.Equal(policies, want) {
		t.Errorf("grant policies = %v", policies)
	}
	for path, want := range map[string]struct {
		status int
		code   string
	}{
		"/api/v3/apis/api-unknown1": {http.StatusNotFound, `"code":"UAP001"`},
		"/api/v3/apis/selfauth":     {http.StatusNotFound, `"code":"UAP001"`},
	} {
		if status, body := user.do("GET", path, nil, nil); status != want.status || !strings.Contains(string(body), want.code) {
			t.Errorf("GET %s = %d %s", path, status, body)
		}
	}
	if status, _ := newClient().do("GET", "/api/v3/apis", nil, nil); status != http.StatusUnauthorized {
		t.Errorf("signed out: %d", status)
	}

	// The next start with another ISSUER_URL shows identifiers built from it; nothing is stored.
	t.Setenv("ISSUER_URL", "http://127.0.0.1:8000")
	user = signedInAdmin(startServer(t, pool, ""))
	if got := readJSON[apiBody](t, user.ok("GET", "/api/v3/apis/api-selfauth", nil, nil)); got.Identifier != "http://127.0.0.1:8000/api" || got.Version != 1 {
		t.Errorf("after ISSUER_URL changed: %+v", got)
	}
	var recorded string
	if err := pool.QueryRow(context.Background(), `SELECT string_agg(actor_type || ' ' || action || ' ' || target_id, ',' ORDER BY id)
		FROM audit_events WHERE action LIKE 'apis:%'`).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if want := "system apis:create api-selfauth"; recorded != want {
		t.Errorf("audit = %s, want %s", recorded, want)
	}
}

// brokenAPIs fails every write.
type brokenAPIs struct{ clientdomain.APIRepository }

var errBroken = errors.New("broken")

func (brokenAPIs) Update(context.Context, clientdomain.APIID, func(context.Context, *clientdomain.API) error) error {
	return errBroken
}

// A failure to register the auth app's own API is logged and does not stop the server.
func TestAFailureToKeepTheAuthAppsOwnAPIIsLogged(t *testing.T) {
	var logs bytes.Buffer
	saved := slog.Default()
	slog.SetDefault(logging.New(&logs, logging.JSON))
	t.Cleanup(func() { slog.SetDefault(saved) })

	keepSelfAPIs(context.Background(), clientapp.NewKeepSelfAPIInternalUsecase(clientapp.KeepSelfAPIInternalDeps{APIRepository: brokenAPIs{}}), false)
	if !strings.Contains(logs.String(), "認証アプリ自身の API を登録できません") || !strings.Contains(logs.String(), "broken") {
		t.Errorf("logs = %s", logs.String())
	}
}

// The server does not start with an ISSUER_URL that leaves no room for the identifiers.
func TestNoStartWithAnIssuerURLTooLongForTheIdentifiers(t *testing.T) {
	cfg := config.Load()
	cfg.Token.IssuerURL = "https://auth.example/" + strings.Repeat("a", 150)
	if _, err := newApp(context.Background(), cfg, signingKeysDB(t), &mailbox{}); err == nil {
		t.Error("started")
	}
}

// The owners of an app make its API through /api/v3/apis and change it (ADR-026 §1); the identifier
// is issued from ISSUER_URL (ADR-026 §6), and everyone signed in sees the API.
func TestOwnersMakeAndChangeTheirAppsAPI(t *testing.T) {
	pool := signingKeysDB(t)
	t.Setenv("ISSUER_URL", "http://localhost:8000")
	newClient := startServer(t, pool, "")
	admin := signedInAdmin(newClient)
	owner, other := newClient(), newClient()
	owner.ok("POST", "/api/auth/sign-up", map[string]any{"email": "owner@example.com", "password": "user-password"}, nil)
	other.ok("POST", "/api/auth/sign-up", map[string]any{"email": "other@example.com", "password": "user-password"}, nil)
	appID := readJSON[appBody](t, owner.ok("POST", "/api/v3/apps", map[string]any{"name": "注文"}, nil)).ID
	expect := func(c *client, method, path string, body any, status int, contains ...string) []byte {
		t.Helper()
		got, out := c.do(method, path, body, nil)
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

	orders := map[string]any{
		"app_id": appID, "name": "注文",
		"scopes": []any{map[string]any{"name": "orders:read", "description": "読む"}, map[string]any{"name": "orders:write"}},
	}
	expect(other, "POST", "/api/v3/apis", orders, http.StatusForbidden, `"code":"UAP002"`)
	expect(owner, "POST", "/api/v3/apis", map[string]any{"name": "a"}, http.StatusBadRequest, `{"in":"body","field":"app_id","code":"missing"`)
	expect(owner, "POST", "/api/v3/apis", map[string]any{"app_id": appID, "name": "", "scopes": []any{
		map[string]any{"name": "Orders"}, map[string]any{"name": "a"}, map[string]any{"name": "a"}, map[string]any{"name": "b", "grant_policy": "always"},
	}}, http.StatusBadRequest, `{"in":"body","field":"name","code":"too_short"`,
		`{"in":"body","field":"scopes.0.name","code":"invalid_format"`, `{"in":"body","field":"scopes.2.name","code":"duplicate"`,
		`{"in":"body","field":"scopes.3.grant_policy","code":"invalid_format","message":"after_approval か on_request にしてください。"`)
	expect(owner, "POST", "/api/v3/apis", map[string]any{"app_id": "app-unknown1", "name": "a"}, http.StatusNotFound, `"code":"UCA001"`)

	req, _ := http.NewRequest("POST", owner.base+"/api/v3/apis", strings.NewReader(`{"app_id":"`+appID+`","name":"注文","scopes":[{"name":"orders:read","description":"読む"}]}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := owner.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	registered := readJSON[apiBody](t, out)
	if res.StatusCode != http.StatusCreated || res.Header.Get("Location") != "/api/v3/apis/"+registered.ID ||
		!strings.HasPrefix(registered.ID, "api-") || registered.String() != registered.ID+" http://localhost:8000/apis/"+registered.ID+" orders:read" ||
		registered.AppID == nil || *registered.AppID != appID || registered.BuiltIn || registered.Version != 1 {
		t.Fatalf("%d Location = %q, registered = %+v", res.StatusCode, res.Header.Get("Location"), registered)
	}
	expect(owner, "POST", "/api/v3/apis", orders, http.StatusConflict, `"code":"UAP008"`)
	if got := readJSON[apiBody](t, other.ok("GET", "/api/v3/apis/"+registered.ID, nil, nil)); got.String() != registered.String() {
		t.Errorf("read by another user = %s", got)
	}

	path := "/api/v3/apis/" + registered.ID
	rename := map[string]any{"version": 1, "name": "受注"}
	expect(other, "PATCH", path, rename, http.StatusForbidden, `"code":"UAP004"`)
	expect(admin, "PATCH", "/api/v3/apis/api-selfauth", rename, http.StatusConflict, `"code":"UAP007"`)
	expect(owner, "PATCH", path, map[string]any{"version": 1, "identifier": "http://other.localhost"}, http.StatusConflict, `"code":"UAP006"`)
	changed := readJSON[apiBody](t, expect(owner, "PATCH", path, map[string]any{
		"version": 1, "identifier": registered.Identifier, "name": "受注",
		"scopes": []any{map[string]any{"name": "orders:read"}, map[string]any{"name": "orders:write", "description": "書く", "grant_policy": "on_request"}},
	}, http.StatusOK))
	if changed.String() != registered.ID+" "+registered.Identifier+" orders:read,orders:write" || changed.Version != 2 ||
		changed.Scopes[0].GrantPolicy != "after_approval" || changed.Scopes[1].GrantPolicy != "on_request" {
		t.Errorf("changed = %+v", changed)
	}
	expect(owner, "PATCH", path, rename, http.StatusConflict, `"code":"UAP005"`)
	expect(admin, "PATCH", path, map[string]any{"version": 2, "scopes": []any{}}, http.StatusOK)

	var recorded string
	if err := pool.QueryRow(context.Background(), `SELECT string_agg(actor_type || ' ' || action || ' ' || result, ',' ORDER BY id)
		FROM audit_events WHERE action LIKE 'apis:%' AND actor_type = 'user'`).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	want := "user apis:create denied,user apis:create success,user apis:update denied,user apis:update success,user apis:update success"
	if recorded != want {
		t.Errorf("audit = %s, want %s", recorded, want)
	}
}

// The next start with another ISSUER_URL gives the apps' APIs identifiers built from it (ADR-026 §6).
func TestAppsAPIsFollowIssuerURL(t *testing.T) {
	pool := signingKeysDB(t)
	t.Setenv("ISSUER_URL", "http://localhost:8000")
	admin := signedInAdmin(startServer(t, pool, ""))
	appID := readJSON[appBody](t, admin.ok("POST", "/api/v3/apps", map[string]any{"name": "注文"}, nil)).ID
	made := readJSON[apiBody](t, admin.ok("POST", "/api/v3/apis", map[string]any{"app_id": appID, "name": "注文"}, nil))
	if made.Identifier != "http://localhost:8000/apis/"+made.ID {
		t.Errorf("made: %+v", made)
	}

	t.Setenv("ISSUER_URL", "http://127.0.0.1:8000")
	admin = signedInAdmin(startServer(t, pool, ""))
	got := readJSON[apiBody](t, admin.ok("GET", "/api/v3/apis/"+made.ID, nil, nil))
	if got.Identifier != "http://127.0.0.1:8000/apis/"+made.ID || got.Version != 1 {
		t.Errorf("after ISSUER_URL changed: %+v", got)
	}
	// The identifier sent back is checked against the current ISSUER_URL.
	rename := map[string]any{"version": 1, "identifier": made.Identifier, "name": "受注"}
	if status, out := admin.do("PATCH", "/api/v3/apis/"+made.ID, rename, nil); status != http.StatusConflict || !strings.Contains(string(out), `"code":"UAP006"`) {
		t.Errorf("old identifier: %d %s", status, out)
	}
	rename["identifier"] = got.Identifier
	admin.ok("PATCH", "/api/v3/apis/"+made.ID, rename, nil)
}
