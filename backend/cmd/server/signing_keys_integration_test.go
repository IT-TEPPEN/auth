//go:build integration

package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

// signingKeysDB is a migrated database with the startup admin's settings.
func signingKeysDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_ADMIN_EMAIL", "admin@example.com")
	t.Setenv("APP_ADMIN_PASSWORD", "admin-password")
	return pool
}

// startServer starts a server on pool with the master key localKey ("" for none) and returns a new
// client for it. The server stops with the test.
func startServer(t *testing.T, pool *pgxpool.Pool, localKey string) func() *client {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	cfg := config.Load()
	cfg.Env = config.Development
	cfg.KMS.LocalKey = localKey
	handler, err := newApp(ctx, cfg, pool, &mailbox{})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return func() *client {
		jar, _ := cookiejar.New(nil)
		return &client{t: t, base: server.URL, http: &http.Client{Jar: jar}, secrets: &secretSet{values: map[string]bool{}}}
	}
}

func signedInAdmin(newClient func() *client) *client {
	admin := newClient()
	admin.ok("POST", "/api/auth/sign-in", map[string]any{"email": "admin@example.com", "password": "admin-password"}, nil)
	return admin
}

type keyList struct {
	Items []struct {
		KID   string `json:"kid"`
		State string `json:"state"`
	} `json:"items"`
}

func readKeys(t *testing.T, body []byte) keyList {
	t.Helper()
	var list keyList
	if err := json.Unmarshal(body, &list); err != nil {
		t.Fatal(err)
	}
	return list
}

// states lists the states, oldest key first.
func (l keyList) states() string {
	var out []string
	for _, k := range l.Items {
		out = append(out, k.State)
	}
	return strings.Join(out, ",")
}

var testLocalKey = base64.StdEncoding.EncodeToString(make([]byte, 32))

// The server keeps the standard-format signing keys only with a master key (ADR-021 §2-3): the
// first start makes the signing key and the next one, and later starts find them.
func TestStartupKeepsStandardSigningKeys(t *testing.T) {
	ctx := context.Background()
	pool := signingKeysDB(t)
	states := func(admin *client) string {
		t.Helper()
		return readKeys(t, admin.ok("GET", "/api/v3/signing-keys", nil, nil)).states()
	}

	if got := states(signedInAdmin(startServer(t, pool, ""))); got != "" {
		t.Errorf("without a master key: %s", got)
	}
	if got, want := states(signedInAdmin(startServer(t, pool, testLocalKey))), "signing,next"; got != want {
		t.Errorf("first start with a master key: %s, want %s", got, want)
	}
	if got, want := states(signedInAdmin(startServer(t, pool, testLocalKey))), "signing,next"; got != want {
		t.Errorf("second start: %s, want %s", got, want)
	}

	var created string
	if err := pool.QueryRow(ctx, `SELECT string_agg(actor_type || ' ' || result, ',' ORDER BY id)
		FROM audit_events WHERE action = 'signing_keys:create'`).Scan(&created); err != nil {
		t.Fatal(err)
	}
	if want := "system success,system success"; created != want {
		t.Errorf("signing_keys:create = %s, want %s", created, want)
	}
}

// An administrator revokes and rotates through /api/v3 (ADR-021 §6); the answers are problem
// details (ADR-018) and the audit log names who did it.
func TestAdministratorRevokesAndRotatesSigningKeys(t *testing.T) {
	ctx := context.Background()
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, testLocalKey)
	admin := signedInAdmin(newClient)
	user := newClient()
	user.ok("POST", "/api/auth/sign-up", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)
	expect := func(c *client, method, path string, status int, contains string) []byte {
		t.Helper()
		got, out := c.do(method, path, nil, nil)
		if got != status || !strings.Contains(string(out), contains) {
			t.Errorf("%s %s = %d %s, want %d with %s", method, path, got, out, status, contains)
		}
		return out
	}
	keys := readKeys(t, admin.ok("GET", "/api/v3/signing-keys", nil, nil))
	signing := keys.Items[0].KID

	expect(user, "POST", "/api/v3/signing-keys/"+signing+"/revoke", http.StatusForbidden, `"code":"USK002"`)
	expect(user, "POST", "/api/v3/signing-keys/rotate", http.StatusForbidden, `"code":"USK003"`)
	expect(admin, "POST", "/api/v3/signing-keys/no-such-kid/revoke", http.StatusNotFound, `"code":"USK004"`)

	after := readKeys(t, expect(admin, "POST", "/api/v3/signing-keys/"+signing+"/revoke", http.StatusOK, `"items"`))
	if got, want := after.states(), "revoked,signing,next"; got != want {
		t.Errorf("after revoking: %s, want %s", got, want)
	}
	expect(admin, "POST", "/api/v3/signing-keys/"+signing+"/revoke", http.StatusConflict, `"code":"USK005"`)

	after = readKeys(t, expect(admin, "POST", "/api/v3/signing-keys/rotate", http.StatusOK, `"items"`))
	if got, want := after.states(), "revoked,verify_only,signing,next"; got != want {
		t.Errorf("after rotating: %s, want %s", got, want)
	}

	var recorded string
	if err := pool.QueryRow(ctx, `SELECT string_agg(action || ' ' || actor_type || ' ' || result, ',' ORDER BY id)
		FROM audit_events WHERE action IN ('signing_keys:revoke', 'signing_keys:rotate')`).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if want := "signing_keys:revoke user denied,signing_keys:rotate user denied," +
		"signing_keys:revoke user success,signing_keys:rotate user success"; recorded != want {
		t.Errorf("audit_events = %s\nwant %s", recorded, want)
	}
}
