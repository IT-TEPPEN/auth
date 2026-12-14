//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/logging"
)

type apiList struct {
	Items []apiBody `json:"items"`
}

type apiBody struct {
	ID         string `json:"id"`
	Identifier string `json:"identifier"`
	Scopes     []struct {
		Name string `json:"name"`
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

// The server registers its own API from ISSUER_URL (ADR-025 §4), and any signed-in user reads the
// APIs through /api/v3/apis.
func TestSignedInUsersReadTheAuthAppsOwnAPI(t *testing.T) {
	pool := signingKeysDB(t)
	t.Setenv("ISSUER_URL", "http://localhost:8000")
	newClient := startServer(t, pool, "")
	user := newClient()
	user.ok("POST", "/api/auth/sign-up", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)

	list := readJSON[apiList](t, user.ok("GET", "/api/v3/apis", nil, nil))
	want := "api-selfauth http://localhost:8000/api users:read,organizations:read,sites:read"
	if len(list.Items) != 1 || list.Items[0].String() != want || !list.Items[0].BuiltIn || list.Items[0].Version != 1 {
		t.Fatalf("apis = %+v", list.Items)
	}
	if got := readJSON[apiBody](t, user.ok("GET", "/api/v3/apis/api-selfauth", nil, nil)); got.String() != want {
		t.Errorf("api = %s", got)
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

	// The next start with another ISSUER_URL follows it.
	t.Setenv("ISSUER_URL", "http://127.0.0.1:8000")
	user = signedInAdmin(startServer(t, pool, ""))
	if got := readJSON[apiBody](t, user.ok("GET", "/api/v3/apis/api-selfauth", nil, nil)); got.Identifier != "http://127.0.0.1:8000/api" || got.Version != 2 {
		t.Errorf("after ISSUER_URL changed: %+v", got)
	}
	var recorded string
	if err := pool.QueryRow(context.Background(), `SELECT string_agg(actor_type || ' ' || action || ' ' || target_id, ',' ORDER BY id)
		FROM audit_events WHERE action LIKE 'apis:%'`).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if want := "system apis:create api-selfauth,system apis:update api-selfauth"; recorded != want {
		t.Errorf("audit = %s, want %s", recorded, want)
	}
}

// Without ISSUER_URL there is nothing to register, and nothing to log; a failure to register is
// logged and does not stop the server.
func TestStartupWithoutTheAuthAppsOwnAPI(t *testing.T) {
	var logs bytes.Buffer
	saved := slog.Default()
	slog.SetDefault(logging.New(&logs, logging.JSON))
	t.Cleanup(func() { slog.SetDefault(saved) })
	const failure = "認証アプリ自身の API を登録できません"

	pool := signingKeysDB(t)
	t.Setenv("ISSUER_URL", "")
	if list := readJSON[apiList](t, signedInAdmin(startServer(t, pool, "")).ok("GET", "/api/v3/apis", nil, nil)); len(list.Items) != 0 {
		t.Errorf("without ISSUER_URL: %+v", list.Items)
	}
	if strings.Contains(logs.String(), failure) {
		t.Errorf("without ISSUER_URL, logged: %s", logs.String())
	}

	if _, err := pool.Exec(context.Background(), `INSERT INTO apis (id, identifier, name, description, version, created_at, updated_at)
		VALUES ('api-other001', 'http://localhost:8000/api', 'other', '', 1, now(), now())`); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ISSUER_URL", "http://localhost:8000")
	list := readJSON[apiList](t, signedInAdmin(startServer(t, pool, "")).ok("GET", "/api/v3/apis", nil, nil))
	if len(list.Items) != 1 || list.Items[0].ID != "api-other001" {
		t.Errorf("identifier taken: %+v", list.Items)
	}
	if !strings.Contains(logs.String(), failure) {
		t.Errorf("identifier taken, not logged: %s", logs.String())
	}
}
