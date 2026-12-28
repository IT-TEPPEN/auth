package handler

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/platform/logging"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// The request log tells which callers of the open APIs still send nothing.
func TestRequestLogTellsTheCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var out bytes.Buffer
	saved := slog.Default()
	slog.SetDefault(logging.New(&out, logging.JSON))
	t.Cleanup(func() { slog.SetDefault(saved) })

	codec := tokens{
		"valid":   {token: tokenOf(t, "sysuser-batch1", "users:read")},
		"expired": {err: domain.ErrTokenExpired},
		"legacy":  {err: domain.ErrNotStandardToken},
	}
	router, groups := httpx.New(config.Config{Port: "0"}, nil)
	guard := NewBearerGuard(BearerGuardUsecases{
		AuthenticateSystemUserUsecase: app.NewAuthenticateSystemUserUsecase(app.AuthenticateSystemUserDeps{StandardAccessTokenCodecPort: codec, ClientStatusPort: clients{}}),
		AuthorizeOperationUsecase:     app.NewAuthorizeOperationUsecase(),
	})
	answer := func(c *gin.Context) { c.Status(http.StatusOK) }
	groups.API.GET("/open", guard.Allow(app.ReadUsers, LetThrough), answer)
	groups.API.GET("/closed", guard.Allow(app.ReadUsers, NewHandler(Usecases{}).RequireSignIn()), answer)

	for _, tc := range []struct {
		path, authorization, cookie string
		status                      float64
		credentials                 string
	}{
		{"/open", "", "", 200, "none"},
		{"/open", "Bearer legacy", "", 200, "none"},
		{"/open", "", "access_token=anything", 200, "cookie"},
		{"/open", "", "theme=dark", 200, "none"},
		{"/open", "Bearer valid", "", 200, "bearer"},
		{"/open", "Bearer valid", "access_token=anything", 200, "bearer"},
		{"/open", "Bearer expired", "", 401, "bearer"},
		{"/closed", "", "", 401, "none"},
		{"/closed", "", "access_token=anything", 401, "cookie"},
	} {
		out.Reset()
		request := httptest.NewRequest(http.MethodGet, "/api"+tc.path, nil)
		request.Header.Set("Authorization", tc.authorization)
		request.Header.Set("Cookie", tc.cookie)
		router.ServeHTTP(httptest.NewRecorder(), request)
		var line map[string]any
		if err := json.Unmarshal(out.Bytes(), &line); err != nil {
			t.Fatalf("%+v: %v: %s", tc, err, out.Bytes())
		}
		if line["credentials"] != tc.credentials || line["status"] != tc.status {
			t.Errorf("%+v: log = %v", tc, line)
		}
	}
}
