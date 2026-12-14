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

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

// The server keeps the standard-format signing keys only with a master key (ADR-021 §2-3): the
// first start makes the signing key and the next one, and later starts find them.
func TestStartupKeepsStandardSigningKeys(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_ADMIN_EMAIL", "admin@example.com")
	t.Setenv("APP_ADMIN_PASSWORD", "admin-password")
	start := func(localKey string) *client {
		t.Helper()
		cfg := config.Load()
		cfg.Env = config.Development
		cfg.KMS.LocalKey = localKey
		handler, err := newApp(ctx, cfg, pool, &mailbox{})
		if err != nil {
			t.Fatal(err)
		}
		server := httptest.NewServer(handler)
		t.Cleanup(server.Close)
		jar, _ := cookiejar.New(nil)
		admin := &client{t: t, base: server.URL, http: &http.Client{Jar: jar}, secrets: &secretSet{values: map[string]bool{}}}
		admin.ok("POST", "/api/auth/sign-in", map[string]any{"email": "admin@example.com", "password": "admin-password"}, nil)
		return admin
	}
	states := func(admin *client) string {
		t.Helper()
		var list struct {
			Items []struct {
				State string `json:"state"`
			} `json:"items"`
		}
		if err := json.Unmarshal(admin.ok("GET", "/api/v3/signing-keys", nil, nil), &list); err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, k := range list.Items {
			out = append(out, k.State)
		}
		return strings.Join(out, ",")
	}

	if got := states(start("")); got != "" {
		t.Errorf("without a master key: %s", got)
	}
	localKey := base64.StdEncoding.EncodeToString(make([]byte, 32))
	if got, want := states(start(localKey)), "signing,next"; got != want {
		t.Errorf("first start with a master key: %s, want %s", got, want)
	}
	if got, want := states(start(localKey)), "signing,next"; got != want {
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
