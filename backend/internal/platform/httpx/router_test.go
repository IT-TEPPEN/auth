package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router, _ := New(config.Config{Port: "0"})
	return router
}

func get(t *testing.T, router http.Handler, path string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	var body map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("レスポンスが JSON ではありません: %v (%q)", err, rec.Body.String())
		}
	}
	return rec, body
}

func TestHealthCheck(t *testing.T) {
	rec, body := get(t, newTestRouter(t), "/api/health-check")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if _, ok := body["message"]; !ok {
		t.Fatalf("message がありません: %v", body)
	}
}

func TestUnknownAPIPathReturnsJSON404(t *testing.T) {
	rec, body := get(t, newTestRouter(t), "/api/no-such-endpoint")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if body["detail"] != "Not Found" {
		t.Fatalf("detail = %v, want %q", body["detail"], "Not Found")
	}
}

func TestWrongMethodReturnsJSON405(t *testing.T) {
	router := newTestRouter(t)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/health-check", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestRequestCancellationReachesHandlerContext(t *testing.T) {
	router, api := New(config.Config{Port: "0"})
	var got error
	api.GET("/probe", func(c *gin.Context) {
		var ctx context.Context = c // what handlers pass to use cases
		select {
		case <-ctx.Done():
			got = ctx.Err()
		case <-time.After(time.Second):
		}
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/api/probe", nil).WithContext(ctx)
	router.ServeHTTP(httptest.NewRecorder(), req)

	if got != context.Canceled {
		t.Errorf("ctx.Err() = %v, want context.Canceled", got)
	}
}

// Load balancers call the health checks every few seconds; their lines would bury the rest.
func TestHealthChecksAreNotLogged(t *testing.T) {
	var logs bytes.Buffer
	defer func(w io.Writer) { gin.DefaultWriter = w }(gin.DefaultWriter)
	gin.DefaultWriter = &logs
	router := newTestRouter(t)

	for _, path := range []string{"/api/health-check", "/health"} {
		if rec, _ := get(t, router, path); rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d", path, rec.Code)
		}
	}
	if logs.Len() != 0 {
		t.Errorf("health checks were logged:\n%s", logs.String())
	}

	get(t, router, "/api/no-such-endpoint")
	if !strings.Contains(logs.String(), "/api/no-such-endpoint") {
		t.Errorf("other requests are no longer logged:\n%s", logs.String())
	}
}
