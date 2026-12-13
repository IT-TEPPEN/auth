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

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

// TestDeactivateUser goes through the HTTP API, so that the wiring between the account and session
// contexts is checked too (ADR-013).
func TestDeactivateUser(t *testing.T) {
	ctx := context.Background()
	pool, newClient, expect := startApp(t)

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
	expect(anon, "GET", "/api/users?status=removed", nil, nil, http.StatusUnprocessableEntity, "enum")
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

type expectFunc func(c *client, method, path string, body any, header map[string]string, status int, contains string)

// startApp serves the app on a new database, with admin@example.com as the startup admin.
func startApp(t *testing.T) (*pgxpool.Pool, func() *client, expectFunc) {
	t.Helper()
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
	t.Cleanup(server.Close)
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
	return pool, newClient, expect
}

// signedUp signs up a user with a profile and returns the client signed in as them and their ID.
func signedUp(newClient func() *client, email, employeeNum string) (*client, int64) {
	c := newClient()
	c.ok("POST", "/api/auth/sign-up", map[string]any{"email": email, "password": "user-password"}, nil)
	var me struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(c.ok("POST", "/api/users", map[string]any{"employee_num": employeeNum, "last_name": "山田", "first_name": "太郎"}, nil), &me)
	return c, me.ID
}

// Deactivating the only manager of a system user is refused unless forced; forcing stops the system
// user in the same request, and its manager starts it again after coming back (ADR-013 6).
func TestDeactivateTheOnlyManagerOfASystemUser(t *testing.T) {
	ctx := context.Background()
	pool, newClient, expect := startApp(t)
	admin := newClient()
	admin.ok("POST", "/api/auth/sign-in", map[string]any{"email": "admin@example.com", "password": "admin-password"}, nil)
	user, userID := signedUp(newClient, "user@example.com", "A001")
	colleague, colleagueID := signedUp(newClient, "colleague@example.com", "A002")

	var alone, shared struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(user.ok("POST", "/api/v2/system-users", map[string]any{"username": "alone"}, nil), &alone)
	_ = json.Unmarshal(user.ok("POST", "/api/v2/system-users", map[string]any{"username": "shared"}, nil), &shared)
	user.ok("POST", "/api/v2/system-users/"+shared.ID+"/managers", map[string]any{"user_id": colleagueID}, nil)

	usersPath := fmt.Sprintf("/api/users/%d", userID)
	expect(admin, "PATCH", usersPath+"/active/0", nil, nil, http.StatusConflict,
		`"system_users":[{"id":"`+alone.ID+`","username":"alone"}]`)
	expect(admin, "PATCH", usersPath+"/active/0?force=yes", nil, nil, http.StatusUnprocessableEntity, "force")
	expect(admin, "GET", usersPath, nil, nil, http.StatusOK, `"status":"active"`)

	expect(admin, "PATCH", usersPath+"/active/0?force=1", nil, nil, http.StatusOK, `"status":"deactivated"`)
	expect(admin, "GET", "/api/v2/system-users/"+alone.ID, nil, nil, http.StatusOK, `"is_active":false`)
	expect(admin, "GET", "/api/v2/system-users/"+shared.ID, nil, nil, http.StatusOK, `"is_active":true`)
	// The colleague still manages the shared one; the deactivated user stays its manager.
	expect(colleague, "PATCH", "/api/v2/system-users/"+shared.ID, map[string]any{"username": "shared2"}, nil, http.StatusOK, `"manager_ids":[`)
	// A deactivated user cannot become a manager.
	expect(colleague, "POST", "/api/v2/system-users/"+shared.ID+"/managers", map[string]any{"user_id": userID}, nil, http.StatusNotFound, "USU005")

	// Coming back does not start the system user; its manager does, after checking it.
	expect(admin, "PATCH", usersPath+"/active/1", nil, nil, http.StatusOK, `"status":"active"`)
	expect(admin, "GET", "/api/v2/system-users/"+alone.ID, nil, nil, http.StatusOK, `"is_active":false`)
	user = newClient()
	user.ok("POST", "/api/auth/sign-in", map[string]any{"email": "user@example.com", "password": "user-password"}, nil)
	expect(colleague, "PATCH", "/api/v2/system-users/"+alone.ID+"/active/1", nil, nil, http.StatusForbidden, "USU309")
	expect(user, "PATCH", "/api/v2/system-users/"+alone.ID+"/active/1", nil, nil, http.StatusOK, `"is_active":true`)

	var recorded string
	if err := pool.QueryRow(ctx, `SELECT string_agg(action || ' ' || result || ' ' || target_type, ',' ORDER BY id)
		FROM audit_events WHERE action IN ('users:deactivate', 'users:reactivate', 'system_users:deactivate', 'system_users:reactivate')`).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if want := "system_users:deactivate success system_users,users:deactivate success users,users:reactivate success users," +
		"system_users:reactivate denied system_users,system_users:reactivate success system_users"; recorded != want {
		t.Errorf("audit_events = %s, want %s", recorded, want)
	}
	var details string
	if err := pool.QueryRow(ctx, `SELECT details->>'deactivated_system_users' FROM audit_events WHERE action = 'users:deactivate'`).Scan(&details); err != nil {
		t.Fatal(err)
	}
	if want := `["` + alone.ID + `"]`; details != want {
		t.Errorf("deactivated_system_users = %s, want %s", details, want)
	}
}

// Deleting keeps the record and frees the email; the system users only this user managed are deleted
// with their keys when forced, and the user stops managing the others (ADR-013 3 and 6).
func TestDeleteUser(t *testing.T) {
	ctx := context.Background()
	pool, newClient, expect := startApp(t)
	admin := newClient()
	admin.ok("POST", "/api/auth/sign-in", map[string]any{"email": "admin@example.com", "password": "admin-password"}, nil)
	user, userID := signedUp(newClient, "user@example.com", "A001")
	colleague, colleagueID := signedUp(newClient, "colleague@example.com", "A002")

	var alone, shared struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(user.ok("POST", "/api/v2/system-users", map[string]any{"username": "alone"}, nil), &alone)
	_ = json.Unmarshal(user.ok("POST", "/api/v2/system-users", map[string]any{"username": "shared"}, nil), &shared)
	user.ok("POST", "/api/v2/system-users/"+alone.ID+"/access-keys", map[string]any{"name": "key"}, nil)
	user.ok("POST", "/api/v2/system-users/"+shared.ID+"/managers", map[string]any{"user_id": colleagueID}, nil)
	// Stopped system users count too: nobody could ever start them again.
	user.ok("PATCH", "/api/v2/system-users/"+alone.ID+"/active/0", nil, nil)

	usersPath := fmt.Sprintf("/api/users/%d", userID)
	expect(user, "DELETE", fmt.Sprintf("/api/users/%d", colleagueID), nil, nil, http.StatusForbidden, "UAU108")
	expect(admin, "DELETE", "/api/users/1", nil, nil, http.StatusBadRequest, "UAU021")
	expect(admin, "DELETE", usersPath, nil, nil, http.StatusConflict, `"system_users":[{"id":"`+alone.ID+`","username":"alone"}]`)
	expect(admin, "DELETE", usersPath+"?force=1", nil, nil, http.StatusOK, `"status":"deleted"`)

	expect(admin, "GET", "/api/v2/system-users/"+alone.ID, nil, nil, http.StatusOK, `"access_keys":[]`)
	expect(admin, "GET", "/api/v2/system-users?is_deleted=true&is_active=all", nil, nil, http.StatusOK, `"id":"`+alone.ID+`"`)
	expect(admin, "GET", "/api/v2/system-users/"+shared.ID, nil, nil, http.StatusOK, fmt.Sprintf(`"manager_ids":[%d]`, colleagueID))
	expect(colleague, "PATCH", "/api/v2/system-users/"+shared.ID, map[string]any{"username": "shared2"}, nil, http.StatusOK, `"username":"shared2"`)

	// The record stays; the account is gone from lists and sign-in, and its changes are refused.
	expect(admin, "GET", usersPath, nil, nil, http.StatusOK, `"email":"user@example.com"`)
	expect(admin, "GET", "/api/users?status=deleted", nil, nil, http.StatusOK, `"status":"deleted"`)
	expect(user, "POST", "/api/auth/refresh", nil, nil, http.StatusUnauthorized, "UTK104")
	expect(newClient(), "POST", "/api/auth/sign-in", map[string]any{"email": "user@example.com", "password": "user-password"}, nil, http.StatusBadRequest, "UAU007")
	expect(admin, "PATCH", usersPath+"/active/1", nil, nil, http.StatusBadRequest, "UAU023")

	// The same person is created again with a new ID, the same email and the same employee number.
	_, again := signedUp(newClient, "user@example.com", "A001")
	if again == userID || again == 0 {
		t.Errorf("new ID = %d, deleted ID = %d", again, userID)
	}

	var recorded string
	if err := pool.QueryRow(ctx, `SELECT string_agg(action || ' ' || result, ',' ORDER BY id) FROM audit_events
		WHERE action IN ('users:delete', 'system_users:delete', 'system_users:remove_manager') AND id > (
			SELECT max(id) FROM audit_events WHERE action = 'system_users:deactivate')`).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if want := "users:delete denied,system_users:delete success,system_users:remove_manager success,users:delete success"; recorded != want {
		t.Errorf("audit_events = %s, want %s", recorded, want)
	}
}

// The account and what changes with it in the other contexts are one transaction (ADR-023 3): when
// saving the account fails, the system users and the sessions stay as they were.
func TestFailedUserChangeKeepsOtherContexts(t *testing.T) {
	ctx := context.Background()
	pool, newClient, expect := startApp(t)
	admin := newClient()
	admin.ok("POST", "/api/auth/sign-in", map[string]any{"email": "admin@example.com", "password": "admin-password"}, nil)
	user, userID := signedUp(newClient, "user@example.com", "A001")
	var alone struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(user.ok("POST", "/api/v2/system-users", map[string]any{"username": "alone"}, nil), &alone)

	if _, err := pool.Exec(ctx, `
		CREATE FUNCTION refuse_user_change() RETURNS trigger AS $$ BEGIN RAISE EXCEPTION 'refused by the test'; END $$ LANGUAGE plpgsql;
		CREATE TRIGGER refuse_user_change BEFORE UPDATE ON users FOR EACH ROW
		  WHEN (NEW.deactivated_at IS DISTINCT FROM OLD.deactivated_at OR NEW.deleted_at IS DISTINCT FROM OLD.deleted_at)
		  EXECUTE FUNCTION refuse_user_change();`); err != nil {
		t.Fatal(err)
	}
	usersPath := fmt.Sprintf("/api/users/%d", userID)
	expect(admin, "PATCH", usersPath+"/active/0?force=1", nil, nil, http.StatusInternalServerError, "")
	expect(admin, "DELETE", usersPath+"?force=1", nil, nil, http.StatusInternalServerError, "")

	expect(admin, "GET", "/api/v2/system-users/"+alone.ID, nil, nil, http.StatusOK, `"is_active":true`)
	expect(user, "POST", "/api/auth/refresh", nil, nil, http.StatusCreated, "")
	var recorded int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE action IN ('users:deactivate', 'users:delete', 'system_users:deactivate', 'system_users:delete')`).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if recorded != 0 {
		t.Errorf("%d audit records of changes rolled back", recorded)
	}
}
