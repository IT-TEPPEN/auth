package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/config"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

type auditLog struct{ events []audit.Event }

func (l *auditLog) Record(_ context.Context, e audit.Event) error {
	l.events = append(l.events, e)
	return nil
}

// tokens answers each raw token as the codec would.
type tokens map[string]struct {
	token domain.StandardAccessToken
	err   error
}

func (t tokens) Verify(_ context.Context, raw string, _ domain.ResourceAudience) (domain.StandardAccessToken, error) {
	if raw == "" {
		return domain.StandardAccessToken{}, domain.ErrTokenMissing
	}
	return t[raw].token, t[raw].err
}

func (tokens) Issue(context.Context, domain.StandardAccessToken) (string, error) {
	return "", errors.New("not used")
}

// clients are all active but the stopped ones.
type clients struct{ stopped string }

func (c clients) IsActive(_ context.Context, id domain.ClientID) (bool, error) {
	return id.String() != c.stopped, nil
}

func tokenOf(t *testing.T, sub, scopes string) domain.StandardAccessToken {
	t.Helper()
	subject, err1 := domain.ParseTokenSubject(sub)
	client, err2 := domain.NewClientID("app-expenses1")
	audience, err3 := domain.NewResourceAudience("https://auth.example.internal/api")
	set, err4 := domain.ParseScopeSet(scopes)
	id, err5 := domain.NewTokenID("jti-1")
	lifetime, err6 := domain.NewAccessTokenLifetime(time.Hour)
	token, err7 := domain.NewStandardAccessToken(domain.StandardAccessTokenClaims{
		Subject: subject, Client: client, Audience: audience, Scopes: set, ID: id, IssuedAt: time.Now(), Lifetime: lifetime,
	})
	if err := errors.Join(err1, err2, err3, err4, err5, err6, err7); err != nil {
		t.Fatal(err)
	}
	return token
}

func TestBearerGuard(t *testing.T) {
	gin.SetMode(gin.TestMode)
	codec := tokens{
		"reads-users": {token: tokenOf(t, "sysuser-batch1", "users:read")},
		"reads-sites": {token: tokenOf(t, "sysuser-batch1", "sites:read")},
		"no-scope":    {token: tokenOf(t, "sysuser-batch1", "")},
		"of-a-person": {token: tokenOf(t, "7", "users:read")},
		"legacy":      {err: domain.ErrNotStandardToken},
		"expired":     {err: domain.ErrTokenExpired},
		"for-another": {err: domain.ErrTokenAudience},
		"forged":      {err: domain.ErrTokenInvalid},
		"no-keys":     {err: errors.New("keys not loaded")},
	}
	log := &auditLog{}
	router, groups := httpx.New(config.Config{Port: "0"}, log)
	guard := NewBearerGuard(BearerGuardUsecases{
		AuthenticateSystemUserUsecase: app.NewAuthenticateSystemUserUsecase(app.AuthenticateSystemUserDeps{StandardAccessTokenCodecPort: codec, ClientStatusPort: clients{}}),
		AuthorizeOperationUsecase:     app.NewAuthorizeOperationUsecase(),
	})
	who := func(c *gin.Context) {
		c.String(http.StatusOK, httpx.PrincipalOf(c).Type()+" "+httpx.PrincipalOf(c).ID())
	}
	groups.API.GET("/open", guard.Allow(app.ReadUsers, LetThrough), who)
	groups.API.GET("/closed", guard.Allow(app.ReadUsers, func(c *gin.Context) { c.AbortWithStatus(http.StatusTeapot) }), who)

	const (
		invalidToken = `Bearer error="invalid_token"`
		noScope      = `Bearer error="insufficient_scope", scope="users:read"`
		badToken     = `{"detail":"[UTK201] Access Tokenが不正です。"}`
		noScopeBody  = `{"detail":"[UTK402] Access Tokenに必要なスコープがありません。"}`
	)
	for _, tc := range []struct {
		path, authorization string
		status              int
		challenge, body     string
		denied              bool
	}{
		{path: "/open", status: 200, body: "anonymous "},
		{path: "/open", authorization: "Bearer legacy", status: 200, body: "anonymous "},
		{path: "/open", authorization: "Bearer ", status: 200, body: "anonymous "},
		{path: "/open", authorization: "Basic reads-users", status: 200, body: "anonymous "},
		{path: "/closed", status: http.StatusTeapot},
		{path: "/closed", authorization: "Bearer legacy", status: http.StatusTeapot},
		{path: "/open", authorization: "Bearer reads-users", status: 200, body: "system_user sysuser-batch1"},
		{path: "/closed", authorization: "bearer  reads-users", status: 200, body: "system_user sysuser-batch1"},
		{path: "/open", authorization: "Bearer reads-sites", status: 403, challenge: noScope, body: noScopeBody, denied: true},
		{path: "/closed", authorization: "Bearer no-scope", status: 403, challenge: noScope, body: noScopeBody, denied: true},
		{path: "/open", authorization: "Bearer of-a-person", status: 401, challenge: invalidToken, body: badToken},
		{path: "/open", authorization: "Bearer for-another", status: 401, challenge: invalidToken, body: badToken},
		{path: "/closed", authorization: "Bearer forged", status: 401, challenge: invalidToken, body: badToken},
		{path: "/open", authorization: "Bearer expired", status: 401, challenge: invalidToken, body: `{"detail":"[UTK202] Access Tokenの期限が切れています。"}`},
		// The server cannot check the token: not the caller's fault.
		{path: "/open", authorization: "Bearer no-keys", status: 500},
	} {
		log.events = nil
		request := httptest.NewRequest(http.MethodGet, "/api"+tc.path, nil)
		if tc.authorization != "" {
			request.Header.Set("Authorization", tc.authorization)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, request)
		name := tc.path + " " + tc.authorization
		if rec.Code != tc.status || rec.Header().Get("WWW-Authenticate") != tc.challenge || (tc.status != 500 && rec.Body.String() != tc.body) {
			t.Errorf("%s = %d %q %s", name, rec.Code, rec.Header().Get("WWW-Authenticate"), rec.Body)
		}
		if tc.denied != (len(log.events) == 1) || len(log.events) > 1 {
			t.Errorf("%s: events = %+v", name, log.events)
			continue
		}
		if tc.denied {
			e := log.events[0]
			if e.Actor != (audit.Actor{Type: audit.SystemUser, ID: "sysuser-batch1"}) || e.Action != "users:read" || e.Result != audit.Denied || e.Validate() != nil {
				t.Errorf("%s: event = %+v (%v)", name, e, e.Validate())
			}
		}
	}
}

// Require answers a call without a standard-format token with the challenge; a refusal of taking out
// secrets is recorded as secrets:take_out, though the scope is secrets:read (ADR-016 §10).
func TestBearerGuardRequiresATokenToTakeOutSecrets(t *testing.T) {
	gin.SetMode(gin.TestMode)
	codec := tokens{
		"takes-out": {token: tokenOf(t, "sysuser-batch1", "secrets:read")},
		"no-scope":  {token: tokenOf(t, "sysuser-batch1", "users:read")},
		"legacy":    {err: domain.ErrNotStandardToken},
	}
	log := &auditLog{}
	router, groups := httpx.New(config.Config{Port: "0"}, log)
	guard := NewBearerGuard(BearerGuardUsecases{
		AuthenticateSystemUserUsecase: app.NewAuthenticateSystemUserUsecase(app.AuthenticateSystemUserDeps{StandardAccessTokenCodecPort: codec, ClientStatusPort: clients{}}),
		AuthorizeOperationUsecase:     app.NewAuthorizeOperationUsecase(),
	})
	groups.API.POST("/take-out", guard.Require(app.TakeOutSecrets), func(c *gin.Context) { c.String(http.StatusOK, httpx.PrincipalOf(c).ID()) })

	const missing = `{"detail":"[UTK203] 標準形式の Access Token が要ります。"}`
	for _, tc := range []struct {
		authorization   string
		status          int
		challenge, body string
	}{
		{"", 401, `Bearer`, missing},
		{"Bearer legacy", 401, `Bearer`, missing},
		{"Bearer takes-out", 200, "", "sysuser-batch1"},
		{"Bearer no-scope", 403, `Bearer error="insufficient_scope", scope="secrets:read"`, `{"detail":"[UTK402] Access Tokenに必要なスコープがありません。"}`},
	} {
		log.events = nil
		request := httptest.NewRequest(http.MethodPost, "/api/take-out", nil)
		if tc.authorization != "" {
			request.Header.Set("Authorization", tc.authorization)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, request)
		if rec.Code != tc.status || rec.Header().Get("WWW-Authenticate") != tc.challenge || rec.Body.String() != tc.body {
			t.Errorf("%q = %d %q %s", tc.authorization, rec.Code, rec.Header().Get("WWW-Authenticate"), rec.Body)
		}
		if tc.status == 403 && (len(log.events) != 1 || log.events[0].Action != "secrets:take_out") {
			t.Errorf("%q: events = %+v", tc.authorization, log.events)
		}
	}
}
