//go:build integration

package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// appKey is an app's key that signs its client assertions (RFC 7523).
type appKey struct {
	t       *testing.T
	private *ecdsa.PrivateKey
}

func newAppKey(t *testing.T) appKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return appKey{t: t, private: k}
}

func (k appKey) jwk() map[string]any {
	b64 := base64.RawURLEncoding.EncodeToString
	return map[string]any{
		"kty": "EC", "crv": "P-256",
		"x": b64(k.private.X.FillBytes(make([]byte, 32))), "y": b64(k.private.Y.FillBytes(make([]byte, 32))),
	}
}

// pasted is the public key as an owner pastes it.
func (k appKey) pasted() string {
	k.t.Helper()
	out, err := json.Marshal(k.jwk())
	if err != nil {
		k.t.Fatal(err)
	}
	return string(out)
}

func (k appKey) statusForm(app string) url.Values {
	return url.Values{
		"client_id": {app}, "client_assertion": {k.assertion(app)},
		"client_assertion_type": {"urn:ietf:params:oauth:client-assertion-type:jwt-bearer"},
	}
}

// assertion signs for app with the public key in the header, as an app asking whether its key is approved does.
func (k appKey) assertion(app string) string {
	k.t.Helper()
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"iss": app, "sub": app, "aud": "https://auth.example", "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
	})
	token.Header["jwk"] = k.jwk()
	signed, err := token.SignedString(k.private)
	if err != nil {
		k.t.Fatal(err)
	}
	return signed
}

func (c *client) form(path string, form url.Values) (int, http.Header, []byte) {
	c.t.Helper()
	res, err := c.http.PostForm(c.base+path, form)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	checkErrorDescription(c.t, out)
	return res.StatusCode, res.Header, out
}

// checkErrorDescription fails on characters RFC 6749 §5.2 does not allow: a standard client then
// loses the error code too.
func checkErrorDescription(t *testing.T, body []byte) {
	t.Helper()
	var answer struct {
		Description string `json:"error_description"`
	}
	_ = json.Unmarshal(body, &answer)
	for _, r := range answer.Description {
		if r < 0x20 || r > 0x7e || r == '"' || r == '\\' {
			t.Errorf("error_description has %q: %s", r, body)
			return
		}
	}
}

type approvalApp struct {
	ID       string `json:"id"`
	Approval *struct {
		KeyThumbprint string `json:"key_thumbprint"`
		AppURL        string `json:"app_url"`
		RepositoryURL string `json:"repository_url"`
	} `json:"approval"`
	Request *struct {
		ID            string `json:"id"`
		KeyThumbprint string `json:"key_thumbprint"`
		AppURL        string `json:"app_url"`
		RepositoryURL string `json:"repository_url"`
		RejectedBy    *int64 `json:"rejected_by"`
	} `json:"approval_request"`
}

func approvalRequestsOf(app string) string { return "/api/v3/apps/" + app + "/approval-requests" }

// requestApproval has an owner request the approval of an app without a URL, and returns the path
// of the request.
func requestApproval(owner *client, app string, key appKey) string {
	owner.t.Helper()
	got := readJSON[approvalApp](owner.t, owner.ok("POST", approvalRequestsOf(app), map[string]any{"repository_url": "https://git.example/app", "public_key": key.pasted()}, nil))
	return approvalRequestsOf(app) + "/" + got.Request.ID
}

// An owner requests the approval, the auth app takes the key from the app's URL, an administrator
// approves it, and the app learns it at /oauth2/key-status (ADR-026 §8).
func TestAdministratorApprovesAnApp(t *testing.T) {
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, "")
	admin := signedInAdmin(newClient)
	owner := newClient()
	owner.ok("POST", "/api/auth/sign-up", map[string]any{"email": "owner@example.com", "password": "owner-password"}, nil)
	appClient := newClient() // the app signs nothing in
	refuse := func(name string, c *client, method, path string, body map[string]any, want int, code string) {
		t.Helper()
		if status, out := c.do(method, path, body, nil); status != want || !strings.Contains(string(out), `"code":"`+code+`"`) {
			t.Errorf("%s = %d %s", name, status, out)
		}
	}

	key := newAppKey(t)
	published := `{"keys":[` + key.pasted() + `]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth-setup/jwks.json" {
			_, _ = io.WriteString(w, published)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)
	app := readJSON[approvalApp](t, owner.ok("POST", "/api/v3/apps", map[string]any{"name": "経費", "url": server.URL}, nil)).ID
	path := approvalRequestsOf(app)
	keyStatus := func(k appKey, want string) {
		t.Helper()
		status, header, out := appClient.form("/oauth2/key-status", k.statusForm(app))
		if status != http.StatusOK || string(out) != `{"status":"`+want+`"}` || header.Get("Cache-Control") != "no-store" {
			t.Errorf("key status = %d %s, want %s", status, out, want)
		}
	}
	keyStatus(key, "unknown")

	repository := map[string]any{"repository_url": "https://git.example/app"}
	refuse("administrator requests", admin, "POST", path, repository, http.StatusForbidden, "UAR006")
	refuse("not a URL", owner, "POST", path, map[string]any{"repository_url": "git@git.example:app"}, http.StatusBadRequest, "UCM001")
	refuse("a pasted key", owner, "POST", path, map[string]any{"repository_url": "https://git.example/app", "public_key": key.pasted()}, http.StatusConflict, "UAR010")
	good := published
	published = "not a key"
	refuse("no key there", owner, "POST", path, repository, http.StatusConflict, "UAR009")
	published = good
	refuse("unknown app", owner, "POST", approvalRequestsOf("app-unknown1"), repository, http.StatusNotFound, "UCA001")

	requested := readJSON[approvalApp](t, owner.ok("POST", path, repository, nil)).Request
	if requested == nil || !strings.HasPrefix(requested.ID, "apr-") || requested.AppURL != server.URL || requested.KeyThumbprint == "" ||
		requested.RepositoryURL != "https://git.example/app" || requested.RejectedBy != nil {
		t.Fatalf("requested = %+v", requested)
	}
	keyStatus(key, "requested")
	keyStatus(newAppKey(t), "unknown")
	refuse("owner lists", owner, "GET", "/api/v3/approval-requests", nil, http.StatusForbidden, "UAR007")
	listed := readJSON[struct{ Items []approvalApp }](t, admin.ok("GET", "/api/v3/approval-requests", nil, nil))
	if len(listed.Items) != 1 || listed.Items[0].ID != app || listed.Items[0].Request.ID != requested.ID {
		t.Errorf("list = %+v", listed)
	}
	refuse("owner approves", owner, "POST", path+"/"+requested.ID+"/approve", nil, http.StatusForbidden, "UAR002")
	refuse("another request", admin, "POST", path+"/apr-unknown1/approve", nil, http.StatusNotFound, "UAR001")
	approved := readJSON[approvalApp](t, admin.ok("POST", path+"/"+requested.ID+"/approve", nil, nil))
	if approved.Request != nil || approved.Approval == nil || approved.Approval.KeyThumbprint != requested.KeyThumbprint || approved.Approval.AppURL != server.URL {
		t.Errorf("approved = %+v", approved)
	}
	keyStatus(key, "approved")
	refuse("the approved key", owner, "POST", path, repository, http.StatusConflict, "UAR008")

	// A rejected request leaves the approval.
	next := newAppKey(t)
	published = `{"keys":[` + next.pasted() + `]}`
	second := readJSON[approvalApp](t, owner.ok("POST", path, repository, nil)).Request
	rejected := readJSON[approvalApp](t, admin.ok("POST", path+"/"+second.ID+"/reject", nil, nil))
	if rejected.Approval == nil || rejected.Request == nil || rejected.Request.RejectedBy == nil {
		t.Errorf("rejected = %+v", rejected)
	}
	refuse("decided", admin, "POST", path+"/"+second.ID+"/approve", nil, http.StatusConflict, "UAR003")
	keyStatus(next, "rejected")
	keyStatus(key, "approved")

	approvalPath := "/api/v3/apps/" + app + "/approval"
	refuse("owner withdraws", owner, "DELETE", approvalPath, nil, http.StatusForbidden, "UAR002")
	admin.ok("DELETE", approvalPath, nil, nil)
	refuse("withdraw again", admin, "DELETE", approvalPath, nil, http.StatusConflict, "UAR005")
	keyStatus(key, "unknown")

	var recorded string
	if err := pool.QueryRow(context.Background(), `SELECT string_agg(action || ' ' || result, ',' ORDER BY id)
		FROM audit_events WHERE action LIKE 'apps:%' AND action <> 'apps:create' AND target_id = $1`, app).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	want := "apps:request_approval denied,apps:request_approval success,apps:approve denied,apps:approve success," +
		"apps:request_approval success,apps:reject_approval success,apps:withdraw_approval denied,apps:withdraw_approval success"
	if recorded != want {
		t.Errorf("audit = %s\nwant %s", recorded, want)
	}
}

func TestKeyStatusRefusals(t *testing.T) {
	newClient := startServer(t, signingKeysDB(t), "")
	app := readJSON[appBody](t, signedInAdmin(newClient).ok("POST", "/api/v3/apps", map[string]any{"name": "経費"}, nil)).ID
	appClient, key := newClient(), newAppKey(t)
	if status, out := appClient.do("POST", "/oauth2/key-status", map[string]any{"client_id": app}, nil); status != http.StatusBadRequest ||
		!strings.Contains(string(out), `"error":"invalid_request"`) {
		t.Errorf("JSON = %d %s", status, out)
	}
	for name, tc := range map[string]struct {
		change func(url.Values)
		status int
		code   string
	}{
		"no assertion": {func(f url.Values) { f.Del("client_assertion") }, http.StatusBadRequest, "invalid_request"},
		"another type": {func(f url.Values) {
			f.Set("client_assertion_type", "urn:ietf:params:oauth:client-assertion-type:saml2-bearer")
		}, http.StatusBadRequest, "invalid_request"},
		"unknown app": {func(f url.Values) { f.Set("client_id", "app-unknown1") }, http.StatusUnauthorized, "invalid_client"},
		"another key's header": {func(f url.Values) {
			header, _, _ := strings.Cut(newAppKey(t).assertion(app), ".")
			_, rest, _ := strings.Cut(f.Get("client_assertion"), ".")
			f.Set("client_assertion", header+"."+rest)
		}, http.StatusUnauthorized, "invalid_client"},
	} {
		form := key.statusForm(app)
		tc.change(form)
		got, header, out := appClient.form("/oauth2/key-status", form)
		if got != tc.status || !strings.Contains(string(out), `"error":"`+tc.code+`"`) || header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s = %d %s %q", name, got, out, header.Get("Cache-Control"))
		}
	}
}
