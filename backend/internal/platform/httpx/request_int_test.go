package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func bind(t *testing.T, body string, fields ...Field) (*httptest.ResponseRecorder, map[string]*string, bool) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	v, ok := BindBody(c, fields...)
	return rec, v, ok
}

func TestBindBodyInt(t *testing.T) {
	for body, want := range map[string]int64{`{"n": 5}`: 5, `{"n": 5.0}`: 5, `{"n": "7"}`: 7} {
		_, v, ok := bind(t, body, Field{Name: "n", Required: true, Int: true})
		if !ok || IntValue(v, "n") == nil || *IntValue(v, "n") != want {
			t.Errorf("%s: ok=%v v=%v", body, ok, IntValue(v, "n"))
		}
	}
	for body, typ := range map[string]string{`{"n": 1.5}`: "int_from_float", `{"n": "x"}`: "int_parsing", `{"n": []}`: "int_type"} {
		rec, _, ok := bind(t, body, Field{Name: "n", Required: true, Int: true})
		if ok || rec.Code != 422 || !strings.Contains(rec.Body.String(), typ) {
			t.Errorf("%s: %d %s", body, rec.Code, rec.Body.String())
		}
	}
	_, v, ok := bind(t, `{"n": null}`, Field{Name: "n", Nullable: true, Int: true})
	if !ok || IntValue(v, "n") != nil {
		t.Errorf("null: ok=%v", ok)
	}
}

func TestPathFlag(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x/:flag", func(c *gin.Context) {
		if v, ok := PathFlag(c, "flag"); ok {
			c.JSON(200, gin.H{"flag": v})
		}
	})
	for path, want := range map[string]string{"/x/0": `{"flag":false}`, "/x/1": `{"flag":true}`} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != 200 || rec.Body.String() != want {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
	for _, raw := range []string{"2", "-1", "abc", "true"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x/"+raw, nil))
		want := `{"detail":[{"ctx":{"expected":"0 or 1"},"input":"` + raw +
			`","loc":["path","flag"],"msg":"Input should be 0 or 1","type":"literal_error"}]}`
		if rec.Code != 422 || rec.Body.String() != want {
			t.Errorf("%s: %d %s", raw, rec.Code, rec.Body.String())
		}
	}
}

func TestPathAndQueryParsing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x/:id", func(c *gin.Context) {
		id, ok := PathInt(c, "id")
		if !ok {
			return
		}
		ids, ok := QueryInts(c, "user_id")
		if !ok {
			return
		}
		b, ok := QueryBool(c, "flag")
		if !ok {
			return
		}
		c.JSON(200, gin.H{"id": id, "ids": ids, "flag": b})
	})
	cases := map[string]int{
		"/x/3?user_id=1&user_id=2&flag=yes": 200,
		"/x/abc":                            422,
		"/x/3?user_id=a":                    422,
		"/x/3?flag=maybe":                   422,
	}
	for path, want := range cases {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
}
