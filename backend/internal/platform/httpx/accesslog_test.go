package httpx

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/logging"
)

// captureLogs sends the default logger to a buffer for the rest of the test.
func captureLogs(t *testing.T, f logging.Format) *bytes.Buffer {
	t.Helper()
	var out bytes.Buffer
	saved := slog.Default()
	slog.SetDefault(logging.New(&out, f))
	t.Cleanup(func() { slog.SetDefault(saved) })
	return &out
}

func jsonLines(t *testing.T, out *bytes.Buffer) []map[string]any {
	t.Helper()
	var lines []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("not a JSON line: %q", l)
		}
		lines = append(lines, m)
	}
	return lines
}

func TestRequestLogLeavesOutQueryString(t *testing.T) {
	gin.SetMode(gin.TestMode)
	out := captureLogs(t, logging.Text)

	router, api := New(config.Config{Port: "0"})
	api.GET("/users/:id", func(c *gin.Context) { c.Status(http.StatusOK) })

	const secret = "s3cr3t-c0de"
	for _, target := range []string{
		"/api/users/42?email=someone%40example.com",
		"/vaildate-password-reset-code?code=" + secret, // not routed: the SPA's page in production
		"/api/no-such-endpoint?code=" + secret,
	} {
		router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, target, nil))
	}

	log := out.String()
	for _, leaked := range []string{secret, "someone", "example.com", "?"} {
		if strings.Contains(log, leaked) {
			t.Errorf("the log contains %q:\n%s", leaked, log)
		}
	}
	for _, want := range []string{"route=/api/users/:id", "route=/vaildate-password-reset-code", "route=/api/no-such-endpoint"} {
		if !strings.Contains(log, want) {
			t.Errorf("the log lacks %s:\n%s", want, log)
		}
	}
	if n := strings.Count(log, "\n"); n != 3 {
		t.Errorf("log lines = %d, want 3:\n%s", n, log)
	}
}

func TestRequestLogFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	out := captureLogs(t, logging.JSON)

	router, api := New(config.Config{Port: "0"})
	api.GET("/me", func(c *gin.Context) {
		SetPrincipal(c, &Principal{AccountID: 7})
		slog.InfoContext(c, "inside the handler")
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req.Header.Set("X-Amzn-Trace-Id", "Root=1-67891233-abcdef012345678912345678;Sampled=1")
	req.Header.Set("User-Agent", "test-agent")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	const traceID = "1-67891233-abcdef012345678912345678"
	if got := rec.Header().Get("X-Request-Id"); got != traceID {
		t.Errorf("X-Request-Id = %q, want %q", got, traceID)
	}
	lines := jsonLines(t, out)
	if len(lines) != 2 {
		t.Fatalf("lines = %d, want 2: %v", len(lines), lines)
	}
	for _, l := range lines {
		if l["request_id"] != traceID || l["actor_type"] != "user" || l["actor_id"] != "7" {
			t.Errorf("request_id / actor missing: %v", l)
		}
	}
	want := map[string]any{"msg": "request", "method": "GET", "route": "/api/me", "status": float64(200), "user_agent": "test-agent"}
	for k, v := range want {
		if lines[1][k] != v {
			t.Errorf("%s = %v, want %v (%v)", k, lines[1][k], v, lines[1])
		}
	}
}

func TestRequestIDWithoutTraceHeader(t *testing.T) {
	cases := map[string]string{
		"none":    "",
		"invalid": "Root=1-67891233-abc\nforged=1",
		"no root": "Self=1-67891233-abcdef012345678912345678",
	}
	router := newTestRouter(t)
	seen := map[string]bool{}
	for name, header := range cases {
		req := httptest.NewRequest(http.MethodGet, "/api/health-check", nil)
		if header != "" {
			req.Header.Set("X-Amzn-Trace-Id", header)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		id := rec.Header().Get("X-Request-Id")
		if len(id) != 32 || seen[id] {
			t.Errorf("%s: X-Request-Id = %q, want a new 32-digit hex ID", name, id)
		}
		seen[id] = true
	}
}
