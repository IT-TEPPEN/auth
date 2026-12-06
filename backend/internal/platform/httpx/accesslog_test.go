package httpx

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

func TestRequestLogLeavesOutQueryString(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var out bytes.Buffer
	saved := gin.DefaultWriter
	gin.DefaultWriter = &out
	t.Cleanup(func() { gin.DefaultWriter = saved })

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
	for _, want := range []string{`"/api/users/:id"`, `"/vaildate-password-reset-code"`, `"/api/no-such-endpoint"`} {
		if !strings.Contains(log, want) {
			t.Errorf("the log lacks %s:\n%s", want, log)
		}
	}
	if n := strings.Count(log, "\n"); n != 3 {
		t.Errorf("log lines = %d, want 3:\n%s", n, log)
	}
}
