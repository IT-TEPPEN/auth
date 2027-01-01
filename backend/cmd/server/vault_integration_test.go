//go:build integration

package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/IT-TEPPEN/auth/internal/platform/logging"
)

// Secret items are served only while SECRETS_ENABLED is on.
func TestSecretItemsAreBehindTheSecretsSwitch(t *testing.T) {
	_, newClient, expect := startApp(t)
	user, _ := signedUp(newClient, "user@example.com", "A001")
	expect(user, "GET", "/api/v3/secrets", nil, nil, http.StatusNotFound, "UCM002")
	expect(user, "GET", "/api/v3/secret-kinds", nil, nil, http.StatusNotFound, "UCM002")
	if status, body := user.do("GET", "/api/v3/openapi.json", nil, nil); status != http.StatusOK || containsPath(body, "/secrets") || containsPath(body, "/secret-kinds") {
		t.Errorf("openapi.json = %d %s", status, body)
	}
	expect(user, "GET", "/api/v3/apis", nil, nil, http.StatusOK, "api-selfauth")
	if _, body := user.do("GET", "/api/v3/apis", nil, nil); strings.Contains(string(body), "api-secrets") {
		t.Errorf("the secrets service's API is registered: %s", body)
	}
}

// With SECRETS_ENABLED, the server registers the secrets service's API, which tokens for taking
// out secrets name (ADR-016 §8).
func TestTheSecretsSwitchRegistersTheSecretsServicesAPI(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	_, newClient, expect := startApp(t)
	user, _ := signedUp(newClient, "user@example.com", "A001")
	expect(user, "GET", "/api/v3/apis", nil, nil, http.StatusOK, `"identifier":"https://auth.example/apis/api-secrets"`)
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

// The kinds say which fields a db:postgres item has; it has them when it is registered and when its
// secret is replaced, and comes back as a db:postgres item.
func TestPostgresItemsKeepTheirFields(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	_, newClient, expect := startApp(t)
	manager, _ := signedUp(newClient, "manager@example.com", "A001")

	var group, item struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/groups", map[string]any{"name": "決済チーム"}, nil), &group)
	expect(manager, "GET", "/api/v3/secret-kinds", nil, nil, http.StatusOK,
		`{"format":"text","initial":"verify-full","label":"sslmode","multiple":false,"name":"sslmode","options":["disable","allow","prefer","require","verify-ca","verify-full"],"required":true}`)
	attributes := map[string]string{"host": "db.internal", "port": "5432", "database": "app", "username": "app", "sslmode": "verify-full"}
	postgres := map[string]any{
		"group_id": group.ID, "kind": "db:postgres", "name": "本番 DB", "usage": "system",
		"attributes": attributes, "secrets": map[string]string{"password": "first-password-0001"},
	}
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/secrets", postgres, nil), &item)
	path := "/api/v3/secrets/" + item.ID
	expect(manager, "GET", path, nil, nil, http.StatusOK, `"kind":"db:postgres"`)

	attributes["port"] = "65536"
	postgres["name"], postgres["secrets"] = "別の DB", map[string]string{"token": "x"}
	expect(manager, "POST", "/api/v3/secrets", postgres, nil, http.StatusBadRequest, `"field":"attributes.port","code":"invalid_format"`)
	expect(manager, "POST", "/api/v3/secrets", postgres, nil, http.StatusBadRequest, `"field":"secrets.password","code":"too_short"`)
	expect(manager, "POST", path+"/versions", map[string]any{"secrets": map[string]string{"token": "x"}}, nil,
		http.StatusBadRequest, `"field":"secrets.token","code":"not_one_of"`)
	expect(manager, "POST", path+"/versions", map[string]any{"secrets": map[string]string{"password": "second-password-0002"}}, nil,
		http.StatusOK, `"version":2`)

	expect(manager, "GET", "/api/v3/secret-kinds", nil, nil, http.StatusOK, `"label":"PostgreSQL","rotatable":true`)
	attributes["host"], attributes["port"], postgres["secrets"] = "127.0.0.1", "1", map[string]string{"password": "x"}
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/secrets", postgres, nil), &item)
	expect(manager, "POST", "/api/v3/secrets/"+item.ID+"/rotate", nil, nil, http.StatusConflict, "USE021")
	interval := "/api/v3/secrets/" + item.ID + "/rotation-interval"
	expect(manager, "PUT", interval, map[string]any{"days": 31}, nil, http.StatusBadRequest, `"field":"days","code":"not_one_of"`)
	expect(manager, "PUT", interval, map[string]any{"days": 90}, nil, http.StatusOK, `"rotation_interval_days":90`)
	expect(manager, "PUT", interval, map[string]any{"days": nil}, nil, http.StatusOK, `"next_rotation_at":null`)
	expect(signedInAdmin(newClient), "GET", "/api/v3/audit-events?action=secrets:rotate", nil, nil, http.StatusOK, `"downstream":"127.0.0.1:1"`)
}

// A GitLab token's scopes are kept in GitLab's order, and its project path may be left out.
func TestGitLabTokensKeepTheirScopes(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	_, newClient, expect := startApp(t)
	manager, _ := signedUp(newClient, "manager@example.com", "A001")

	var group struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/groups", map[string]any{"name": "決済チーム"}, nil), &group)
	expect(manager, "GET", "/api/v3/secret-kinds", nil, nil, http.StatusOK, `"name":"project_path","options":null,"required":false}`)
	token := map[string]any{
		"group_id": group.ID, "kind": "gitlab:project_token", "name": "CI のトークン", "usage": "system",
		"attributes": map[string]string{"url": "http://gitlab.internal", "project_id": "1234", "scopes": "self_rotate, read_repository", "role": "Developer"},
		"secrets":    map[string]string{"token": "glpat-first-0001"},
	}
	expect(manager, "POST", "/api/v3/secrets", token, nil, http.StatusCreated, `"scopes":"read_repository,self_rotate"`)
	token["name"], token["attributes"] = "別のトークン", map[string]string{"url": "gitlab.internal", "project_id": "1234", "scopes": "api,api", "role": "Developer"}
	expect(manager, "POST", "/api/v3/secrets", token, nil, http.StatusBadRequest, `"field":"attributes.scopes","code":"duplicate"`)
	expect(manager, "POST", "/api/v3/secrets", token, nil, http.StatusBadRequest, `"field":"attributes.url","code":"invalid_format"`)
}

// An SSH item keeps its host key without the comment; its private key must open with its passphrase.
func TestSSHItemsHaveKeysThatOpen(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	_, newClient, expect := startApp(t)
	manager, _ := signedUp(newClient, "manager@example.com", "A001")

	var group, item struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/groups", map[string]any{"name": "決済チーム"}, nil), &group)
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sshPub, _ := ssh.NewPublicKey(pub)
	hostKey := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sshPub)))
	block, err := ssh.MarshalPrivateKeyWithPassphrase(priv, "", []byte("open sesame"))
	if err != nil {
		t.Fatal(err)
	}
	privateKey := string(pem.EncodeToMemory(block))

	sshItem := map[string]any{
		"group_id": group.ID, "kind": "ssh:private_key", "name": "db1 への SSH", "usage": "mediated",
		"attributes": map[string]string{"host": "db1.internal", "port": "22", "username": "deploy", "host_key": hostKey + " root@db1"},
		"secrets":    map[string]string{"private_key": privateKey},
	}
	expect(manager, "POST", "/api/v3/secrets", sshItem, nil, http.StatusBadRequest, `"field":"secrets.passphrase","code":"too_short"`)
	sshItem["secrets"] = map[string]string{"private_key": privateKey, "passphrase": "wrong"}
	expect(manager, "POST", "/api/v3/secrets", sshItem, nil, http.StatusBadRequest, `"field":"secrets.passphrase","code":"invalid_format"`)
	sshItem["secrets"] = map[string]string{"private_key": privateKey, "passphrase": "open sesame"}
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/secrets", sshItem, nil), &item)
	expect(manager, "GET", "/api/v3/secrets/"+item.ID, nil, nil, http.StatusOK, `"host_key":"`+hostKey+`"`)

	expect(manager, "POST", "/api/v3/secrets/"+item.ID+"/versions", map[string]any{"secrets": map[string]string{"private_key": hostKey}}, nil,
		http.StatusBadRequest, `"field":"secrets.private_key","code":"invalid_format"`)
}

// Each answer tells whether the item's secret is expiring: within 30 days, for now.
func TestItemsTellWhetherTheyAreExpiring(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	_, newClient, expect := startApp(t)
	manager, _ := signedUp(newClient, "manager@example.com", "A001")

	var group, item struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/groups", map[string]any{"name": "決済チーム"}, nil), &group)
	soon := time.Now().Add(10 * 24 * time.Hour).UTC().Format(time.RFC3339)
	_ = json.Unmarshal(manager.ok("POST", "/api/v3/secrets", map[string]any{
		"group_id": group.ID, "kind": "generic", "name": "API キー", "usage": "system", "secrets": map[string]string{"token": "x"}, "expires_at": soon,
	}, nil), &item)
	path := "/api/v3/secrets/" + item.ID
	expect(manager, "GET", path, nil, nil, http.StatusOK, `"expiry":"expiring"`)
	expect(manager, "GET", "/api/v3/secrets", nil, nil, http.StatusOK, `"expiry":"expiring"`)
	later := time.Now().Add(90 * 24 * time.Hour).UTC().Format(time.RFC3339)
	expect(manager, "POST", path+"/versions", map[string]any{"secrets": map[string]string{"token": "y"}, "expires_at": later}, nil, http.StatusOK, `"expiry":"valid"`)
	expect(manager, "POST", path+"/versions", map[string]any{"secrets": map[string]string{"token": "z"}}, nil, http.StatusOK, `"expiry":"none"`)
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

// A manager shares an item with another group, whose members then see it; the other group's manager
// declines it, and a group with an item shared is not deleted (ADR-016 §7).
func TestSharingSecretItemsWithAnotherGroup(t *testing.T) {
	t.Setenv("SECRETS_ENABLED", "true")
	t.Setenv("LOCAL_KMS_KEY", testLocalKey)
	pool, newClient, expect := startApp(t)
	owner, _ := signedUp(newClient, "owner@example.com", "A001")
	other, _ := signedUp(newClient, "other@example.com", "A002")

	var groupA, groupB, item struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(owner.ok("POST", "/api/v3/groups", map[string]any{"name": "運用チーム"}, nil), &groupA)
	_ = json.Unmarshal(other.ok("POST", "/api/v3/groups", map[string]any{"name": "決済チーム"}, nil), &groupB)
	_ = json.Unmarshal(owner.ok("POST", "/api/v3/secrets", map[string]any{
		"group_id": groupA.ID, "kind": "generic", "name": "監視の API キー", "usage": "system", "secrets": map[string]string{"token": "shared-token-0001"},
	}, nil), &item)
	path := "/api/v3/secrets/" + item.ID
	share := path + "/shares/" + groupB.ID

	expect(other, "PUT", share, map[string]any{}, nil, http.StatusForbidden, "USE012")
	expect(owner, "PUT", path+"/shares/group-none0001", map[string]any{}, nil, http.StatusNotFound, "USE003")
	expect(owner, "PUT", path+"/shares/"+groupA.ID, map[string]any{}, nil, http.StatusUnprocessableEntity, "USE010")
	expect(owner, "PUT", share, map[string]any{"expires_at": "2000-01-01T00:00:00Z"}, nil, http.StatusUnprocessableEntity, "USE011")
	expect(owner, "PUT", share, map[string]any{"expires_at": "2099-01-01T00:00:00Z"}, nil, http.StatusOK,
		`"shares":[{"created_at":`)
	expect(other, "GET", "/api/v3/secrets?group_id="+groupB.ID, nil, nil, http.StatusOK, item.ID)
	expect(other, "GET", path, nil, nil, http.StatusOK, `"expires_at":"2099-01-01T00:00:00Z","group_id":"`+groupB.ID+`"`)
	expect(other, "DELETE", "/api/v3/groups/"+groupB.ID, nil, nil, http.StatusConflict, "UGR015")

	expect(other, "DELETE", share, nil, nil, http.StatusOK, `"shares":[]`)
	expect(owner, "DELETE", share, nil, nil, http.StatusNotFound, "USE013")
	expect(other, "GET", path, nil, nil, http.StatusForbidden, "USE002")
	expect(other, "DELETE", "/api/v3/groups/"+groupB.ID, nil, nil, http.StatusNoContent, "")

	var recorded []string
	rows, err := pool.Query(context.Background(), `SELECT action || ' ' || result FROM audit_events
		WHERE action IN ('secrets:share', 'secrets:unshare') ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			t.Fatal(err)
		}
		recorded = append(recorded, r)
	}
	if got, want := strings.Join(recorded, ", "), "secrets:share denied, secrets:share success, secrets:unshare success"; got != want {
		t.Errorf("audit = %s, want %s", got, want)
	}
}
