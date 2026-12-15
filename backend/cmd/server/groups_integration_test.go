//go:build integration

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// Groups are served only while SECRETS_ENABLED is on.
func TestGroupsAreBehindTheSecretsSwitch(t *testing.T) {
	_, newClient, expect := startApp(t)
	user, _ := signedUp(newClient, "user@example.com", "A001")
	expect(user, "POST", "/api/v3/groups", map[string]any{"name": "決済チーム"}, nil, http.StatusNotFound, "")
	if status, body := user.do("GET", "/api/v3/openapi.json", nil, nil); status != http.StatusOK || containsPath(body, "/groups") {
		t.Errorf("openapi.json = %d %s", status, body)
	}
}

func containsPath(document []byte, path string) bool {
	var doc struct {
		Paths map[string]json.RawMessage `json:"paths"`
	}
	_ = json.Unmarshal(document, &doc)
	_, ok := doc.Paths[path]
	return ok
}

// A system user goes into a group of someone who manages both, through the systemuser context
// (ADR-022 §4), and into one group at most.
func TestSystemUsersJoinAGroup(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	_, newClient, expect := startApp(t)
	user, _ := signedUp(newClient, "user@example.com", "A001")
	colleague, colleagueID := signedUp(newClient, "colleague@example.com", "A002")

	var group, another, systemUser struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(user.ok("POST", "/api/v3/groups", map[string]any{"name": "決済チーム"}, nil), &group)
	_ = json.Unmarshal(user.ok("POST", "/api/v3/groups", map[string]any{"name": "在庫チーム"}, nil), &another)
	_ = json.Unmarshal(colleague.ok("POST", "/api/v2/system-users", map[string]any{"username": "payments"}, nil), &systemUser)
	groupPath := "/api/v3/groups/" + group.ID
	join := map[string]any{"system_user_id": systemUser.ID}

	// The group's manager does not manage the system user; its manager does not manage the group.
	expect(user, "POST", groupPath+"/system-users", join, nil, http.StatusForbidden, "UGR011")
	expect(colleague, "POST", groupPath+"/system-users", join, nil, http.StatusForbidden, "UGR003")
	expect(user, "POST", groupPath+"/managers", map[string]any{"account_id": colleagueID}, nil, http.StatusOK, `"managers":[`)
	expect(colleague, "POST", groupPath+"/system-users", join, nil, http.StatusOK, `"system_users":["`+systemUser.ID+`"]`)
	expect(user, "POST", groupPath+"/system-users", map[string]any{"system_user_id": "sysuser-none0001"}, nil, http.StatusNotFound, "UGR012")

	// One group at most.
	anotherPath := "/api/v3/groups/" + another.ID
	user.ok("POST", anotherPath+"/managers", map[string]any{"account_id": colleagueID}, nil)
	expect(colleague, "POST", anotherPath+"/system-users", join, nil, http.StatusConflict, "UGR013")
	expect(user, "DELETE", groupPath+"/system-users/"+systemUser.ID, nil, nil, http.StatusOK, `"system_users":[]`)
	expect(colleague, "POST", anotherPath+"/system-users", join, nil, http.StatusOK, `"system_users":["`+systemUser.ID+`"]`)

	// A deleted system user cannot join.
	var gone struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(colleague.ok("POST", "/api/v2/system-users", map[string]any{"username": "gone"}, nil), &gone)
	colleague.ok("DELETE", "/api/v2/system-users/"+gone.ID, nil, nil)
	expect(colleague, "POST", groupPath+"/system-users", map[string]any{"system_user_id": gone.ID}, nil, http.StatusNotFound, "UGR012")
	expect(user, "GET", "/api/v3/openapi.json", nil, nil, http.StatusOK, fmt.Sprintf("%q", "/groups/{id}/system-users"))
}
