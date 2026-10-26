package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

func newTestRouter(t *testing.T) *gin.Engine {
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
