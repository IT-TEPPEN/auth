package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

// The expected responses below are what FastAPI on Starlette answers, which clients rely on.

func serve(h http.Handler, method, path, body string, header map[string]string) *httptest.ResponseRecorder {
	var r *http.Request
	if body != "" {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	for k, v := range header {
		r.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func testApp(t *testing.T, cfg config.Config) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	h, groups := New(cfg, nil)
	api := groups.API
	api.POST("/auth/sign-in", func(c *gin.Context) {
		body, ok := BindBody(c, Field{Name: "email", Required: true}, Field{Name: "password", Required: true})
		if !ok {
			return
		}
		c.JSON(http.StatusCreated, body)
	})
	api.GET("/auth/sign-in", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{}) })
	api.DELETE("/auth/sign-in", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	api.GET("/users/:id", func(c *gin.Context) {
		id, ok := PathInt(c, "id")
		if !ok {
			return
		}
		c.JSON(http.StatusOK, gin.H{"id": id})
	})
	api.GET("/organizations", func(c *gin.Context) { c.JSON(http.StatusOK, []any{}) })
	return h
}

func TestContentTypes(t *testing.T) {
	h := testApp(t, config.Config{})
	if ct := serve(h, "GET", "/api/organizations", "", nil).Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("JSON content type = %q", ct)
	}
	// FastAPI keeps application/json on 204 responses.
	if ct := serve(h, "DELETE", "/api/auth/sign-in", "", nil).Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("204 content type = %q", ct)
	}
}

func TestNotFoundAndMethodNotAllowed(t *testing.T) {
	h := testApp(t, config.Config{})
	for _, path := range []string{"/api/nope", "/nope", "/api"} {
		rec := serve(h, "GET", path, "", nil)
		if rec.Code != 404 || rec.Body.String() != `{"detail":"Not Found"}` {
			t.Errorf("GET %s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
	// Allow names the method of the first route for the path, as FastAPI has one route per method.
	for _, c := range []struct{ method, path, allow string }{
		{"PUT", "/api/auth/sign-in", "GET"},
		{"HEAD", "/api/health-check", "GET"},
		{"DELETE", "/api/organizations", "GET"},
		{"POST", "/docs", "GET, HEAD"},
	} {
		rec := serve(h, c.method, c.path, "", nil)
		if rec.Code != 405 || rec.Header().Get("Allow") != c.allow {
			t.Errorf("%s %s: %d Allow=%q", c.method, c.path, rec.Code, rec.Header().Get("Allow"))
		}
	}
}

func TestTrailingSlashRedirect(t *testing.T) {
	h := testApp(t, config.Config{})
	for _, c := range []struct{ method, path, location string }{
		{"GET", "/api/organizations/?a=1&b=%20", "http://example.com/api/organizations?a=1&b=%20"},
		{"GET", "/api/organizations//", "http://example.com/api/organizations"},
		{"POST", "/api/auth/sign-in/", "http://example.com/api/auth/sign-in"},
		{"GET", "/docs/", "http://example.com/docs"},
	} {
		rec := serve(h, c.method, c.path, "", nil)
		if rec.Code != 307 || rec.Header().Get("Location") != c.location || rec.Body.Len() != 0 {
			t.Errorf("%s %s: %d %q", c.method, c.path, rec.Code, rec.Header().Get("Location"))
		}
	}
}

func TestDocuments(t *testing.T) {
	h := testApp(t, config.Config{})
	rec := serve(h, "GET", "/", "", nil)
	if rec.Code != 307 || rec.Header().Get("Location") != "/docs" {
		t.Errorf("/: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	for path, ct := range map[string]string{
		"/docs": "text/html; charset=utf-8", "/redoc": "text/html; charset=utf-8",
		"/docs/oauth2-redirect": "text/html; charset=utf-8", "/openapi.json": "application/json",
	} {
		rec := serve(h, "GET", path, "", nil)
		if rec.Code != 200 || rec.Header().Get("Content-Type") != ct || rec.Body.Len() == 0 {
			t.Errorf("%s: %d %q", path, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
}

func TestCORSAllOrigins(t *testing.T) {
	h := testApp(t, config.Config{CORSAllowedOrigins: []string{"*"}})
	rec := serve(h, "OPTIONS", "/api/anything", "", map[string]string{
		"Origin": "http://front.example", "Access-Control-Request-Method": "POST", "Access-Control-Request-Headers": "content-type",
	})
	want := map[string]string{
		"Access-Control-Allow-Origin": "http://front.example", "Access-Control-Allow-Credentials": "true",
		"Access-Control-Allow-Methods": "DELETE, GET, HEAD, OPTIONS, PATCH, POST, PUT", "Access-Control-Max-Age": "600",
		"Access-Control-Allow-Headers": "content-type", "Vary": "Origin",
	}
	for k, v := range want {
		if rec.Header().Get(k) != v {
			t.Errorf("preflight %s = %q, want %q", k, rec.Header().Get(k), v)
		}
	}
	if rec.Code != 200 || rec.Body.String() != "OK" {
		t.Errorf("preflight: %d %q", rec.Code, rec.Body.String())
	}
	if rec := serve(h, "OPTIONS", "/api/x", "", map[string]string{"Origin": "http://a", "Access-Control-Request-Method": "TRACE"}); rec.Code != 400 || rec.Body.String() != "Disallowed CORS method" {
		t.Errorf("preflight TRACE: %d %q", rec.Code, rec.Body.String())
	}

	rec = serve(h, "GET", "/api/organizations", "", map[string]string{"Origin": "http://front.example"})
	if rec.Header().Get("Access-Control-Allow-Origin") != "*" || rec.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Errorf("simple: %v", rec.Header())
	}
	rec = serve(h, "GET", "/api/organizations", "", map[string]string{"Origin": "http://front.example", "Cookie": "a=b"})
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://front.example" || rec.Header().Get("Vary") != "Origin" {
		t.Errorf("simple with cookie: %v", rec.Header())
	}
	if rec := serve(h, "GET", "/api/organizations", "", nil); rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("no CORS headers without Origin")
	}
}

func TestCORSListedOrigins(t *testing.T) {
	h := testApp(t, config.Config{CORSAllowedOrigins: []string{"https://app1.example.com"}})
	rec := serve(h, "GET", "/api/organizations", "", map[string]string{"Origin": "https://app1.example.com"})
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://app1.example.com" || rec.Header().Get("Vary") != "Origin" {
		t.Errorf("listed origin: %v", rec.Header())
	}
	rec = serve(h, "GET", "/api/organizations", "", map[string]string{"Origin": "https://evil.example.com"})
	if rec.Header().Get("Access-Control-Allow-Origin") != "" || rec.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Errorf("other origin: %v", rec.Header())
	}
	rec = serve(h, "OPTIONS", "/api/x", "", map[string]string{"Origin": "https://evil.example.com", "Access-Control-Request-Method": "TRACE"})
	if rec.Code != 400 || rec.Body.String() != "Disallowed CORS origin, method" || rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("preflight from another origin: %d %q", rec.Code, rec.Body.String())
	}
}

func TestRequestBody(t *testing.T) {
	h := testApp(t, config.Config{})
	for _, c := range []struct {
		name, body, contentType string
		status                  int
		want                    string
	}{
		{"missing", "", "", 422, `{"detail":[{"input":null,"loc":["body"],"msg":"Field required","type":"missing"}]}`},
		{"null", "null", "application/json", 422, `{"detail":[{"input":null,"loc":["body"],"msg":"Field required","type":"missing"}]}`},
		{"invalid JSON", `{"email": `, "application/json", 422,
			`{"detail":[{"ctx":{"error":"Expecting value"},"input":{},"loc":["body",10],"msg":"JSON decode error","type":"json_invalid"}]}`},
		{"not an object", `["a", 1.0, 2]`, "application/json", 422,
			`{"detail":[{"input":["a",1.0,2],"loc":["body"],"msg":"Input should be a valid dictionary or object to extract fields from","type":"model_attributes_type"}]}`},
		{"not JSON content", `{"email":"a","password":"b"}`, "text/plain", 422,
			`{"detail":[{"input":"{\"email\":\"a\",\"password\":\"b\"}","loc":["body"],"msg":"Input should be a valid dictionary or object to extract fields from","type":"model_attributes_type"}]}`},
		{"missing field keeps the key order", `{"z": 1, "email": "a"}`, "application/json", 422,
			`{"detail":[{"input":{"z":1,"email":"a"},"loc":["body","password"],"msg":"Field required","type":"missing"}]}`},
		{"not text", "\xff{", "application/json", 400, `{"detail":"There was an error parsing the body"}`},
		{"+json", `{"email":"a","password":"b"}`, "application/merge-patch+json", 201, `{"email":"a","password":"b"}`},
		{"no content type", `{"email":"a","password":"b"}`, "", 201, `{"email":"a","password":"b"}`},
	} {
		header := map[string]string{}
		if c.contentType != "" {
			header["Content-Type"] = c.contentType
		}
		rec := serve(h, "POST", "/api/auth/sign-in", c.body, header)
		if rec.Code != c.status || rec.Body.String() != c.want {
			t.Errorf("%s: %d %s\n want %d %s", c.name, rec.Code, rec.Body.String(), c.status, c.want)
		}
	}
}

func TestPathIntIsLax(t *testing.T) {
	h := testApp(t, config.Config{})
	for path, want := range map[string]string{
		"/api/users/1": `{"id":1}`, "/api/users/%201%20": `{"id":1}`, "/api/users/1.0": `{"id":1}`, "/api/users/+1": `{"id":1}`,
		"/api/users/1_0": `{"id":10}`, "/api/users/99999999999999999999": `{"id":9223372036854775807}`,
	} {
		if rec := serve(h, "GET", path, "", nil); rec.Code != 200 || rec.Body.String() != want {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
	for _, path := range []string{"/api/users/1.5", "/api/users/1__0", "/api/users/0x1", "/api/users/1e3"} {
		if rec := serve(h, "GET", path, "", nil); rec.Code != 422 {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestServerErrorIsPlainWithoutCORS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, groups := New(config.Config{}, nil)
	api := groups.API
	api.GET("/organizations", func(c *gin.Context) { panic("boom") })
	rec := serve(h, "GET", "/api/organizations", "", map[string]string{"Origin": "http://a"})
	if rec.Code != 500 || rec.Body.String() != "Internal Server Error" || rec.Header().Get("Content-Type") != "text/plain; charset=utf-8" ||
		rec.Header().Get("Access-Control-Allow-Origin") != "" || rec.Header().Get(noCORSHeader) != "" {
		t.Errorf("%d %q %v", rec.Code, rec.Body.String(), rec.Header())
	}
}

func TestCookies(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	SetCookie(c, "access_token", "abc", timeZero)
	DeleteCookie(c, "refresh_token")
	got := rec.Header().Values("Set-Cookie")
	if got[0] != "access_token=abc; HttpOnly; Path=/; SameSite=lax" {
		t.Errorf("set: %q", got[0])
	}
	if !strings.HasPrefix(got[1], `refresh_token=""; expires=`) || !strings.HasSuffix(got[1], " GMT; Max-Age=0; Path=/; SameSite=lax") {
		t.Errorf("delete: %q", got[1])
	}
}

var timeZero = time.Time{}

func TestTimestampIsPydantic(t *testing.T) {
	for in, want := range map[time.Time]string{
		time.Date(2026, 1, 1, 0, 0, 5, 0, time.UTC):                        "2026-01-01T00:00:05Z",
		time.Date(2026, 1, 1, 0, 0, 5, 120_000_000, time.UTC):              "2026-01-01T00:00:05.120000Z",
		time.Date(2026, 1, 1, 0, 0, 5, 5_000, time.UTC):                    "2026-01-01T00:00:05.000005Z",
		time.Date(2026, 1, 1, 9, 0, 5, 999, time.FixedZone("JST", 9*3600)): "2026-01-01T00:00:05Z",
	} {
		if got := Timestamp(in); got != want {
			t.Errorf("Timestamp(%v) = %q, want %q", in, got, want)
		}
	}
}
