//go:build integration

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// managedByTwo is a group, a system user and an app of the same two people.
type managedByTwo struct {
	group, systemUser, app string
	first, second          int64
}

// withoutAnyoneActive names what is left without an active manager or owner.
func (m managedByTwo) withoutAnyoneActive(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	var left []string
	for what, sql := range map[string]string{
		"group":       `SELECT member_id::bigint FROM group_members WHERE manager AND group_id = '` + m.group + `'`,
		"system user": `SELECT account_id FROM app_system_user_managers WHERE system_user_id = '` + m.systemUser + `'`,
		"app":         `SELECT account_id FROM app_owners WHERE app_id = '` + m.app + `'`,
	} {
		var active int
		if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM users
			WHERE deactivated_at IS NULL AND deleted_at IS NULL AND id IN (`+sql+`)`).Scan(&active); err != nil {
			t.Fatal(err)
		}
		if active == 0 {
			left = append(left, what)
		}
	}
	return left
}

// Of two changes that each take away one of the two active managers, only one passes, even at the same
// time. Several connections, unlike startApp: on one, the requests would take turns anyway.
func TestAnActiveManagerIsLeftWhateverHappensAtOnce(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, "")
	admin := signedInAdmin(newClient)

	made := 0
	newManaged := func() managedByTwo {
		made++
		owner, first := signedUp(newClient, fmt.Sprintf("first%d@example.com", made), fmt.Sprintf("A%03d", made))
		_, second := signedUp(newClient, fmt.Sprintf("second%d@example.com", made), fmt.Sprintf("B%03d", made))
		m := managedByTwo{first: first, second: second}
		var group struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(owner.ok("POST", "/api/v3/groups", map[string]any{"name": "決済"}, nil), &group)
		m.group, m.app = group.ID, approvedApp(t, newClient, owner, "決済")
		m.systemUser = systemUserOf(t, owner, m.app, "payments")
		to := map[string]any{"account_id": second}
		owner.ok("POST", "/api/v3/groups/"+m.group+"/managers", to, nil)
		owner.ok("POST", "/api/v3/system-users/"+m.systemUser+"/managers", to, nil)
		owner.ok("POST", "/api/v3/apps/"+m.app+"/owners", to, nil)
		return m
	}
	deactivate := func(id int64) [2]string { return [2]string{"PATCH", fmt.Sprintf("/api/users/%d/active/0", id)} }
	remove := func(id int64) [2]string { return [2]string{"DELETE", fmt.Sprintf("/api/users/%d", id)} }
	for _, tc := range []struct {
		name  string
		calls func(m managedByTwo) [][2]string
	}{
		{"deactivating both", func(m managedByTwo) [][2]string { return [][2]string{deactivate(m.first), deactivate(m.second)} }},
		{"deleting both", func(m managedByTwo) [][2]string { return [][2]string{remove(m.first), remove(m.second)} }},
		{"deactivating one and taking the other off", func(m managedByTwo) [][2]string {
			off := fmt.Sprint(m.second)
			return [][2]string{deactivate(m.first), {"DELETE", "/api/v3/groups/" + m.group + "/managers/" + off},
				{"DELETE", "/api/v3/system-users/" + m.systemUser + "/managers/" + off}, {"DELETE", "/api/v3/apps/" + m.app + "/owners/" + off}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for range 8 {
				m := newManaged()
				start := make(chan struct{})
				var wg sync.WaitGroup
				for _, call := range tc.calls(m) {
					wg.Go(func() {
						<-start
						if status, body := admin.do(call[0], call[1], nil, nil); status != http.StatusOK && status != http.StatusConflict {
							t.Errorf("%s %s = %d %s", call[0], call[1], status, body)
						}
					})
				}
				close(start)
				wg.Wait()
				if left := m.withoutAnyoneActive(t, pool); len(left) > 0 {
					t.Fatalf("without an active manager: %v", left)
				}
			}
		})
	}
}

// The only owner of an app is deactivated or deleted only when forced; the app stays for an
// administrator to give it an owner (ADR-026 §1).
func TestTheOnlyOwnerOfAnAppIsNamed(t *testing.T) {
	_, newClient, expect := startApp(t)
	admin := signedInAdmin(newClient)
	owner, ownerID := signedUp(newClient, "owner@example.com", "A001")
	_, nextID := signedUp(newClient, "next@example.com", "A002")
	var app struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(owner.ok("POST", "/api/v3/apps", map[string]any{"name": "経費"}, nil), &app)
	user, path := fmt.Sprintf("/api/users/%d", ownerID), "/api/v3/apps/"+app.ID
	named := `{"apps":[{"id":"` + app.ID + `","name":"経費"}],"detail":"[UAU025]`

	expect(admin, "PATCH", user+"/active/0", nil, nil, http.StatusConflict, named)
	expect(admin, "DELETE", user, nil, nil, http.StatusConflict, named)
	expect(admin, "PATCH", user+"/active/0?force=1", nil, nil, http.StatusOK, `"status":"deactivated"`)
	expect(admin, "GET", path, nil, nil, http.StatusOK, fmt.Sprintf(`"owners":[%d]`, ownerID))
	expect(admin, "DELETE", user+"?force=1", nil, nil, http.StatusOK, `"status":"deleted"`)
	expect(admin, "GET", path, nil, nil, http.StatusOK, `"owners":[]`)
	expect(admin, "GET", "/api/v3/audit-events?action=apps:remove_owner", nil, nil, http.StatusOK, app.ID)
	expect(admin, "POST", path+"/owners", map[string]any{"account_id": nextID}, nil, http.StatusOK, fmt.Sprintf(`"owners":[%d]`, nextID))
}
