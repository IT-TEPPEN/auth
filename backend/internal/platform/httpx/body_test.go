package httpx

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// readTestBody reads body as a handler of /api/v3 would, and returns what it read and the answer.
func readTestBody(t *testing.T, body string, read func(*Body) string) (string, int, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v3/things", strings.NewReader(body))
	b, ok := ReadBody(c)
	if !ok {
		return "", w.Code, w.Body.String()
	}
	got := read(b)
	if b.Answered(c) {
		return got, w.Code, w.Body.String()
	}
	return got, 0, ""
}

func TestReadBodyRefusesWhatIsNotOneObject(t *testing.T) {
	for _, body := range []string{"", "null", "[]", `"a"`, "{", `{"a":1} {}`, `{"a":1} x`} {
		_, status, answer := readTestBody(t, body, func(*Body) string { return "" })
		if status != http.StatusBadRequest || !strings.Contains(answer, `"errors":[{"in":"body","field":"","code":"invalid_type"`) {
			t.Errorf("%q: %d %s", body, status, answer)
		}
	}
	_, status, answer := readTestBody(t, `{"a":"`+strings.Repeat("x", MaxBodyBytes)+`"}`, func(*Body) string { return "" })
	if status != http.StatusBadRequest || !strings.Contains(answer, `"code":"too_large"`) {
		t.Errorf("too large: %d %s", status, answer)
	}
}

func TestBodyReadsFields(t *testing.T) {
	got, status, answer := readTestBody(t, `{"name":"a","note":null,"items":[{"name":"b"},{"name":"c","note":"d"}]}`, func(b *Body) string {
		out := []string{b.String("name", true), b.String("note", false), b.String("absent", false)}
		for _, item := range b.Objects("items") {
			out = append(out, item.String("name", true)+"/"+item.String("note", false))
		}
		out = append(out, fmt.Sprint(len(b.Objects("none"))))
		return strings.Join(out, ",")
	})
	if got != "a,,,b/,c/d,0" || status != 0 {
		t.Errorf("got %q, %d %s", got, status, answer)
	}
}

func TestBodyReadsIntegersAndPresence(t *testing.T) {
	got, status, answer := readTestBody(t, `{"n":12,"null":null,"s":""}`, func(b *Body) string {
		return fmt.Sprint(b.Int("n", true), b.Int("absent", false), b.Has("n"), b.Has("null"), b.Has("absent"), b.Has("s"))
	})
	if got != "12 0 true false false true" || status != 0 {
		t.Errorf("got %q, %d %s", got, status, answer)
	}
	_, status, answer = readTestBody(t, `{"f":1.5,"s":"1","big":1e40}`, func(b *Body) string {
		b.Int("f", true)
		b.Int("s", true)
		b.Int("big", true)
		b.Int("missing", true)
		return ""
	})
	for _, want := range []string{`"field":"f","code":"invalid_type"`, `"field":"s","code":"invalid_type"`,
		`"field":"big","code":"invalid_type"`, `"field":"missing","code":"missing"`} {
		if status != http.StatusBadRequest || !strings.Contains(answer, want) {
			t.Errorf("missing %s in %d %s", want, status, answer)
		}
	}
}

func TestBodyReadsBooleans(t *testing.T) {
	got, status, answer := readTestBody(t, `{"yes":true,"no":false}`, func(b *Body) string {
		return fmt.Sprint(b.Bool("yes", true), b.Bool("no", true), b.Bool("absent", false))
	})
	if got != "true false false" || status != 0 {
		t.Errorf("got %q, %d %s", got, status, answer)
	}
	_, status, answer = readTestBody(t, `{"s":"true","n":1}`, func(b *Body) string {
		b.Bool("s", true)
		b.Bool("n", false)
		b.Bool("missing", true)
		return ""
	})
	for _, want := range []string{`"field":"s","code":"invalid_type"`, `"field":"n","code":"invalid_type"`, `"field":"missing","code":"missing"`} {
		if status != http.StatusBadRequest || !strings.Contains(answer, want) {
			t.Errorf("missing %s in %d %s", want, status, answer)
		}
	}
}

func TestBodyAnswersEveryWrongField(t *testing.T) {
	_, status, answer := readTestBody(t, `{"name":1,"items":[{"name":true},"x",{}],"list":{}}`, func(b *Body) string {
		b.String("name", true)
		b.String("missing", true)
		b.String("optional", false)
		for _, item := range b.Objects("items") {
			item.String("name", true)
		}
		b.Objects("list")
		return ""
	})
	for _, want := range []string{
		`{"in":"body","field":"name","code":"invalid_type"`,
		`{"in":"body","field":"missing","code":"missing"`,
		`{"in":"body","field":"items.1","code":"invalid_type"`,
		`{"in":"body","field":"items.0.name","code":"invalid_type"`,
		`{"in":"body","field":"items.2.name","code":"missing"`,
		`{"in":"body","field":"list","code":"invalid_type"`,
	} {
		if !strings.Contains(answer, want) {
			t.Errorf("missing %s in %s", want, answer)
		}
	}
	if status != http.StatusBadRequest || strings.Count(answer, `"in":"body"`) != 6 || !strings.Contains(answer, `"code":"UCM001"`) {
		t.Errorf("%d %s", status, answer)
	}
}

func TestBodyReadsStringsMapsAndTimes(t *testing.T) {
	got, status, answer := readTestBody(t, `{"tags":["a","b"],"fields":{"x":"1"},"at":"2027-01-02T03:04:05+09:00","none":null}`, func(b *Body) string {
		return fmt.Sprintln(b.Strings("tags"), b.Strings("none"), b.StringMap("fields"), len(b.StringMap("none")),
			b.Time("at").UTC().Format(time.RFC3339), b.Time("none") == nil)
	})
	if got != "[a b] [] map[x:1] 0 2027-01-01T18:04:05Z true\n" || status != 0 {
		t.Errorf("got %q, %d %s", got, status, answer)
	}
}

func TestBodyRefusesStringsMapsAndTimesOfTheWrongShape(t *testing.T) {
	_, status, answer := readTestBody(t, `{"tags":["a",1],"list":"a","fields":{"x":1},"map":[],"at":"tomorrow","when":1}`, func(b *Body) string {
		b.Strings("tags")
		b.Strings("list")
		b.StringMap("fields")
		b.StringMap("map")
		b.Time("at")
		b.Time("when")
		return ""
	})
	for _, want := range []string{`"field":"tags.1","code":"invalid_type"`, `"field":"list","code":"invalid_type"`,
		`"field":"fields.x","code":"invalid_type"`, `"field":"map","code":"invalid_type"`,
		`"field":"at","code":"invalid_format"`, `"field":"when","code":"invalid_type"`} {
		if status != http.StatusBadRequest || !strings.Contains(answer, want) {
			t.Errorf("%s: %d %s", want, status, answer)
		}
	}
}
