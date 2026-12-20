//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/logging"
	"github.com/IT-TEPPEN/auth/internal/platform/mail"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
)

var pg *pgtest.Server

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	// Required; tests that look at the identifiers set their own.
	os.Setenv("ISSUER_URL", "https://auth.example")
	ctx := context.Background()
	var err error
	if pg, err = pgtest.Start(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	pg.Stop(ctx)
	os.Exit(code)
}

type mailbox struct {
	mu   sync.Mutex
	sent []mail.Message
}

func (b *mailbox) Send(_ context.Context, m mail.Message) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.sent = append(b.sent, m)
	return nil
}

func (b *mailbox) last(t *testing.T, pattern *regexp.Regexp) string {
	t.Helper()
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.sent) > 0 {
		if m := pattern.FindStringSubmatch(b.sent[len(b.sent)-1].Body); m != nil {
			return m[1]
		}
	}
	t.Fatalf("no email matches %s", pattern)
	return ""
}

// secretSet collects every secret the test sends or receives.
type secretSet struct{ values map[string]bool }

func (s *secretSet) add(v string) {
	if len(v) >= 6 {
		s.values[v] = true
	}
}

// addFromJSON takes the string values of keys that name a token or a key, except a key's
// thumbprint, which is public (RFC 7638).
func (s *secretSet) addFromJSON(body []byte) {
	var walk func(any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, x := range v {
				if str, ok := x.(string); ok && regexp.MustCompile(`token|key|secret`).MatchString(k) && !strings.HasSuffix(k, "_thumbprint") && len(str) >= 16 {
					s.add(str)
				}
				walk(x)
			}
		case []any:
			for _, x := range v {
				walk(x)
			}
		}
	}
	var v any
	if json.Unmarshal(body, &v) == nil {
		walk(v)
	}
}

type client struct {
	t       *testing.T
	base    string
	http    *http.Client
	secrets *secretSet
}

func (c *client) do(method, path string, body any, header map[string]string) (int, []byte) {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.base+path, r)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	for _, ck := range res.Cookies() {
		c.secrets.add(ck.Value)
	}
	c.secrets.addFromJSON(out)
	return res.StatusCode, out
}

// ok fails the test unless the call succeeds, so that every flow really runs.
func (c *client) ok(method, path string, body any, header map[string]string) []byte {
	c.t.Helper()
	status, out := c.do(method, path, body, header)
	if status < 200 || status > 299 {
		c.t.Fatalf("%s %s = %d: %s", method, path, status, out)
	}
	return out
}

// TestSecretsStayOutOfLogs goes through every flow that handles a password, a code, a token or
// an access key, including failures, and checks that none of them appears in the log (ADR-012).
func TestSecretsStayOutOfLogs(t *testing.T) {
	var logs bytes.Buffer
	saved := slog.Default()
	slog.SetDefault(logging.New(&logs, logging.JSON))
	t.Cleanup(func() { slog.SetDefault(saved) })

	ctx := context.Background()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	const (
		adminEmail = "admin@example.com"
		adminPW    = "admin-password-9f3k"
		userEmail  = "user@example.com"
		userPW     = "user-password-1x7q"
		userPW2    = "user-password-2m4z"
		userPW3    = "user-password-3v8n"
		wrongPW    = "wrong-password-5t2b"
	)
	t.Setenv("APP_ADMIN_EMAIL", adminEmail)
	t.Setenv("APP_ADMIN_PASSWORD", adminPW)
	t.Setenv("AP_HOST", "auth.example.com")
	box := &mailbox{}
	handler, err := newApp(ctx, config.Load(), pool, box)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	secrets := &secretSet{values: map[string]bool{}}
	for _, pw := range []string{adminPW, userPW, userPW2, userPW3, wrongPW} {
		secrets.add(pw)
	}
	newClient := func() *client {
		jar, _ := cookiejar.New(nil)
		return &client{t: t, base: server.URL, http: &http.Client{Jar: jar}, secrets: secrets}
	}
	codePattern := regexp.MustCompile(`コード: \[([0-9]{6})\]`)
	// The link points at AP_HOST.
	linkPattern := regexp.MustCompile(`http://auth\.example\.com/[^\s?]*\?code=([^\s]+)`)

	// Sign-in, including a wrong password.
	admin := newClient()
	admin.do("POST", "/api/auth/sign-in", map[string]any{"email": adminEmail, "password": wrongPW}, nil)
	admin.ok("POST", "/api/auth/sign-in", map[string]any{"email": adminEmail, "password": adminPW}, nil)
	admin.ok("GET", "/api/auth/sign-in", nil, nil)
	admin.ok("POST", "/api/auth/refresh", nil, nil)

	// Sign-up and the emailed verification code, including a wrong code.
	user := newClient()
	user.ok("POST", "/api/auth/sign-up", map[string]any{"email": userEmail, "password": userPW}, nil)
	user.ok("POST", "/api/auth/validate-code", nil, nil)
	code := box.last(t, codePattern)
	secrets.add(code)
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	user.do("POST", "/api/auth/validate-email", map[string]any{"code": wrong}, nil)
	user.ok("POST", "/api/auth/validate-email", map[string]any{"code": code}, nil)

	// Password change, then a reset through the emailed link.
	user.do("PATCH", "/api/auth/password", map[string]any{"password": wrongPW, "new_password": userPW2}, nil)
	user.ok("PATCH", "/api/auth/password", map[string]any{"password": userPW, "new_password": userPW2}, nil)
	anon := newClient()
	anon.ok("POST", "/api/auth/reset-password-send-url", map[string]any{"email": userEmail}, nil)
	link := box.last(t, linkPattern)
	secrets.add(link)
	anon.do("GET", "/api/auth/validate-code?code=not-"+link, nil, nil)
	anon.ok("GET", "/api/auth/validate-code?code="+link, nil, nil)
	anon.ok("POST", "/api/auth/reset-password", map[string]any{"password": userPW3}, nil)

	// Tokens for another application, and their refresh.
	tokens := admin.ok("POST", "/api/tokens", map[string]any{"usecase": "app1"}, nil)
	var app struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.Unmarshal(tokens, &app)
	anon.do("POST", "/api/tokens/refresh", map[string]any{"usecase": "app1"}, map[string]string{"Authorization": "Bearer " + app.RefreshToken + "x"})
	anon.ok("POST", "/api/tokens/refresh", map[string]any{"usecase": "app1"}, map[string]string{"Authorization": "Bearer " + app.RefreshToken})

	// A system user's access key, its tokens and a temporary token.
	var su struct {
		ID any `json:"id"`
	}
	_ = json.Unmarshal(admin.ok("POST", "/api/v2/system-users", map[string]any{"username": "svc", "application_urls": []string{"https://app1.example.com"}}, nil), &su)
	var key struct {
		AccessKey string `json:"access_key"`
	}
	_ = json.Unmarshal(admin.ok("POST", fmt.Sprintf("/api/v2/system-users/%v/access-keys", su.ID), map[string]any{"name": "k"}, nil), &key)
	if key.AccessKey == "" {
		t.Fatal("no access key issued")
	}
	anon.do("POST", "/api/v2/tokens", map[string]any{"grant_type": "access_key"}, map[string]string{"Authorization": "Basic " + key.AccessKey + "x"})
	var sys struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.Unmarshal(anon.ok("POST", "/api/v2/tokens", map[string]any{"grant_type": "access_key"}, map[string]string{"Authorization": "Basic " + key.AccessKey}), &sys)
	anon.ok("POST", "/api/v2/tokens", map[string]any{"grant_type": "refresh_token"}, map[string]string{"Authorization": "Bearer " + sys.RefreshToken})
	anon.ok("POST", "/api/v2/temporary-tokens", nil, map[string]string{"Authorization": "Basic " + key.AccessKey})

	// An app asks for the approval, signed by its key, and polls with the device_code (ADR-026 §8).
	var made struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(admin.ok("POST", "/api/v3/apps", map[string]any{"name": "経費"}, nil), &made)
	appKey := newAppKey(t)
	asked := url.Values{
		"client_id": {made.ID}, "client_assertion": {appKey.assertion(made.ID)},
		"client_assertion_type": {"urn:ietf:params:oauth:client-assertion-type:jwt-bearer"},
	}
	secrets.add(asked.Get("client_assertion"))
	_, _, body := anon.form("/oauth2/device_authorization", asked)
	var device deviceAuthorization
	_ = json.Unmarshal(body, &device)
	if device.DeviceCode == "" {
		t.Fatalf("no device_code: %s", body)
	}
	secrets.add(device.DeviceCode)
	admin.ok("POST", "/api/v3/app-registrations/"+device.UserCode+"/approve", nil, nil)
	asked.Set("device_code", device.DeviceCode)
	if status, _, body := anon.form("/oauth2/device_authorization/status", asked); status != http.StatusOK {
		t.Fatalf("status = %d %s", status, body)
	}
	asked.Set("device_code", device.DeviceCode+"x")
	anon.form("/oauth2/device_authorization/status", asked)

	admin.ok("DELETE", "/api/auth/sign-in", nil, nil)

	// The audit log, in the database and as log lines, is also searched for secrets below.
	rows, err := pool.Query(ctx, `SELECT action || ' ' || result || coalesce(' ' || reason, '') FROM audit_events
		WHERE request_id IS NOT NULL AND trace_id IS NOT NULL AND ip IS NOT NULL ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	var recorded []string
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			t.Fatal(err)
		}
		recorded = append(recorded, r)
	}
	want := []string{
		"auth:sign_in failure incorrect_password", "auth:sign_in success",
		"users:create success", "users:send_verification_code success",
		"users:verify_email failure code_mismatch", "users:verify_email success",
		"users:change_password failure incorrect_password", "users:change_password success",
		"users:request_password_reset success", "users:open_password_link success", "users:set_password success",
		"system_users:create success", "access_keys:create success",
		"apps:create success", "apps:approve success",
		"auth:sign_out success",
	}
	if strings.Join(recorded, ",") != strings.Join(want, ",") {
		t.Errorf("audit_events = %v, want %v", recorded, want)
	}
	var detailsText string
	if err := pool.QueryRow(ctx, `SELECT coalesce(string_agg(details::text, ' '), '') FROM audit_events`).Scan(&detailsText); err != nil {
		t.Fatal(err)
	}

	out := logs.String()
	// Plus the startup's own record of the auth app's own API.
	if n := strings.Count(out, `"log_type":"audit"`); n != len(want)+1 || !strings.Contains(out, `"actor_type":"system","action":"apis:create"`) {
		t.Errorf("audit log lines = %d, want %d", n, len(want)+1)
	}
	out += detailsText
	if strings.Count(out, `"msg":"request"`) < 20 {
		t.Fatalf("too few request lines; is the log captured?\n%s", out)
	}
	if len(secrets.values) < 15 {
		t.Fatalf("collected only %d secrets", len(secrets.values))
	}
	for s := range secrets.values {
		// Digits only (the verification code) must not be found inside a longer number, such as a time.
		pattern := regexp.QuoteMeta(s)
		if regexp.MustCompile(`^[0-9]+$`).MatchString(s) {
			pattern = `(^|[^0-9])` + pattern + `([^0-9]|$)`
		}
		if regexp.MustCompile(pattern).MatchString(out) {
			t.Errorf("a secret is in the log: %.12s…", s)
		}
	}
}
