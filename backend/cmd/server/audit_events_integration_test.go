//go:build integration

package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
)

// TestAuditEventsScreenAPI reads the audit log through the HTTP API, as the admin screen does
// (ADR-012 §4): only admins, filtered, named users, and a CSV file that is safe to open.
func TestAuditEventsScreenAPI(t *testing.T) {
	ctx := context.Background()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_ADMIN_EMAIL", "admin@example.com")
	t.Setenv("APP_ADMIN_PASSWORD", "admin-password")
	handler, err := newApp(ctx, config.Load(), pool, &mailbox{})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	secrets := &secretSet{values: map[string]bool{}}
	newClient := func() *client {
		jar, _ := cookiejar.New(nil)
		return &client{t: t, base: server.URL, http: &http.Client{Jar: jar}, secrets: secrets}
	}

	admin := newClient()
	admin.ok("POST", "/api/auth/sign-in", map[string]any{"email": "admin@example.com", "password": "admin-password"}, nil)
	user := newClient()
	// A user agent is anyone's text: in the CSV it must not become a formula.
	user.ok("POST", "/api/auth/sign-up", map[string]any{"email": "user@example.com", "password": "user-password"},
		map[string]string{"User-Agent": "=HYPERLINK(\"http://evil\")"})

	if status, out := user.do("GET", "/api/audit-events", nil, nil); status != http.StatusForbidden || !strings.Contains(string(out), "UAL001") {
		t.Errorf("not admin: %d %s", status, out)
	}
	if status, out := admin.do("GET", "/api/audit-events?from=yesterday", nil, nil); status != http.StatusUnprocessableEntity {
		t.Errorf("bad time: %d %s", status, out)
	}

	var page struct {
		Events []struct {
			Action      string  `json:"action"`
			ActorType   string  `json:"actor_type"`
			TargetType  string  `json:"target_type"`
			TargetEmail *string `json:"target_email"`
			UserAgent   string  `json:"user_agent"`
		} `json:"events"`
		Next *int64 `json:"next_before_id"`
	}
	out := admin.ok("GET", "/api/audit-events?action=users:&result=success", nil, nil)
	if err := json.Unmarshal(out, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Events) != 1 || page.Next != nil {
		t.Fatalf("events = %s", out)
	}
	e := page.Events[0]
	if e.Action != "users:create" || e.ActorType != "anonymous" || e.TargetType != "users" ||
		e.TargetEmail == nil || *e.TargetEmail != "user@example.com" {
		t.Errorf("event = %s", out)
	}

	// The CSV file.
	req, _ := http.NewRequest("GET", server.URL+"/api/audit-events/export?action=users:create", nil)
	res, err := admin.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "text/csv; charset=utf-8" ||
		!strings.HasPrefix(res.Header.Get("Content-Disposition"), `attachment; filename="audit-events-`) {
		t.Fatalf("export = %d %v", res.StatusCode, res.Header)
	}
	text, ok := strings.CutPrefix(string(body), "\ufeff")
	if !ok {
		t.Error("no BOM: Excel would not read UTF-8")
	}
	rows, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0][0] != "id" || rows[1][6] != "users:create" || rows[1][9] != "user@example.com" {
		t.Fatalf("csv = %q", rows)
	}
	if ua := rows[1][14]; ua != `'=HYPERLINK("http://evil")` {
		t.Errorf("user agent cell = %q", ua)
	}
	if !strings.HasSuffix(rows[1][1], "+09:00") {
		t.Errorf("time = %q", rows[1][1])
	}

	var recorded string
	if err := pool.QueryRow(ctx, `SELECT string_agg(action || ' ' || result, ',' ORDER BY id)
		FROM audit_events WHERE action LIKE 'audit_events:%'`).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if want := "audit_events:list denied,audit_events:export success"; recorded != want {
		t.Errorf("recorded = %s, want %s", recorded, want)
	}
}
