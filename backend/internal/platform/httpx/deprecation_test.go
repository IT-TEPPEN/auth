package httpx

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/logging"
)

func TestDeprecatedRouteSaysSoAndIsCounted(t *testing.T) {
	var out bytes.Buffer
	defer slog.SetDefault(slog.Default())
	slog.SetDefault(logging.New(&out, logging.JSON))
	gin.SetMode(gin.TestMode)
	router, groups := New(config.Config{Port: "0"}, nil)
	api := groups.API
	since := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	api.GET("/old", Deprecated(since, "/api/v3/new"), func(c *gin.Context) { c.Status(http.StatusNoContent) })

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/old", nil))

	if got := rec.Header().Get("Deprecation"); got != "@1796688000" {
		t.Errorf("Deprecation = %q", got)
	}
	if got := rec.Header().Get("Link"); got != `</api/v3/new>; rel="successor-version"` {
		t.Errorf("Link = %q", got)
	}
	if rec.Header().Get("Sunset") != "" {
		t.Error("Sunset is set before a removal date is decided")
	}
	found := false
	for _, line := range bytes.Split(bytes.TrimSpace(out.Bytes()), []byte("\n")) {
		var l map[string]any
		if json.Unmarshal(line, &l) == nil && l["deprecated"] == true {
			found = true
			if l["route"] != "/api/old" || l["successor"] != "/api/v3/new" || l["request_id"] == nil {
				t.Errorf("log line = %s", line)
			}
		}
	}
	if !found {
		t.Errorf("no deprecated line in the log:\n%s", out.String())
	}
}
