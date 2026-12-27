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
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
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

	router, groups := New(config.Config{Port: "0"}, nil)
	api := groups.API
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

	router, groups := New(config.Config{Port: "0"}, nil)
	api := groups.API
	api.GET("/me", func(c *gin.Context) {
		SetPrincipal(c, principaltest.User(7, false))
		slog.InfoContext(c, "inside the handler")
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req.Header.Set("X-Amzn-Trace-Id", "Root=1-67891233-abcdef012345678912345678;Sampled=1")
	req.Header.Set("User-Agent", "test-agent")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	requestID := rec.Header().Get("X-Request-Id")
	if len(requestID) != 32 {
		t.Errorf("X-Request-Id = %q, want 32 hex digits", requestID)
	}
	lines := jsonLines(t, out)
	if len(lines) != 2 {
		t.Fatalf("lines = %d, want 2: %v", len(lines), lines)
	}
	for _, l := range lines {
		if l["request_id"] != requestID || l["trace_id"] != "67891233abcdef012345678912345678" ||
			l["actor_type"] != "user" || l["actor_id"] != "7" {
			t.Errorf("request_id / trace_id / actor: %v", l)
		}
	}
	want := map[string]any{"msg": "request", "method": "GET", "route": "/api/me", "status": float64(200), "credentials": "none", "user_agent": "test-agent"}
	for k, v := range want {
		if lines[1][k] != v {
			t.Errorf("%s = %v, want %v (%v)", k, lines[1][k], v, lines[1])
		}
	}
}

func TestTraceID(t *testing.T) {
	const (
		w3c  = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
		amzn = "Self=1-67891234-12456789abcdef012345678;Root=1-67891233-abcdef012345678912345678"
	)
	cases := []struct{ name, w3c, amzn, want string }{
		{"traceparent first", w3c, amzn, "4bf92f3577b34da6a3ce929d0e0e4736"},
		{"later traceparent version", "01-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01-extra", "", "4bf92f3577b34da6a3ce929d0e0e4736"},
		{"ALB", "", amzn, "67891233abcdef012345678912345678"},
		{"invalid traceparent falls back", "00-xyz", amzn, "67891233abcdef012345678912345678"},
		{"version ff", "ff-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01", "", ""},
		{"zero trace ID", "00-00000000000000000000000000000000-00f067aa0ba902b7-01", "", ""},
		{"upper case", "00-4BF92F3577B34DA6A3CE929D0E0E4736-00f067aa0ba902b7-01", "", ""},
		{"text in the ALB header", "", "Root=1-67891233-abc\nforged=1", ""},
		{"none", "", "", ""},
	}
	for _, tc := range cases {
		if got := traceID(tc.w3c, tc.amzn); got != tc.want {
			t.Errorf("%s: traceID = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// Without a trace from the caller, a new one starts; the request ID is new every time.
func TestRequestIDsAreNew(t *testing.T) {
	gin.SetMode(gin.TestMode)
	out := captureLogs(t, logging.JSON)
	router := newTestRouter(t)
	seen := map[string]bool{}
	for range 3 {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/no-such-endpoint", nil))
		seen[rec.Header().Get("X-Request-Id")] = true
	}
	for _, l := range jsonLines(t, out) {
		trace, _ := l["trace_id"].(string)
		if len(trace) != 32 || seen[trace] {
			t.Errorf("trace_id = %q, want a new one", trace)
		}
		seen[trace] = true
	}
	if len(seen) != 6 {
		t.Errorf("IDs are reused: %v", seen)
	}
}
