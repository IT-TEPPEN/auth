//go:build integration

package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

type appBody struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	URL         string  `json:"url"`
	Owners      []int64 `json:"owners"`
	Version     int64   `json:"version"`
}

func (a appBody) String() string {
	return fmt.Sprintf("%s %s owners=%v v%d", a.Name, a.Description, a.Owners, a.Version)
}

func accountIDOf(t *testing.T, pool *pgxpool.Pool, email string) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(context.Background(), `SELECT id FROM users WHERE email = $1`, email).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// Anyone signed in makes an app through /api/v3/apps and owns it (ADR-026 §1); the owners and
// administrators read and change it.
func TestUsersMakeAndOwnApps(t *testing.T) {
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, "")
	admin := signedInAdmin(newClient)
	signUp := func(email, employeeNum string) (*client, int64) {
		c := newClient()
		c.ok("POST", "/api/auth/sign-up", map[string]any{"email": email, "password": "user-password"}, nil)
		c.ok("POST", "/api/users", map[string]any{"employee_num": employeeNum, "last_name": "山田", "first_name": "太郎"}, nil)
		return c, accountIDOf(t, pool, email)
	}
	alice, aliceID := signUp("alice@example.com", "A001")
	bob, bobID := signUp("bob@example.com", "A002")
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

	expect(alice, "POST", "/api/v3/apps", map[string]any{"name": "", "description": strings.Repeat("a", 201)}, http.StatusBadRequest,
		`"code":"UCM001"`, `{"in":"body","field":"name","code":"too_short"`, `{"in":"body","field":"description","code":"too_long"`)
	expect(alice, "POST", "/api/v3/apps", map[string]any{"description": 1}, http.StatusBadRequest,
		`{"in":"body","field":"name","code":"missing"`, `{"in":"body","field":"description","code":"invalid_type"`)
	req, _ := http.NewRequest("POST", alice.base+"/api/v3/apps", strings.NewReader(`{"name":"経費"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := alice.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	created := readJSON[appBody](t, out)
	if res.StatusCode != http.StatusCreated || !strings.HasPrefix(created.ID, "app-") ||
		created.String() != fmt.Sprintf("経費  owners=[%d] v1", aliceID) || res.Header.Get("Location") != "/api/v3/apps/"+created.ID {
		t.Fatalf("%d Location = %q, created = %+v", res.StatusCode, res.Header.Get("Location"), created)
	}
	path := "/api/v3/apps/" + created.ID
	expect(bob, "POST", "/api/v3/apps", map[string]any{"name": "在庫"}, http.StatusCreated)

	if list := readJSON[struct{ Items []appBody }](t, alice.ok("GET", "/api/v3/apps", nil, nil)); len(list.Items) != 1 || list.Items[0].ID != created.ID {
		t.Errorf("alice lists %+v", list.Items)
	}
	if list := readJSON[struct{ Items []appBody }](t, admin.ok("GET", "/api/v3/apps", nil, nil)); len(list.Items) != 2 {
		t.Errorf("admin lists %+v", list.Items)
	}
	expect(bob, "GET", path, nil, http.StatusForbidden, `"code":"UCA002"`)
	expect(alice, "GET", "/api/v3/apps/app-unknown1", nil, http.StatusNotFound, `"code":"UCA001"`)
	if status, _ := newClient().do("GET", "/api/v3/apps", nil, nil); status != http.StatusUnauthorized {
		t.Errorf("signed out: %d", status)
	}

	expect(bob, "PATCH", path, map[string]any{"version": 1, "name": "x"}, http.StatusForbidden, `"code":"UCA003"`)
	expect(alice, "PATCH", path, map[string]any{"name": "x"}, http.StatusBadRequest, `{"in":"body","field":"version","code":"missing"`)
	changed := readJSON[appBody](t, expect(alice, "PATCH", path, map[string]any{"version": 1, "description": "経費の精算"}, http.StatusOK))
	if changed.String() != fmt.Sprintf("経費 経費の精算 owners=[%d] v2", aliceID) {
		t.Errorf("changed = %s", changed)
	}
	expect(alice, "PATCH", path, map[string]any{"version": 2, "url": "https://user@expenses.example.com"}, http.StatusBadRequest,
		`{"in":"body","field":"url","code":"invalid_format"`)
	withURL := readJSON[appBody](t, expect(alice, "POST", "/api/v3/apps", map[string]any{"name": "Wiki", "url": "https://wiki.example.com/"}, http.StatusCreated))
	if withURL.URL != "https://wiki.example.com" {
		t.Errorf("created with a URL = %+v", withURL)
	}
	if noURL := readJSON[appBody](t, expect(alice, "PATCH", "/api/v3/apps/"+withURL.ID, map[string]any{"version": 1, "url": ""}, http.StatusOK)); noURL.URL != "" {
		t.Errorf("without the URL = %+v", noURL)
	}
	var createdDetails string
	if err := pool.QueryRow(context.Background(), `SELECT details->>'name' || ' ' || (details->>'url')
		FROM audit_events WHERE action = 'apps:create' AND target_id = $1`, withURL.ID).Scan(&createdDetails); err != nil || createdDetails != "Wiki https://wiki.example.com" {
		t.Errorf("audit of the creation = %q, %v", createdDetails, err)
	}
	expect(alice, "PATCH", path, map[string]any{"version": 1, "name": "x"}, http.StatusConflict, `"code":"UCA004"`)

	owners := path + "/owners"
	expect(bob, "POST", owners, map[string]any{"account_id": bobID}, http.StatusForbidden, `"code":"UCA003"`)
	expect(alice, "POST", owners, map[string]any{"account_id": 99999}, http.StatusNotFound, `"code":"UCA005"`)
	expect(alice, "POST", owners, map[string]any{}, http.StatusBadRequest, `{"in":"body","field":"account_id","code":"missing"`)
	added := readJSON[appBody](t, expect(alice, "POST", owners, map[string]any{"account_id": bobID}, http.StatusOK))
	if fmt.Sprint(added.Owners) != fmt.Sprint([]int64{aliceID, bobID}) || added.Version != 2 {
		t.Errorf("added = %s", added)
	}
	expect(bob, "GET", path, nil, http.StatusOK)
	expect(bob, "DELETE", fmt.Sprintf("%s/%d", owners, 99999), nil, http.StatusNotFound, `"code":"UCA006"`)
	expect(bob, "DELETE", owners+"/x", nil, http.StatusNotFound, `"code":"UCA006"`)
	// A deactivated owner does not count (ADR-013). Forced: alice alone owns another app.
	admin.ok("PATCH", fmt.Sprintf("/api/users/%d/active/0?force=1", aliceID), nil, nil)
	expect(bob, "DELETE", fmt.Sprintf("%s/%d", owners, bobID), nil, http.StatusConflict, `"code":"UCA008"`)
	expect(bob, "DELETE", fmt.Sprintf("%s/%d", owners, aliceID), nil, http.StatusOK)
	expect(bob, "DELETE", fmt.Sprintf("%s/%d", owners, bobID), nil, http.StatusConflict, `"code":"UCA007"`)

	var recorded string
	if err := pool.QueryRow(context.Background(), `SELECT string_agg(action || ' ' || result, ',' ORDER BY id)
		FROM audit_events WHERE action LIKE 'apps:%' AND target_id = $1`, created.ID).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	want := "apps:create success,apps:read denied,apps:update denied,apps:update success,apps:add_owner denied," +
		"apps:add_owner success,apps:remove_owner success"
	if recorded != want {
		t.Errorf("audit = %s, want %s", recorded, want)
	}
}
