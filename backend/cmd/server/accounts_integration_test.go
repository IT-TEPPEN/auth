//go:build integration

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// The member list of /api/users leaves the startup admin out; the organization's detail lists it,
// through the account use cases wired into the organization context.
func TestOrganizationMembersAndTheStartupAdmin(t *testing.T) {
	pool, newClient, expect := startApp(t)
	admin := newClient()
	admin.ok("POST", "/api/auth/sign-in", map[string]any{"email": "admin@example.com", "password": "admin-password"}, nil)
	var adminID int64
	if err := pool.QueryRow(context.Background(), `SELECT id FROM users WHERE email = 'admin@example.com'`).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	var org struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(admin.ok("POST", "/api/organizations", map[string]any{"name": "総務課"}, nil), &org)
	membersPath := fmt.Sprintf("/api/organizations/%d/members", org.ID)
	expect(admin, "POST", membersPath, map[string]any{"user_id": adminID}, nil, http.StatusCreated, `"employee_num":"admin"`)

	expect(admin, "GET", membersPath, nil, nil, http.StatusOK, "[]")
	if _, body := admin.do("GET", fmt.Sprintf("/api/organizations/%d", org.ID), nil, nil); !strings.Contains(string(body), `"employee_num":"admin"`) {
		t.Errorf("organization detail = %s, want the admin among the members", body)
	}
}
