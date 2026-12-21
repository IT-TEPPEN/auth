//go:build integration

package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"testing"
)

type systemUserBody struct {
	ID  string `json:"id"`
	App struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"app"`
	Name      string  `json:"name"`
	CreatedBy int64   `json:"created_by"`
	Managers  []int64 `json:"managers"`
	Active    bool    `json:"is_active"`
	Version   int64   `json:"version"`
	DeletedAt *string `json:"deleted_at"`
}

// approvedApp makes an app that owner owns and has the startup admin approve it (ADR-026 §8).
func approvedApp(t *testing.T, newClient func() *client, owner *client, name string) string {
	t.Helper()
	app := readJSON[appBody](t, owner.ok("POST", "/api/v3/apps", map[string]any{"name": name}, nil)).ID
	status, _, body := newClient().form("/oauth2/device_authorization", url.Values{
		"client_id": {app}, "client_assertion": {newAppKey(t).assertion(app)},
		"client_assertion_type": {"urn:ietf:params:oauth:client-assertion-type:jwt-bearer"},
	})
	if status != http.StatusOK {
		t.Fatalf("register = %d %s", status, body)
	}
	signedInAdmin(newClient).ok("POST", "/api/v3/app-registrations/"+readJSON[deviceAuthorization](t, body).UserCode+"/approve", nil, nil)
	return app
}

// systemUserOf makes a system user of app as owner, one of the app's owners.
func systemUserOf(t *testing.T, owner *client, app, name string) string {
	t.Helper()
	return readJSON[systemUserBody](t, owner.ok("POST", "/api/v3/system-users", map[string]any{"app_id": app, "name": name}, nil)).ID
}

// An owner of an approved app makes its system users; their managers change them, based on the
// version they read (ADR-026, ADR-013).
func TestOwnersMakeSystemUsersOfTheirApps(t *testing.T) {
	ctx := context.Background()
	pool, newClient, expect := startApp(t)
	owner, ownerID := signedUp(newClient, "owner@example.com", "A001")
	colleague, colleagueID := signedUp(newClient, "colleague@example.com", "A002")
	app := approvedApp(t, newClient, owner, "経費")
	pending := readJSON[appBody](t, owner.ok("POST", "/api/v3/apps", map[string]any{"name": "在庫"}, nil)).ID

	create := func(c *client, body map[string]any, status int, contains string) {
		t.Helper()
		expect(c, "POST", "/api/v3/system-users", body, nil, status, contains)
	}
	create(colleague, map[string]any{"app_id": app, "name": "batch"}, http.StatusForbidden, "USY003")
	create(owner, map[string]any{"app_id": pending, "name": "batch"}, http.StatusConflict, "USY004")
	create(owner, map[string]any{"app_id": "app-unknown1", "name": "batch"}, http.StatusNotFound, "USY002")
	create(owner, map[string]any{"app_id": app}, http.StatusBadRequest, `"field":"name"`)

	status, header, out := owner.send("POST", "/api/v3/system-users", map[string]any{"app_id": app, "name": "batch"}, nil)
	created := readJSON[systemUserBody](t, out)
	if status != http.StatusCreated || header.Get("Location") != "/api/v3/system-users/"+created.ID ||
		created.App.ID != app || created.App.Name != "経費" || created.Name != "batch" || created.CreatedBy != ownerID || !created.Active || created.Version != 1 ||
		fmt.Sprint(created.Managers) != fmt.Sprint([]int64{ownerID}) {
		t.Fatalf("create = %d %v %s", status, header.Get("Location"), out)
	}
	create(owner, map[string]any{"app_id": app, "name": "batch"}, http.StatusConflict, "USY005")
	path := "/api/v3/system-users/" + created.ID

	list := readJSON[struct{ Items []systemUserBody }](t, colleague.ok("GET", "/api/v3/system-users?app_id="+app, nil, nil))
	// colleague may not read the app, so the list names it
	if len(list.Items) != 1 || list.Items[0].ID != created.ID || list.Items[0].App.Name != "経費" {
		t.Errorf("list = %+v", list.Items)
	}
	expect(colleague, "GET", "/api/v3/system-users?app_id="+pending, nil, nil, http.StatusOK, `{"items":[]}`)

	// Only managers change it; a change is based on the version read.
	expect(colleague, "PATCH", path, map[string]any{"version": 1, "name": "x"}, nil, http.StatusForbidden, "USY006")
	expect(owner, "PATCH", path, map[string]any{"name": "x"}, nil, http.StatusBadRequest, `"field":"version"`)
	changed := readJSON[systemUserBody](t, owner.ok("PATCH", path, map[string]any{"version": 1, "name": "nightly", "is_active": false}, nil))
	if changed.Name != "nightly" || changed.Active || changed.Version != 2 {
		t.Errorf("changed = %+v", changed)
	}
	expect(owner, "PATCH", path, map[string]any{"version": 1, "is_active": true}, nil, http.StatusConflict, "USY008")

	expect(colleague, "POST", path+"/managers", map[string]any{"account_id": colleagueID}, nil, http.StatusForbidden, "USY006")
	expect(owner, "POST", path+"/managers", map[string]any{"account_id": 999}, nil, http.StatusNotFound, "USY009")
	owner.ok("POST", path+"/managers", map[string]any{"account_id": colleagueID}, nil)
	colleague.ok("PATCH", path, map[string]any{"version": 2, "is_active": true}, nil)
	expect(colleague, "DELETE", fmt.Sprintf("%s/managers/%d", path, ownerID), nil, nil, http.StatusOK, fmt.Sprintf(`"managers":[%d]`, colleagueID))
	expect(colleague, "DELETE", fmt.Sprintf("%s/managers/%d", path, colleagueID), nil, nil, http.StatusConflict, "USY011")
	expect(owner, "DELETE", path, nil, nil, http.StatusForbidden, "USY007")

	if status, body := colleague.do("DELETE", path, nil, nil); status != http.StatusNoContent || len(body) != 0 {
		t.Errorf("delete = %d %s", status, body)
	}
	if got := readJSON[systemUserBody](t, owner.ok("GET", path, nil, nil)); got.DeletedAt == nil || got.Active {
		t.Errorf("deleted = %+v", got)
	}
	expect(colleague, "PATCH", path, map[string]any{"version": 3, "name": "x"}, nil, http.StatusNotFound, "USY001")
	expect(colleague, "GET", "/api/v3/system-users?app_id="+app, nil, nil, http.StatusOK, `{"items":[]}`)
	// A deleted system user frees its name.
	systemUserOf(t, owner, app, "nightly")

	var recorded string
	if err := pool.QueryRow(ctx, `SELECT string_agg(action || ' ' || result, ',' ORDER BY id) FROM audit_events
		WHERE action LIKE 'system_users:%'`).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	want := "system_users:create denied,system_users:create success," +
		"system_users:update denied,system_users:update success,system_users:deactivate success," +
		"system_users:add_manager denied,system_users:add_manager success,system_users:reactivate success," +
		"system_users:remove_manager success,system_users:delete denied,system_users:delete success,system_users:create success"
	if recorded != want {
		t.Errorf("audit = %s\nwant %s", recorded, want)
	}
}
