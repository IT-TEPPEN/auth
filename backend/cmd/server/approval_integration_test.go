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

// assertion signs for app with the public key in the header, as an app asking for the approval does.
func (k appKey) assertion(app string) string {
	k.t.Helper()
	b64 := base64.RawURLEncoding.EncodeToString
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"iss": app, "sub": app, "aud": "https://auth.example", "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
	})
	token.Header["jwk"] = map[string]any{
		"kty": "EC", "crv": "P-256",
		"x": b64(k.private.X.FillBytes(make([]byte, 32))), "y": b64(k.private.Y.FillBytes(make([]byte, 32))),
	}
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

type deviceAuthorization struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

// requestApproval has an owner request the approval with the registration their app started.
func requestApproval(owner *client, userCode string) {
	owner.t.Helper()
	owner.ok("POST", "/api/v3/app-registrations/"+userCode+"/request", map[string]any{"repository_url": "https://git.example/app"}, nil)
}

type registrationBody struct {
	UserCode      string  `json:"user_code"`
	App           appBody `json:"app"`
	From          string  `json:"from"`
	KeyThumbprint string  `json:"key_thumbprint"`
	Status        string  `json:"status"`
	RepositoryURL *string `json:"repository_url"`
	RequestedBy   *int64  `json:"requested_by"`
	DecidedBy     *int64  `json:"decided_by"`
}

// An app starts with its key at /oauth2/device_authorization, an owner requests the approval by the
// code, an administrator approves it, and the app learns it at /oauth2/device_authorization/status
// (ADR-026 §8, RFC 8628).
func TestAdministratorApprovesAnApp(t *testing.T) {
	pool := signingKeysDB(t)
	newClient := startServer(t, pool, "")
	admin := signedInAdmin(newClient)
	owner := newClient()
	owner.ok("POST", "/api/auth/sign-up", map[string]any{"email": "owner@example.com", "password": "owner-password"}, nil)
	app := readJSON[appBody](t, owner.ok("POST", "/api/v3/apps", map[string]any{"name": "経費"}, nil)).ID
	appClient := newClient() // the app signs nothing in
	key := newAppKey(t)
	ask := func(k appKey) url.Values {
		return url.Values{
			"client_id": {app}, "client_assertion": {k.assertion(app)},
			"client_assertion_type": {"urn:ietf:params:oauth:client-assertion-type:jwt-bearer"},
		}
	}
	oauthError := func(path string, form url.Values, status int, code string) {
		t.Helper()
		got, header, out := appClient.form(path, form)
		if got != status || !strings.Contains(string(out), `"error":"`+code+`"`) || header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s = %d %s %v, want %d %s", path, got, out, header.Get("Cache-Control"), status, code)
		}
	}
	register := func(k appKey) deviceAuthorization {
		t.Helper()
		status, header, out := appClient.form("/oauth2/device_authorization", ask(k))
		if status != http.StatusOK || header.Get("Cache-Control") != "no-store" {
			t.Fatalf("register = %d %s", status, out)
		}
		return readJSON[deviceAuthorization](t, out)
	}
	poll := func(k appKey, deviceCode string) url.Values {
		form := ask(k)
		form.Set("device_code", deviceCode)
		return form
	}

	// Requests that are not the form, or not signed by the key in the header.
	if status, out := appClient.do("POST", "/oauth2/device_authorization", map[string]any{"client_id": app}, nil); status != http.StatusBadRequest ||
		!strings.Contains(string(out), `"error":"invalid_request"`) {
		t.Errorf("JSON = %d %s", status, out)
	}
	missing := ask(key)
	missing.Del("client_assertion")
	oauthError("/oauth2/device_authorization", missing, http.StatusBadRequest, "invalid_request")
	wrongType := ask(key)
	wrongType.Set("client_assertion_type", "urn:ietf:params:oauth:client-assertion-type:saml2-bearer")
	oauthError("/oauth2/device_authorization", wrongType, http.StatusBadRequest, "invalid_request")
	unknown := ask(key)
	unknown.Set("client_id", "app-unknown1")
	oauthError("/oauth2/device_authorization", unknown, http.StatusUnauthorized, "invalid_client")
	forged := ask(key)
	header, _, _ := strings.Cut(newAppKey(t).assertion(app), ".")
	_, rest, _ := strings.Cut(forged.Get("client_assertion"), ".")
	forged.Set("client_assertion", header+"."+rest) // another key in the header
	oauthError("/oauth2/device_authorization", forged, http.StatusUnauthorized, "invalid_client")

	pending := register(key)
	if len(pending.DeviceCode) != 43 || len(pending.UserCode) != 9 || pending.VerificationURI != "https://auth.example/app-registrations" ||
		pending.VerificationURIComplete != pending.VerificationURI+"?user_code="+pending.UserCode || pending.ExpiresIn != 600 || pending.Interval != 5 {
		t.Errorf("registered = %+v", pending)
	}
	oauthError("/oauth2/device_authorization/status", poll(key, pending.DeviceCode), http.StatusBadRequest, "authorization_pending")
	oauthError("/oauth2/device_authorization/status", poll(key, pending.DeviceCode), http.StatusBadRequest, "slow_down")
	oauthError("/oauth2/device_authorization/status", poll(newAppKey(t), pending.DeviceCode), http.StatusUnauthorized, "invalid_client")
	oauthError("/oauth2/device_authorization/status", poll(key, "unknown"), http.StatusBadRequest, "invalid_grant")

	// An owner requests the approval, and an administrator finds it in the list and decides.
	asked := register(key)
	path := "/api/v3/app-registrations/" + strings.ToLower(asked.UserCode)
	refuse := func(name string, c *client, method, path string, body map[string]any, want int, code string) {
		t.Helper()
		if status, out := c.do(method, path, body, nil); status != want || !strings.Contains(string(out), `"code":"`+code+`"`) {
			t.Errorf("%s = %d %s", name, status, out)
		}
	}
	stranger := newClient()
	stranger.ok("POST", "/api/auth/sign-up", map[string]any{"email": "stranger@example.com", "password": "stranger-password"}, nil)
	refuse("stranger reads", stranger, "GET", path, nil, http.StatusForbidden, "UAR007")
	started := readJSON[registrationBody](t, owner.ok("GET", path, nil, nil))
	if started.Status != "started" || started.RepositoryURL != nil || started.RequestedBy != nil || started.From != "127.0.0.1" {
		t.Errorf("started = %+v", started)
	}
	repository := map[string]any{"repository_url": "https://git.example/app"}
	refuse("approved before the request", admin, "POST", path+"/approve", nil, http.StatusConflict, "UAR008")
	refuse("administrator requests", admin, "POST", path+"/request", repository, http.StatusForbidden, "UAR006")
	refuse("not a URL", owner, "POST", path+"/request", map[string]any{"repository_url": "git@git.example:app"}, http.StatusBadRequest, "UCM001")
	requestApproval(owner, asked.UserCode)
	refuse("requested again", owner, "POST", path+"/request", repository, http.StatusConflict, "UAR009")
	refuse("owner lists", owner, "GET", "/api/v3/app-registrations", nil, http.StatusForbidden, "UAR007")
	type list struct {
		Items []registrationBody `json:"items"`
	}
	if got := readJSON[list](t, admin.ok("GET", "/api/v3/app-registrations", nil, nil)); len(got.Items) != 1 || got.Items[0].UserCode != asked.UserCode {
		t.Errorf("list = %+v", got)
	}
	if status, out := admin.do("GET", "/api/v3/app-registrations/BBBB-BBBB", nil, nil); status != http.StatusNotFound || !strings.Contains(string(out), `"code":"UAR001"`) {
		t.Errorf("unknown = %d %s", status, out)
	}
	read := readJSON[registrationBody](t, admin.ok("GET", path, nil, nil))
	if read.UserCode != asked.UserCode || read.App.Name != "経費" || read.Status != "requested" || read.From != "127.0.0.1" || read.KeyThumbprint == "" || read.DecidedBy != nil ||
		read.RepositoryURL == nil || *read.RepositoryURL != "https://git.example/app" || read.RequestedBy == nil {
		t.Errorf("read = %+v", read)
	}
	if status, out := owner.do("POST", path+"/approve", nil, nil); status != http.StatusForbidden || !strings.Contains(string(out), `"code":"UAR002"`) {
		t.Errorf("owner approves = %d %s", status, out)
	}
	approved := readJSON[registrationBody](t, admin.ok("POST", path+"/approve", nil, nil))
	if approved.Status != "approved" || approved.DecidedBy == nil {
		t.Errorf("approved = %+v", approved)
	}
	if status, out := admin.do("POST", path+"/reject", nil, nil); status != http.StatusConflict || !strings.Contains(string(out), `"code":"UAR003"`) {
		t.Errorf("decided = %d %s", status, out)
	}
	status, _, out := appClient.form("/oauth2/device_authorization/status", poll(key, asked.DeviceCode))
	if status != http.StatusOK || string(out) != `{"client_id":"`+app+`"}` {
		t.Errorf("approved poll = %d %s", status, out)
	}
	type approval struct {
		Approval *struct {
			KeyThumbprint string `json:"key_thumbprint"`
		} `json:"approval"`
	}
	if got := readJSON[approval](t, owner.ok("GET", "/api/v3/apps/"+app, nil, nil)); got.Approval == nil || got.Approval.KeyThumbprint != read.KeyThumbprint {
		t.Errorf("app = %+v", got.Approval)
	}

	refusedKey := newAppKey(t)
	refused := register(refusedKey)
	requestApproval(owner, refused.UserCode)
	admin.ok("POST", "/api/v3/app-registrations/"+refused.UserCode+"/reject", nil, nil)
	oauthError("/oauth2/device_authorization/status", poll(key, refused.DeviceCode), http.StatusUnauthorized, "invalid_client")
	oauthError("/oauth2/device_authorization/status", poll(refusedKey, refused.DeviceCode), http.StatusBadRequest, "access_denied")

	approvalPath := "/api/v3/apps/" + app + "/approval"
	if status, out := owner.do("DELETE", approvalPath, nil, nil); status != http.StatusForbidden || !strings.Contains(string(out), `"code":"UAR002"`) {
		t.Errorf("owner withdraws = %d %s", status, out)
	}
	if status, _ := admin.do("DELETE", approvalPath, nil, nil); status != http.StatusNoContent {
		t.Errorf("withdraw = %d", status)
	}
	if status, out := admin.do("DELETE", approvalPath, nil, nil); status != http.StatusConflict || !strings.Contains(string(out), `"code":"UAR005"`) {
		t.Errorf("withdraw again = %d %s", status, out)
	}
	if got := readJSON[approval](t, owner.ok("GET", "/api/v3/apps/"+app, nil, nil)); got.Approval != nil {
		t.Errorf("withdrawn = %+v", got.Approval)
	}

	var recorded string
	if err := pool.QueryRow(context.Background(), `SELECT string_agg(action || ' ' || result || ' ' || coalesce(details->>'from', '-'), ',' ORDER BY id)
		FROM audit_events WHERE action LIKE 'apps:%' AND action <> 'apps:create' AND target_id = $1`, app).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	want := "apps:read_registration denied -,apps:request_approval denied -,apps:request_approval success 127.0.0.1," +
		"apps:approve denied -,apps:approve success 127.0.0.1,apps:request_approval success 127.0.0.1," +
		"apps:reject_registration success 127.0.0.1,apps:withdraw_approval denied -,apps:withdraw_approval success -"
	if recorded != want {
		t.Errorf("audit = %s\nwant %s", recorded, want)
	}
}
