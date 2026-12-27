//go:build integration

package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type grantBody struct {
	ID  string `json:"id"`
	App struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"app"`
	APIID       string  `json:"api_id"`
	Scope       string  `json:"scope"`
	Mode        string  `json:"mode"`
	Status      string  `json:"status"`
	RequestedBy int64   `json:"requested_by"`
	RequestedAt string  `json:"requested_at"`
	DecidedBy   *int64  `json:"decided_by"`
	DecidedAt   *string `json:"decided_at"`
	ApprovedBy  *string `json:"approved_by_policy"`
	InEffect    bool    `json:"in_effect"`
}

func (g grantBody) String() string {
	return fmt.Sprintf("%s(%s) %s %s %s %s", g.App.Name, g.App.ID, g.APIID, g.Scope, g.Mode, g.Status)
}

// The owners of an app ask to use the scopes of another app's API, and that app's owners decide
// through /api/v3 (ADR-026 §3). Administrators decide on the auth app's own API.
func TestOwnersAgreeOnGrantsThroughV3(t *testing.T) {
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, "")
	admin := signedInAdmin(newClient)
	signUp := func(email string) (*client, int64) {
		c := newClient()
		c.ok("POST", "/api/auth/sign-up", map[string]any{"email": email, "password": "user-password"}, nil)
		return c, accountIDOf(t, pool, email)
	}
	asking, askingID := signUp("asking@example.com")
	serving, servingID := signUp("serving@example.com")
	other, _ := signUp("other@example.com")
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
	clientApp := readJSON[appBody](t, asking.ok("POST", "/api/v3/apps", map[string]any{"name": "経費"}, nil)).ID
	serverApp := readJSON[appBody](t, serving.ok("POST", "/api/v3/apps", map[string]any{"name": "注文"}, nil)).ID
	orders := readJSON[apiBody](t, serving.ok("POST", "/api/v3/apis", map[string]any{
		"app_id": serverApp, "name": "注文", "scopes": []any{map[string]any{"name": "orders:read"}, map[string]any{"name": "orders:write"}},
	}, nil)).ID

	grants := "/api/v3/apps/" + clientApp + "/grants"
	read := map[string]any{"api_id": orders, "scope": "orders:read", "mode": "delegated"}
	expect(asking, "POST", grants, map[string]any{"scope": "orders:read", "mode": "delegated"}, http.StatusBadRequest,
		`{"in":"body","field":"api_id","code":"missing"`)
	expect(asking, "POST", grants, map[string]any{"api_id": "orders", "scope": "Orders", "mode": "both"}, http.StatusBadRequest,
		`{"in":"body","field":"api_id","code":"invalid_format","message":"API の ID ではありません。"}`,
		`{"in":"body","field":"scope","code":"invalid_format"`,
		`{"in":"body","field":"mode","code":"invalid_format","message":"delegated か system_user にしてください。"}`)
	expect(other, "POST", grants, read, http.StatusForbidden, `"code":"UAG004"`)
	expect(asking, "POST", "/api/v3/apps/app-unknown1/grants", read, http.StatusNotFound, `"code":"UCA001"`)
	expect(asking, "POST", grants, map[string]any{"api_id": "api-unknown1", "scope": "orders:read", "mode": "delegated"}, http.StatusNotFound, `"code":"UAP001"`)
	expect(asking, "POST", grants, map[string]any{"api_id": orders, "scope": "orders:delete", "mode": "delegated"}, http.StatusNotFound, `"code":"UAG002"`)
	expect(serving, "POST", "/api/v3/apps/"+serverApp+"/grants", read, http.StatusConflict, `"code":"UAG007"`)

	asked := readJSON[grantBody](t, expect(asking, "POST", grants, read, http.StatusCreated))
	if asked.String() != "経費("+clientApp+") "+orders+" orders:read delegated requested" || asked.RequestedBy != askingID ||
		asked.RequestedAt == "" || asked.DecidedBy != nil || asked.DecidedAt != nil || asked.ApprovedBy != nil || asked.InEffect {
		t.Errorf("asked = %+v", asked)
	}
	if again := readJSON[grantBody](t, expect(asking, "POST", grants, read, http.StatusOK)); again.ID != asked.ID {
		t.Errorf("again = %+v", again)
	}
	self := readJSON[grantBody](t, expect(asking, "POST", grants,
		map[string]any{"api_id": "api-selfauth", "scope": "users:read", "mode": "delegated"}, http.StatusCreated))

	sites := readJSON[grantBody](t, expect(asking, "POST", grants,
		map[string]any{"api_id": "api-selfauth", "scope": "sites:read", "mode": "delegated"}, http.StatusCreated))
	if sites.Status != "approved" || sites.DecidedBy != nil || sites.DecidedAt == nil || sites.ApprovedBy == nil || *sites.ApprovedBy != "on_request" || !sites.InEffect {
		t.Errorf("sites:read = %+v", sites)
	}
	asking.ok("DELETE", "/api/v3/grants/"+sites.ID, nil, nil)
	expect(other, "GET", grants, nil, http.StatusForbidden, `"code":"UAG003"`)
	expect(asking, "GET", "/api/v3/apis/"+orders+"/grants", nil, http.StatusForbidden, `"code":"UAG003"`)
	if list := readJSON[struct{ Items []grantBody }](t, asking.ok("GET", grants, nil, nil)); len(list.Items) != 2 || list.Items[0].ID != asked.ID || list.Items[1].ID != self.ID {
		t.Errorf("of app = %+v", list.Items)
	}
	if list := readJSON[struct{ Items []grantBody }](t, serving.ok("GET", "/api/v3/apis/"+orders+"/grants", nil, nil)); len(list.Items) != 1 || list.Items[0].String() != asked.String() {
		t.Errorf("of API = %+v", list.Items)
	}

	expect(asking, "POST", "/api/v3/grants/"+asked.ID+"/approve", nil, http.StatusForbidden, `"code":"UAG005"`)
	expect(serving, "POST", "/api/v3/grants/"+self.ID+"/approve", nil, http.StatusForbidden, `"code":"UAG005"`)
	expect(serving, "POST", "/api/v3/grants/grant-unknown1/approve", nil, http.StatusNotFound, `"code":"UAG001"`)
	approved := readJSON[grantBody](t, expect(serving, "POST", "/api/v3/grants/"+asked.ID+"/approve", nil, http.StatusOK))
	if approved.Status != "approved" || approved.DecidedBy == nil || *approved.DecidedBy != servingID || approved.DecidedAt == nil {
		t.Errorf("approved = %+v", approved)
	}
	expect(serving, "POST", "/api/v3/grants/"+asked.ID+"/reject", nil, http.StatusConflict, `"code":"UAG008"`)
	expect(admin, "POST", "/api/v3/grants/"+self.ID+"/reject", nil, http.StatusOK, `"status":"rejected"`)

	// A scope with a grant stays until the grant is revoked.
	onlyWrite := map[string]any{"version": 1, "scopes": []any{map[string]any{"name": "orders:write"}}}
	expect(serving, "PATCH", "/api/v3/apis/"+orders, onlyWrite, http.StatusConflict, `"code":"UAP009"`)
	expect(other, "DELETE", "/api/v3/grants/"+asked.ID, nil, http.StatusForbidden, `"code":"UAG006"`)
	expect(asking, "DELETE", "/api/v3/grants/"+asked.ID, nil, http.StatusNoContent)
	expect(asking, "DELETE", "/api/v3/grants/"+asked.ID, nil, http.StatusNotFound, `"code":"UAG001"`)
	expect(serving, "PATCH", "/api/v3/apis/"+orders, onlyWrite, http.StatusOK)

	var recorded string
	if err := pool.QueryRow(context.Background(), `SELECT string_agg(action || ' ' || result || ' ' || target_type, ',' ORDER BY id)
		FROM audit_events WHERE action LIKE 'grants:%'`).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	want := "grants:request denied apps,grants:request success grants,grants:request success grants," +
		"grants:request success grants,grants:approve success grants,grants:revoke success grants," +
		"grants:read denied apps,grants:read denied apis," +
		"grants:approve denied grants,grants:approve denied grants,grants:approve success grants," +
		"grants:reject success grants,grants:revoke denied grants,grants:revoke success grants"
	if recorded != want {
		t.Errorf("audit = %s\nwant %s", recorded, want)
	}
}

// An app approved by an administrator gets a scope whose policy is on_request_by_approved_app as it
// asks; the grant is in effect only while the app stays approved (ADR-026 §4, §8).
func TestApprovedAppsGetScopesOnRequestThroughV3(t *testing.T) {
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, "")
	admin := signedInAdmin(newClient)
	clientApp := readJSON[appBody](t, admin.ok("POST", "/api/v3/apps", map[string]any{"name": "経費"}, nil)).ID
	serverApp := readJSON[appBody](t, admin.ok("POST", "/api/v3/apps", map[string]any{"name": "注文"}, nil)).ID
	orders := readJSON[apiBody](t, admin.ok("POST", "/api/v3/apis", map[string]any{
		"app_id": serverApp, "name": "注文", "scopes": []any{map[string]any{"name": "orders:read", "grant_policy": "on_request_by_approved_app"}},
	}, nil)).ID
	grants := "/api/v3/apps/" + clientApp + "/grants"
	ask := func(mode string) grantBody {
		return readJSON[grantBody](t, admin.ok("POST", grants, map[string]any{"api_id": orders, "scope": "orders:read", "mode": mode}, nil))
	}
	if waiting := ask("delegated"); waiting.Status != "requested" || waiting.ApprovedBy != nil || waiting.InEffect {
		t.Errorf("before the approval = %+v", waiting)
	}

	key := newAppKey(t)
	status, _, body := newClient().form("/oauth2/device_authorization", url.Values{
		"client_id": {clientApp}, "client_assertion": {key.assertion(clientApp)},
		"client_assertion_type": {"urn:ietf:params:oauth:client-assertion-type:jwt-bearer"},
	})
	if status != http.StatusOK {
		t.Fatalf("register = %d %s", status, body)
	}
	userCode := readJSON[deviceAuthorization](t, body).UserCode
	requestApproval(admin, userCode)
	admin.ok("POST", "/api/v3/app-registrations/"+userCode+"/approve", nil, nil)
	for _, mode := range []string{"delegated", "system_user"} {
		if got := ask(mode); got.Status != "approved" || got.DecidedBy != nil || got.ApprovedBy == nil || *got.ApprovedBy != "on_request_by_approved_app" || !got.InEffect {
			t.Errorf("%s by the approved app = %+v", mode, got)
		}
	}

	admin.ok("DELETE", "/api/v3/apps/"+clientApp+"/approval", nil, nil)
	for _, path := range []string{grants, "/api/v3/apis/" + orders + "/grants"} {
		list := readJSON[struct{ Items []grantBody }](t, admin.ok("GET", path, nil, nil))
		if len(list.Items) != 2 || list.Items[0].Status != "approved" || list.Items[0].InEffect || list.Items[1].InEffect {
			t.Errorf("%s after the approval is withdrawn = %+v", path, list.Items)
		}
	}
	var recorded string
	if err := pool.QueryRow(context.Background(), `SELECT string_agg(action || ' ' || actor_type || ' ' || coalesce(details->>'grant_policy', '-'), ',' ORDER BY id)
		FROM audit_events WHERE action LIKE 'grants:%'`).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	want := "grants:request user -,grants:request user -,grants:approve system on_request_by_approved_app," +
		"grants:request user -,grants:approve system on_request_by_approved_app"
	if recorded != want {
		t.Errorf("audit = %s\nwant %s", recorded, want)
	}
}
