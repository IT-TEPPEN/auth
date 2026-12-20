package httpx

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

var errForTest = errors.New("not allowed")

func newV3TestRouter(t *testing.T) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router, groups := New(config.Config{Port: "0"}, nil)
	api := groups.API
	codes := []ErrorCode{{Err: errForTest, Status: http.StatusConflict, Code: "UXX001", Message: "重複しています。"}}
	for _, g := range []*gin.RouterGroup{api, api.Group("/v3")} {
		g.GET("/things/:id", func(c *gin.Context) { WriteError(c, errForTest, codes) })
		g.DELETE("/things/:id", func(c *gin.Context) { WriteError(c, errors.New("db down"), codes) })
		g.POST("/things", func(c *gin.Context) { panic("boom") })
	}
	api.Group("/v3").GET("/inputs", func(c *gin.Context) {
		WriteInputErrors(c, []InputError{
			{In: "query", Field: "from", Code: InputInvalidFormat, Message: "日時の形式が違います。"},
			{In: "query", Field: "result", Code: InputNotOneOf, Message: "決まった値を指定してください。"},
		})
	})
	return router
}

func serveV3(t *testing.T, h http.Handler, method, path string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	return rec, body
}

func TestV3AnswersProblems(t *testing.T) {
	h := newV3TestRouter(t)
	for _, tc := range []struct {
		method, path string
		status       int
		code, detail string
	}{
		{"GET", "/api/v3/things/1", http.StatusConflict, "UXX001", "重複しています。"},
		{"DELETE", "/api/v3/things/1", http.StatusInternalServerError, "UCM004", "サーバーでエラーが起きました。"},
		{"POST", "/api/v3/things", http.StatusInternalServerError, "UCM004", "サーバーでエラーが起きました。"},
		{"GET", "/api/v3/nothing", http.StatusNotFound, "UCM002", "API が見つかりません。"},
		{"GET", "/api/v3", http.StatusNotFound, "UCM002", "API が見つかりません。"},
		{"GET", "/api/v3/things/1/", http.StatusNotFound, "UCM002", "API が見つかりません。"},
		{"PUT", "/api/v3/things/1", http.StatusMethodNotAllowed, "UCM003", "このメソッドは使えません。"},
		{"GET", "/api/v3/inputs", http.StatusBadRequest, "UCM001", "入力に誤りがあります。"},
	} {
		rec, body := serveV3(t, h, tc.method, tc.path)
		name := tc.method + " " + tc.path
		if rec.Code != tc.status {
			t.Errorf("%s: status = %d, want %d (%s)", name, rec.Code, tc.status, rec.Body)
			continue
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
			t.Errorf("%s: Content-Type = %q", name, ct)
		}
		want := map[string]any{"type": "about:blank", "title": http.StatusText(tc.status), "status": float64(tc.status),
			"code": tc.code, "detail": tc.detail, "request_id": rec.Header().Get("X-Request-Id")}
		for k, v := range want {
			if body[k] != v {
				t.Errorf("%s: %s = %v, want %v", name, k, body[k], v)
			}
		}
		if _, has := body["errors"]; has != (tc.code == "UCM001") {
			t.Errorf("%s: errors = %v", name, body["errors"])
		}
	}
}

func TestV3MethodNotAllowedListsTheMethods(t *testing.T) {
	rec, _ := serveV3(t, newV3TestRouter(t), "PUT", "/api/v3/things/1")
	if got := rec.Header().Get("Allow"); got != "DELETE, GET" {
		t.Errorf("Allow = %q, want %q", got, "DELETE, GET")
	}
}

func TestV3InputErrorsKeepEveryField(t *testing.T) {
	_, body := serveV3(t, newV3TestRouter(t), "GET", "/api/v3/inputs")
	errs, _ := body["errors"].([]any)
	if len(errs) != 2 {
		t.Fatalf("errors = %v, want 2", body["errors"])
	}
	first, _ := errs[0].(map[string]any)
	want := map[string]any{"in": "query", "field": "from", "code": "invalid_format", "message": "日時の形式が違います。"}
	for k, v := range want {
		if first[k] != v {
			t.Errorf("errors[0].%s = %v, want %v", k, first[k], v)
		}
	}
}

// The paths outside /api/v3 keep the shapes of the current API.
func TestOtherPathsKeepTheirShape(t *testing.T) {
	h := newV3TestRouter(t)
	if rec, body := serveV3(t, h, "GET", "/api/things/1"); rec.Code != http.StatusConflict || body["detail"] != "[UXX001] 重複しています。" {
		t.Errorf("GET /api/things/1 = %d %s", rec.Code, rec.Body)
	}
	if rec, _ := serveV3(t, h, "DELETE", "/api/things/1"); rec.Code != http.StatusInternalServerError || rec.Body.String() != "Internal Server Error" {
		t.Errorf("DELETE /api/things/1 = %d %q", rec.Code, rec.Body)
	}
	if rec, body := serveV3(t, h, "GET", "/api/nothing"); rec.Code != http.StatusNotFound || body["detail"] != "Not Found" {
		t.Errorf("GET /api/nothing = %d %s", rec.Code, rec.Body)
	}
}

func TestCursorRoundTrip(t *testing.T) {
	c := EncodeCursor("b1:42")
	if got, ok := DecodeCursor(c); !ok || got != "b1:42" {
		t.Errorf("DecodeCursor(%q) = %q, %v", c, got, ok)
	}
	if _, ok := DecodeCursor("not base64!"); ok {
		t.Error("DecodeCursor accepted a cursor it did not make")
	}
}

func TestV3DocumentIsServed(t *testing.T) {
	rec, body := serveV3(t, newV3TestRouter(t), "GET", "/api/v3/openapi.json")
	if rec.Code != http.StatusOK || body["openapi"] != "3.1.0" {
		t.Errorf("GET /api/v3/openapi.json = %d, openapi = %v", rec.Code, body["openapi"])
	}
}
