//go:build integration

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

// TestDeactivateUser goes through the HTTP API, so that the wiring between the account and session
// contexts is checked too (ADR-013).
func TestDeactivateUser(t *testing.T) {
	ctx := context.Background()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_ADMIN_EMAIL", "admin@example.com")
	t.Setenv("APP_ADMIN_PASSWORD", "admin-password")
	handler, err := newApp(ctx, config.Load(), pool, &mailbox{})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	secrets := &secretSet{values: map[string]bool{}}
	newClient := func() *client {
		jar, _ := cookiejar.New(nil)
		return &client{t: t, base: server.URL, http: &http.Client{Jar: jar}, secrets: secrets}
	}
	expect := func(c *client, method, path string, body any, header map[string]string, status int, contains string) {
		t.Helper()
		got, out := c.do(method, path, body, header)
		if got != status || !strings.Contains(string(out), contains) {
			t.Errorf("%s %s = %d %s, want %d with %s", method, path, got, out, status, contains)
		}
	}

	admin := newClient()
	admin.ok("POST", "/api/auth/sign-in", map[string]any{"email": "admin@example.com", "password": "admin-password"}, nil)

	user := newClient()
	user.ok("POST", "/api/auth/sign-up", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)
	var me struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(user.ok("POST", "/api/users", map[string]any{"employee_num": "A001", "last_name": "山田", "first_name": "太郎"}, nil), &me)
	var app struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.Unmarshal(user.ok("POST", "/api/tokens", map[string]any{"usecase": "app1"}, nil), &app)
	appRefresh := map[string]string{"Authorization": "Bearer " + app.RefreshToken}
	anon := newClient()
	anon.ok("POST", "/api/tokens/refresh", map[string]any{"usecase": "app1"}, appRefresh)

	usersPath := fmt.Sprintf("/api/users/%d", me.ID)
	expect(user, "PATCH", "/api/users/1/active/0", nil, nil, http.StatusForbidden, "UAU107")
	expect(admin, "PATCH", usersPath+"/active/0", nil, nil, http.StatusOK, `"status":"deactivated"`)

	// Every session of the user ends: this application's and the other application's.
	expect(user, "POST", "/api/auth/refresh", nil, nil, http.StatusUnauthorized, "UTK104")
	expect(anon, "POST", "/api/tokens/refresh", map[string]any{"usecase": "app1"}, appRefresh, http.StatusUnauthorized, "UTK104")
	expect(newClient(), "POST", "/api/auth/sign-in", map[string]any{"email": "user@example.com", "password": "user-password"}, nil, http.StatusBadRequest, "UAU007")

	expect(anon, "GET", "/api/users", nil, nil, http.StatusOK, "[]")
	expect(anon, "GET", "/api/users?status=deactivated", nil, nil, http.StatusOK, `"email":"user@example.com"`)
	expect(anon, "GET", "/api/users?status=deleted", nil, nil, http.StatusUnprocessableEntity, "enum")
	expect(anon, "GET", usersPath, nil, nil, http.StatusOK, `"status":"deactivated"`)

	expect(admin, "PATCH", usersPath+"/active/1", nil, nil, http.StatusOK, `"status":"active"`)
	newClient().ok("POST", "/api/auth/sign-in", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)

	var recorded string
	if err := pool.QueryRow(ctx, `SELECT string_agg(action || ' ' || result || coalesce(' ' || reason, ''), ',' ORDER BY id)
		FROM audit_events WHERE action IN ('users:deactivate', 'users:reactivate') OR reason = 'account_deactivated'`).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	// The refusal (403) is recorded by the HTTP layer, with who asked and from where.
	if want := "users:deactivate denied not_allowed,users:deactivate success,auth:sign_in failure account_deactivated,users:reactivate success"; recorded != want {
		t.Errorf("audit_events = %s, want %s", recorded, want)
	}
	var denied string
	if err := pool.QueryRow(ctx, `SELECT actor_type || '/' || actor_id || ' ' || target_type || '/' || target_id || ' ' ||
		(ip IS NOT NULL AND request_id IS NOT NULL)::text FROM audit_events WHERE result = 'denied'`).Scan(&denied); err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("user/%d users/1 true", me.ID); denied != want {
		t.Errorf("denied = %s, want %s", denied, want)
	}
}
