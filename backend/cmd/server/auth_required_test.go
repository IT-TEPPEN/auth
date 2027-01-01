package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
	sessionhttp "github.com/IT-TEPPEN/auth/internal/session/httpapi"
	sessioninfra "github.com/IT-TEPPEN/auth/internal/session/infra"
)

// openRoutes are the only routes that take no authentication with API_AUTH_REQUIRED on (ADR-010 §3).
var openRoutes = map[string]bool{
	// The documents and health checks.
	"GET /":                     true,
	"GET /docs":                 true,
	"HEAD /docs":                true,
	"GET /docs/oauth2-redirect": true, "HEAD /docs/oauth2-redirect": true,
	"GET /redoc":               true,
	"HEAD /redoc":              true,
	"GET /openapi.json":        true,
	"HEAD /openapi.json":       true,
	"GET /api/v3/openapi.json": true,
	"GET /health":              true,
	"GET /api/health-check":    true,
	// What other applications need to verify tokens and find this server.
	"GET /api/tokens/jwks":                  true,
	"GET /.well-known/jwks.json":            true,
	"GET /.well-known/openid-configuration": true,
	// Signing up and in, and setting a password again.
	"POST /api/auth/sign-up":                 true,
	"POST /api/auth/sign-in":                 true,
	"POST /api/auth/reset-password-send-url": true,
	"GET /api/auth/validate-code":            true,
	"POST /api/auth/reset-password":          true,
	// These check the refresh token or the assertion in the request themselves.
	"POST /api/auth/refresh":  true,
	"POST /oauth2/key-status": true,
	"POST /oauth2/token":      true,
	"POST /oauth2/introspect": true,
	// An app sends the browser here; the user signs in on the way if needed.
	"GET /oauth2/authorize":          true,
	"POST /oauth2/authorize":         true,
	"GET /oauth2/authorize/callback": true,
	// An app sends the browser here with the ID token it got, which proves the request.
	"GET /oauth2/logout": true,
}

type noLegacyToken struct {
	sessionapp.LegacyAccessTokenCodecPort
}

func (noLegacyToken) Decode(context.Context, string, *sessiondomain.Audience) (map[string]any, error) {
	return nil, sessiondomain.ErrTokenMissing
}

func TestEveryOtherRouteNeedsAuthentication(t *testing.T) {
	codec, err := sessioninfra.NewStandardAccessTokens(sessioninfra.NewSigningKeyCache(nil, sessiondomain.StandardAccessTokenKeys, nil), "https://auth.example.internal")
	if err != nil {
		t.Fatal(err)
	}
	cfg := everySwitchOn
	cfg.APIAuthRequired = true
	// A route that asks for no authentication reaches a use case, which is nil here, and answers 500.
	router := newRouter(cfg, services{
		sessionHTTPUsecases: sessionhttp.Usecases{
			AuthenticateUsecase: sessionapp.NewAuthenticateUsecase(sessionapp.AuthenticateDeps{LegacyAccessTokenCodecPort: noLegacyToken{}}),
		},
		bearerGuardUsecases: sessionhttp.BearerGuardUsecases{
			AuthenticateSystemUserUsecase: sessionapp.NewAuthenticateSystemUserUsecase(sessionapp.AuthenticateSystemUserDeps{StandardAccessTokenCodecPort: codec}),
		},
		secretsBearerGuardUsecases: sessionhttp.BearerGuardUsecases{
			AuthenticateSystemUserUsecase: sessionapp.NewAuthenticateSystemUserUsecase(sessionapp.AuthenticateSystemUserDeps{StandardAccessTokenCodecPort: codec}),
		},
	})
	served := map[string]bool{}
	for _, route := range httpx.Routes(router) {
		served[route] = true
		method, path, _ := strings.Cut(route, " ")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader("{}")))
		// FastAPI answers 403 where a Bearer token is missing (GET /api/auth/sign-in-from-token).
		refused := rec.Code == http.StatusUnauthorized || rec.Code == http.StatusForbidden
		if refused == openRoutes[route] {
			t.Errorf("%s without authentication = %d", route, rec.Code)
		}
	}
	for route := range openRoutes {
		if !served[route] {
			t.Errorf("%s is not served", route)
		}
	}
}
