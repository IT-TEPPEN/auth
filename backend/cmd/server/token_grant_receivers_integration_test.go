//go:build integration

package main

import (
	"net/http"
	"strings"
	"testing"
)

type receiverBody struct {
	Receiver *struct {
		Types      []string `json:"authorization_details_types"`
		ApprovedBy int64    `json:"approved_by"`
	} `json:"token_grant_receiver"`
}

// An administrator approves an app's API as a receiver of token grants (ADR-010 §1.3), and its owner
// cannot.
func TestAdministratorsApproveReceivers(t *testing.T) {
	t.Setenv("TOKEN_GRANTS_ENABLED", "true")
	newClient := startServer(t, signingKeysDB(t), testLocalKey)
	admin := signedInAdmin(newClient)
	owner, _ := signedUp(newClient, "owner@example.com", "A001")
	app := readJSON[struct{ ID string }](t, owner.ok("POST", "/api/v3/apps", map[string]any{"name": "gitlab-mcp"}, nil))
	api := readJSON[apiBody](t, owner.ok("POST", "/api/v3/apis", map[string]any{"app_id": app.ID, "name": "gitlab-mcp"}, nil))
	path := "/api/v3/apis/" + api.ID
	types := map[string]any{"authorization_details_types": []string{"gitlab_mcp"}}

	for name, tc := range map[string]struct {
		as     *client
		method string
		path   string
		body   any
		status int
		want   string
	}{
		"the owner approves":     {owner, "PUT", path, types, http.StatusForbidden, "UAP010"},
		"the owner withdraws":    {owner, "DELETE", path, nil, http.StatusForbidden, "UAP010"},
		"signed out":             {newClient(), "PUT", path, types, http.StatusUnauthorized, ""},
		"no types":               {admin, "PUT", path, map[string]any{}, http.StatusBadRequest, "authorization_details_types"},
		"a wrong type":           {admin, "PUT", path, map[string]any{"authorization_details_types": []string{"GitLab"}}, http.StatusBadRequest, "authorization_details_types.0"},
		"unknown":                {admin, "PUT", "/api/v3/apis/api-unknown1", types, http.StatusNotFound, "UAP001"},
		"the auth app's own API": {admin, "PUT", "/api/v3/apis/api-selfauth", types, http.StatusConflict, "UAP007"},
	} {
		if status, body := tc.as.do(tc.method, tc.path+"/token-grant-receiver", tc.body, nil); status != tc.status || !strings.Contains(string(body), tc.want) {
			t.Errorf("%s = %d %s", name, status, body)
		}
	}

	read := func() receiverBody {
		t.Helper()
		return readJSON[receiverBody](t, owner.ok("GET", path, nil, nil))
	}
	if got := read(); got.Receiver != nil {
		t.Errorf("before = %+v", got.Receiver)
	}
	answer := readJSON[receiverBody](t, admin.ok("PUT", path+"/token-grant-receiver", types, nil))
	for _, got := range []receiverBody{answer, read()} {
		if got.Receiver == nil || strings.Join(got.Receiver.Types, ",") != "gitlab_mcp" || got.Receiver.ApprovedBy == 0 {
			t.Errorf("approved = %+v", got.Receiver)
		}
	}
	admin.ok("DELETE", path+"/token-grant-receiver", nil, nil)
	if got := read(); got.Receiver != nil {
		t.Errorf("withdrawn = %+v", got.Receiver)
	}
}

// With TOKEN_GRANTS_ENABLED off, nothing of the token grants is served, not even in the APIs' answers.
func TestReceiversAreNotServedWhileSwitchedOff(t *testing.T) {
	newClient := startServer(t, signingKeysDB(t), testLocalKey)
	admin := signedInAdmin(newClient)
	app := readJSON[struct{ ID string }](t, admin.ok("POST", "/api/v3/apps", map[string]any{"name": "gitlab-mcp"}, nil))
	made := admin.ok("POST", "/api/v3/apis", map[string]any{"app_id": app.ID, "name": "gitlab-mcp"}, nil)
	if strings.Contains(string(made), "token_grant") {
		t.Errorf("api = %s", made)
	}
	status, body := admin.do("PUT", "/api/v3/apis/"+readJSON[apiBody](t, made).ID+"/token-grant-receiver",
		map[string]any{"authorization_details_types": []string{"gitlab_mcp"}}, nil)
	if status != http.StatusNotFound || !strings.Contains(string(body), "UCM002") {
		t.Errorf("approve = %d %s", status, body)
	}
}
