//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/logging"
)

// Secret items are served only while SECRETS_ENABLED is on.
func TestSecretItemsAreBehindTheSecretsSwitch(t *testing.T) {
	_, newClient, expect := startApp(t)
	user, _ := signedUp(newClient, "user@example.com", "A001")
	expect(user, "GET", "/api/v3/secrets", nil, nil, http.StatusNotFound, "UCM002")
	if status, body := user.do("GET", "/api/v3/openapi.json", nil, nil); status != http.StatusOK || containsPath(body, "/secrets") {
		t.Errorf("openapi.json = %d %s", status, body)
	}
}

// A member registers an item in their group; only the group's people and administrators see it,
// and its secret appears in no answer, log or audit record (ADR-016 §4, §6).
func TestMembersRegisterSecretItems(t *testing.T) {
	var logs bytes.Buffer
	saved := slog.Default()
	slog.SetDefault(logging.New(&logs, logging.JSON))
	t.Cleanup(func() { slog.SetDefault(saved) })
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	pool, newClient, expect := startApp(t)
	admin := signedInAdmin(newClient)
	manager, _ := signedUp(newClient, "manager@example.com", "A001")
	member, memberID := signedUp(newClient, "member@example.com", "A002")
	outsider, _ := signedUp(newClient, "outsider@example.com", "A003")

	var group struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/groups", map[string]any{"name": "決済チーム"}, nil), &group)
	manager.ok("POST", "/api/v3/groups/"+group.ID+"/members", map[string]any{"account_id": memberID}, nil)

	const secretValue = "glpat-do-not-show-this-0001"
	item := map[string]any{
		"group_id": group.ID, "kind": "generic", "name": "GitLab のトークン", "tags": []string{"gitlab"},
		"usage": "system", "attributes": map[string]string{"host": "gitlab.example.com"},
		"secrets": map[string]string{"token": secretValue}, "expires_at": "2099-01-01T00:00:00+09:00",
	}
	status, created := member.do("POST", "/api/v3/secrets", item, nil)
	if status != http.StatusCreated {
		t.Fatalf("register = %d %s", status, created)
	}
	var registered struct {
		ID        string `json:"id"`
		ExpiresAt string `json:"expires_at"`
		Version   int    `json:"version"`
		Status    string `json:"status"`
	}
	_ = json.Unmarshal(created, &registered)
	if registered.ExpiresAt != "2098-12-31T15:00:00Z" || registered.Version != 1 || registered.Status != "active" {
		t.Errorf("registered %s", created)
	}
	itemPath := "/api/v3/secrets/" + registered.ID

	// The same name again; a group the person is not in; a group that does not exist; wrong input.
	expect(manager, "POST", "/api/v3/secrets", item, nil, http.StatusConflict, "USE005")
	expect(outsider, "POST", "/api/v3/secrets", item, nil, http.StatusForbidden, "USE004")
	missing := map[string]any{"group_id": "group-none0001", "kind": "generic", "name": "a", "usage": "system", "secrets": map[string]string{"token": "x"}}
	expect(member, "POST", "/api/v3/secrets", missing, nil, http.StatusNotFound, "USE003")
	expect(member, "POST", "/api/v3/secrets", map[string]any{"group_id": group.ID, "kind": "ssh", "name": "", "usage": "all", "secrets": map[string]string{}},
		nil, http.StatusBadRequest, `"field":"kind","code":"not_one_of"`)
	expired := map[string]any{"group_id": group.ID, "kind": "generic", "name": "古い", "usage": "system", "secrets": map[string]string{"token": "x"}, "expires_at": "2000-01-01T00:00:00Z"}
	expect(member, "POST", "/api/v3/secrets", expired, nil, http.StatusUnprocessableEntity, "USE006")

	// The group's people and administrators see the item; others do not.
	for _, c := range []*client{member, manager, admin} {
		expect(c, "GET", itemPath, nil, nil, http.StatusOK, `"attributes":{"host":"gitlab.example.com"}`)
		expect(c, "GET", "/api/v3/secrets", nil, nil, http.StatusOK, registered.ID)
		expect(c, "GET", "/api/v3/secrets?group_id="+group.ID, nil, nil, http.StatusOK, registered.ID)
	}
	expect(outsider, "GET", itemPath, nil, nil, http.StatusForbidden, "USE002")
	expect(outsider, "GET", "/api/v3/secrets", nil, nil, http.StatusOK, `{"items":[]}`)
	expect(outsider, "GET", "/api/v3/secrets?group_id="+group.ID, nil, nil, http.StatusOK, `{"items":[]}`)
	expect(member, "GET", "/api/v3/secrets/secret-none0001", nil, nil, http.StatusNotFound, "USE001")

	// The secret is nowhere but sealed in its row.
	for _, c := range []*client{member, manager, admin} {
		for _, path := range []string{itemPath, "/api/v3/secrets"} {
			if _, body := c.do("GET", path, nil, nil); strings.Contains(string(body), secretValue) || strings.Contains(string(body), `"token"`) {
				t.Errorf("%s shows the secret: %s", path, body)
			}
		}
	}
	if strings.Contains(string(created), secretValue) || strings.Contains(logs.String(), secretValue) {
		t.Error("the secret is in an answer or the log")
	}
	var recorded []string
	rows, err := pool.Query(context.Background(), `SELECT action || ' ' || result || ' ' || target_type || ' ' || coalesce(details::text, '') FROM audit_events
		WHERE action LIKE 'secrets:%' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(r, secretValue) {
			t.Errorf("the secret is in the audit log: %s", r)
		}
		recorded = append(recorded, strings.SplitN(r, " {", 2)[0])
	}
	if got, want := strings.Join(recorded, ", "), "secrets:create success secrets, secrets:create denied groups, secrets:read denied secrets"; got != want {
		t.Errorf("audit = %s, want %s", got, want)
	}
}

// Through the API: a member replaces the secret, a manager changes, suspends, resumes and deletes
// the item; no answer shows a secret.
func TestManagingSecretItems(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	_, newClient, expect := startApp(t)
	manager, _ := signedUp(newClient, "manager@example.com", "A001")
	member, memberID := signedUp(newClient, "member@example.com", "A002")

	var group, item struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/groups", map[string]any{"name": "決済チーム"}, nil), &group)
	manager.ok("POST", "/api/v3/groups/"+group.ID+"/members", map[string]any{"account_id": memberID}, nil)
	_ = json.Unmarshal(member.ok("POST", "/api/v3/secrets", map[string]any{
		"group_id": group.ID, "kind": "generic", "name": "DB", "usage": "system", "secrets": map[string]string{"password": "first-password-0001"},
	}, nil), &item)
	path := "/api/v3/secrets/" + item.ID

	const second = "second-password-0002"
	status, body := member.do("POST", path+"/versions", map[string]any{"secrets": map[string]string{"password": second}, "expires_at": "2099-01-01T00:00:00Z"}, nil)
	if status != http.StatusOK || !strings.Contains(string(body), `"version":2`) || strings.Contains(string(body), second) {
		t.Errorf("replace = %d %s", status, body)
	}
	expect(member, "POST", path+"/versions", map[string]any{}, nil, http.StatusBadRequest, `"field":"secrets","code":"too_short"`)
	expect(member, "PATCH", path, map[string]any{"usage": "shown"}, nil, http.StatusForbidden, "USE009")
	expect(member, "POST", path+"/suspend", nil, nil, http.StatusForbidden, "USE009")
	expect(member, "DELETE", path, nil, nil, http.StatusForbidden, "USE009")

	expect(manager, "PATCH", path, map[string]any{"usage": "every"}, nil, http.StatusBadRequest, `"field":"usage","code":"not_one_of"`)
	expect(manager, "PATCH", path, map[string]any{"usage": "shown"}, nil, http.StatusOK, `"usage":"shown"`)
	expect(manager, "POST", path+"/suspend", nil, nil, http.StatusOK, `"status":"suspended"`)
	expect(manager, "POST", path+"/resume", nil, nil, http.StatusOK, `"status":"active"`)
	expect(manager, "DELETE", path, nil, nil, http.StatusNoContent, "")
	expect(manager, "GET", path, nil, nil, http.StatusNotFound, "USE001")
	expect(member, "POST", path+"/versions", map[string]any{"secrets": map[string]string{"password": "x"}}, nil, http.StatusNotFound, "USE001")
}

// Forcing out a group's only manager suspends its items, in the same request; a group that owns items
// is not deleted (ADR-016 §4).
func TestGroupsLeftWithoutAManagerKeepTheirItemsSuspended(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	_, newClient, expect := startApp(t)
	admin := signedInAdmin(newClient)
	manager, managerID := signedUp(newClient, "manager@example.com", "A001")

	var group, item struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/groups", map[string]any{"name": "決済チーム"}, nil), &group)
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/secrets", map[string]any{
		"group_id": group.ID, "kind": "generic", "name": "DB", "usage": "system", "secrets": map[string]string{"password": "a-password-0001"},
	}, nil), &item)
	expect(manager, "DELETE", "/api/v3/groups/"+group.ID, nil, nil, http.StatusConflict, "UGR015")

	userPath := fmt.Sprintf("/api/users/%d", managerID)
	expect(admin, "PATCH", userPath+"/active/0", nil, nil, http.StatusConflict, "UAU024")
	expect(admin, "GET", "/api/v3/secrets/"+item.ID, nil, nil, http.StatusOK, `"status":"active"`)
	admin.ok("PATCH", userPath+"/active/0?force=1", nil, nil)
	expect(admin, "GET", "/api/v3/secrets/"+item.ID, nil, nil, http.StatusOK, `"status":"suspended"`)

	// An administrator resumes the item once the group has a manager again, and can delete the group
	// after its items.
	admin.ok("PATCH", userPath+"/active/1", nil, nil)
	expect(admin, "POST", "/api/v3/secrets/"+item.ID+"/resume", nil, nil, http.StatusOK, `"status":"active"`)
	admin.ok("DELETE", "/api/v3/secrets/"+item.ID, nil, nil)
	expect(admin, "DELETE", "/api/v3/groups/"+group.ID, nil, nil, http.StatusNoContent, "")
}
