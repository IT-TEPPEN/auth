//go:build integration

package main

import (
	"context"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

// With ISSUER_URL and a master key, the server makes the standard-format keys at startup; without
// them, it makes none and starts all the same.
func TestStandardKeysAtStartup(t *testing.T) {
	for _, tc := range []struct {
		name     string
		issuer   string
		localKey string
		wantKeys int
	}{
		{"configured", "http://localhost:8000", "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=", 2},
		{"no master key", "http://localhost:8000", "", 0},
		{"no issuer", "", "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			pool := pg.Connect(t, pg.NewDatabase(t))
			if _, err := database.Migrate(ctx, pool); err != nil {
				t.Fatal(err)
			}
			t.Setenv("APP_ENV", "development")
			t.Setenv("ISSUER_URL", tc.issuer)
			t.Setenv("LOCAL_KMS_KEY", tc.localKey)
			cfg := config.Load()
			if err := cfg.Check(); err != nil {
				t.Fatal(err)
			}
			if _, err := newApp(ctx, cfg, pool, &mailbox{}); err != nil {
				t.Fatal(err)
			}
			var keys, events int
			if err := pool.QueryRow(ctx, `SELECT count(*) FROM standard_signing_keys`).Scan(&keys); err != nil {
				t.Fatal(err)
			}
			if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE action = 'signing_keys:create' AND actor_type = 'system'`).Scan(&events); err != nil {
				t.Fatal(err)
			}
			if keys != tc.wantKeys || events != tc.wantKeys {
				t.Errorf("keys = %d, audit events = %d, want %d", keys, events, tc.wantKeys)
			}
		})
	}
}
