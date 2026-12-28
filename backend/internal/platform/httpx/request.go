package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ErrorCode maps an error to its answer in the current API: status, code and message.
type ErrorCode struct {
	Err     error
	Status  int
	Code    string
	Message string
}

// WriteError responds "[code] message", or a problem with the same code and message under /api/v3
// (ADR-018), or 500 if err has no mapping. A 403 is recorded in the audit log when the use case
// refused with audit.Deny.
func WriteError(c *gin.Context, err error, codes []ErrorCode) {
	for _, e := range codes {
		if errors.Is(err, e.Err) {
			if e.Status == http.StatusForbidden {
				recordDenial(c, err)
			}
			if isV3(c) {
				writeProblem(c, e.Status, e.Code, e.Message, nil)
				return
			}
			c.AbortWithStatusJSON(e.Status, gin.H{"detail": fmt.Sprintf("[%s] %s", e.Code, e.Message)})
			return
		}
	}
	slog.ErrorContext(c, "内部エラー", slog.String("method", c.Request.Method), slog.String("route", c.FullPath()), slog.Any("error", err))
	writeServerError(c)
}

type Field struct {
	Name     string
	Required bool // 422 if missing
	Nullable bool // null allowed
	Int      bool // an integer (pydantic's lax int) instead of a string; read it with IntValue
	Bool     bool // a boolean (pydantic's lax bool); read it with BoolValue
	List     bool // a list of strings; read it with ListValue
}

// BindBody validates the JSON body with FastAPI's rules and responds with FastAPI's 422 format on failure.
// Every body of the current API is required: an empty body (or JSON null) is a missing body.
func BindBody(c *gin.Context, fields ...Field) (map[string]*string, bool) {
	var body parsedBody
	if v, ok := c.Get(bodyKey); ok {
		body = v.(parsedBody)
	} else if body, ok = parseRequestBody(c); !ok {
		return nil, false
	}
	if body.missing {
		Unprocessable(c, []gin.H{{"type": "missing", "loc": []any{"body"}, "msg": "Field required", "input": nil}})
		return nil, false
	}
	obj, ok := body.value.(*pyObject)
	if !ok {
		Unprocessable(c, []gin.H{{"type": "model_attributes_type", "loc": []any{"body"},
			"msg": "Input should be a valid dictionary or object to extract fields from", "input": body.value}})
		return nil, false
	}

	values := map[string]*string{}
	var problems []gin.H
	for _, f := range fields {
		v, present := obj.get(f.Name)
		switch {
		case !present:
			if f.Required {
				problems = append(problems, gin.H{"type": "missing", "loc": []any{"body", f.Name}, "msg": "Field required", "input": obj})
			}
		case v == nil:
			if !f.Nullable {
				problem := typeProblem(f, nil)
				problem["loc"] = []any{"body", f.Name}
				problems = append(problems, problem)
			}
		case f.List:
			list, listProblems := stringList(f.Name, v)
			if listProblems != nil {
				problems = append(problems, listProblems...)
				continue
			}
			encoded, _ := json.Marshal(list)
			s := string(encoded)
			values[f.Name] = &s
		case f.Bool:
			b, problem := laxBool(v)
			if problem != nil {
				problem["loc"] = []any{"body", f.Name}
				problems = append(problems, problem)
				continue
			}
			s := strconv.FormatBool(b)
			values[f.Name] = &s
		case f.Int:
			n, problem := laxInt(v)
			if problem != nil {
				problem["loc"] = []any{"body", f.Name}
				problems = append(problems, problem)
				continue
			}
			s := strconv.FormatInt(n, 10)
			values[f.Name] = &s
		default:
			s, ok := v.(string)
			if !ok {
				problems = append(problems, gin.H{"type": "string_type", "loc": []any{"body", f.Name}, "msg": "Input should be a valid string", "input": v})
				continue
			}
			values[f.Name] = &s
		}
	}
	if len(problems) > 0 {
		Unprocessable(c, problems)
		return nil, false
	}
	return values, true
}

func readAll(c *gin.Context) ([]byte, error) {
	if c.Request.Body == nil {
		return nil, nil
	}
	return io.ReadAll(c.Request.Body)
}

func Unprocessable(c *gin.Context, detail []gin.H) {
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"detail": detail})
}

// Value is for required fields after BindBody.
func Value(v map[string]*string, name string) string {
	if p := v[name]; p != nil {
		return *p
	}
	return ""
}

// SetCookie writes the cookie as Starlette's set_cookie(httponly=True) does (docs/follow-ups.md).
// A zero expires makes a session cookie. Values are tokens, which need no quoting.
func SetCookie(c *gin.Context, name, value string, expires time.Time) {
	cookie := name + "=" + value
	if !expires.IsZero() {
		cookie += "; expires=" + expires.UTC().Format(http.TimeFormat)
	}
	c.Writer.Header().Add("Set-Cookie", cookie+"; HttpOnly; Path=/; SameSite=lax")
}

// DeleteCookie writes Starlette's delete_cookie: an empty value that expires now (without HttpOnly).
func DeleteCookie(c *gin.Context, name string) {
	c.Writer.Header().Add("Set-Cookie", DeletedCookie(name))
}

// DeletedCookie is the Set-Cookie value that DeleteCookie adds, for a response written elsewhere.
func DeletedCookie(name string) string {
	return name + `=""; expires=` + time.Now().UTC().Format(http.TimeFormat) + "; Max-Age=0; Path=/; SameSite=lax"
}

func Cookie(c *gin.Context, name string) string {
	v, err := c.Cookie(name)
	if err != nil {
		return ""
	}
	return v
}

// Origin uses X-Forwarded-For (or the peer address) and User-Agent.
func Origin(c *gin.Context) (ip, userAgent string) {
	ip = c.GetHeader("X-Forwarded-For")
	if ip == "" {
		ip = c.RemoteIP()
	}
	return ip, c.GetHeader("User-Agent")
}

// typeProblem is pydantic's error for a value of the wrong type (null included).
func typeProblem(f Field, v any) gin.H {
	switch {
	case f.List:
		return gin.H{"type": "list_type", "msg": "Input should be a valid list", "input": v}
	case f.Bool:
		return gin.H{"type": "bool_type", "msg": "Input should be a valid boolean", "input": v}
	case f.Int:
		return gin.H{"type": "int_type", "msg": "Input should be a valid integer", "input": v}
	default:
		return gin.H{"type": "string_type", "msg": "Input should be a valid string", "input": v}
	}
}

func stringList(name string, v any) ([]string, []gin.H) {
	items, ok := v.([]any)
	if !ok {
		return nil, []gin.H{{"type": "list_type", "loc": []any{"body", name}, "msg": "Input should be a valid list", "input": v}}
	}
	out := make([]string, 0, len(items))
	var problems []gin.H
	for i, item := range items {
		s, ok := item.(string)
		if !ok {
			problems = append(problems, gin.H{"type": "string_type", "loc": []any{"body", name, i}, "msg": "Input should be a valid string", "input": item})
			continue
		}
		out = append(out, s)
	}
	return out, problems
}

// laxBool converts a JSON value like pydantic's bool in lax mode and returns its error otherwise.
func laxBool(v any) (bool, gin.H) {
	unable := gin.H{"type": "bool_parsing", "msg": "Input should be a valid boolean, unable to interpret input", "input": v}
	switch x := v.(type) {
	case bool:
		return x, nil
	case pyInt:
		switch x.text {
		case "0", "-0":
			return false, nil
		case "1":
			return true, nil
		}
		return false, unable
	case pyFloat:
		switch {
		case x.value == 0:
			return false, nil
		case x.value == 1:
			return true, nil
		case x.value == math.Trunc(x.value):
			return false, unable
		}
		return false, gin.H{"type": "bool_type", "msg": "Input should be a valid boolean", "input": v}
	case string:
		switch strings.ToLower(x) {
		case "1", "on", "t", "true", "y", "yes":
			return true, nil
		case "0", "off", "f", "false", "n", "no":
			return false, nil
		}
		return false, unable
	default:
		return false, gin.H{"type": "bool_type", "msg": "Input should be a valid boolean", "input": v}
	}
}

// BoolValue reads a field declared with Bool. It returns nil if the field was missing or null.
func BoolValue(v map[string]*string, name string) *bool {
	p := v[name]
	if p == nil {
		return nil
	}
	b := *p == "true"
	return &b
}

// ListValue reads a field declared with List. It returns nil if the field was missing or null.
func ListValue(v map[string]*string, name string) []string {
	p := v[name]
	if p == nil {
		return nil
	}
	var out []string
	_ = json.Unmarshal([]byte(*p), &out)
	return out
}

// IntValue reads a field declared with Int. It returns nil if the field was missing or null.
func IntValue(v map[string]*string, name string) *int64 {
	p := v[name]
	if p == nil {
		return nil
	}
	n, err := strconv.ParseInt(*p, 10, 64)
	if err != nil {
		return nil
	}
	return &n
}

// laxInt converts a JSON value like pydantic's int in lax mode and returns its error otherwise.
func laxInt(v any) (int64, gin.H) {
	switch x := v.(type) {
	case pyInt:
		return x.int64(), nil
	case pyFloat:
		if x.value != math.Trunc(x.value) || math.IsNaN(x.value) {
			return 0, gin.H{"type": "int_from_float", "msg": "Input should be a valid integer, got a number with a fractional part", "input": v}
		}
		if bigFloat(x.value) {
			return 0, gin.H{"type": "int_parsing_size", "msg": "Unable to parse input string as an integer, exceeded maximum size", "input": v}
		}
		return int64(x.value), nil
	case bool:
		if x {
			return 1, nil
		}
		return 0, nil
	case string:
		if n, ok := laxIntString(x); ok {
			return n, nil
		}
		return 0, gin.H{"type": "int_parsing", "msg": "Input should be a valid integer, unable to parse string as an integer", "input": v}
	default:
		return 0, gin.H{"type": "int_type", "msg": "Input should be a valid integer", "input": v}
	}
}

// laxIntPattern is pydantic's integer string: surrounding spaces, a sign, underscores between
// digits, and a fraction of zeros ("1.0").
var laxIntPattern = regexp.MustCompile(`^([+-]?)([0-9]+(?:_[0-9]+)*)(?:\.0+)?$`)

// laxIntString parses a string like pydantic. Python has no size limit, so values beyond int64
// saturate: no ID is that large, so they answer as unknown IDs do.
func laxIntString(s string) (int64, bool) {
	m := laxIntPattern.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0, false
	}
	return pyInt{text: m[1] + strings.ReplaceAll(m[2], "_", "")}.int64(), true
}

// PathInt reads an integer path parameter. On failure it responds 422 like FastAPI and returns false.
func PathInt(c *gin.Context, name string) (int64, bool) {
	raw := c.Param(name)
	n, ok := laxIntString(raw)
	if !ok {
		Unprocessable(c, []gin.H{{"type": "int_parsing", "loc": []any{"path", name},
			"msg": "Input should be a valid integer, unable to parse string as an integer", "input": raw}})
		return 0, false
	}
	return n, true
}

// PathFlag reads a path parameter that must be 0 or 1, like a FastAPI parameter typed Literal[0, 1].
// Any other value responds 422, so that a value such as 2 cannot silently mean one of the two.
func PathFlag(c *gin.Context, name string) (bool, bool) {
	raw := c.Param(name)
	if n, ok := laxIntString(raw); ok && (n == 0 || n == 1) {
		return n == 1, true
	}
	Unprocessable(c, []gin.H{{"type": "literal_error", "loc": []any{"path", name},
		"msg": "Input should be 0 or 1", "input": raw, "ctx": gin.H{"expected": "0 or 1"}}})
	return false, false
}

// QueryInts reads a repeated integer query parameter (?id=1&id=2). On failure it responds 422 like FastAPI.
func QueryInts(c *gin.Context, name string) ([]int64, bool) {
	var out []int64
	var problems []gin.H
	for i, raw := range c.QueryArray(name) {
		n, ok := laxIntString(raw)
		if !ok {
			problems = append(problems, gin.H{"type": "int_parsing", "loc": []any{"query", name, i},
				"msg": "Input should be a valid integer, unable to parse string as an integer", "input": raw})
			continue
		}
		out = append(out, n)
	}
	if len(problems) > 0 {
		Unprocessable(c, problems)
		return nil, false
	}
	return out, true
}

// QueryBool reads a boolean query parameter with pydantic's accepted spellings. Missing means false.
func QueryBool(c *gin.Context, name string) (bool, bool) {
	raw, ok := c.GetQuery(name)
	if !ok {
		return false, true
	}
	switch strings.ToLower(raw) {
	case "1", "on", "t", "true", "y", "yes":
		return true, true
	case "0", "off", "f", "false", "n", "no":
		return false, true
	}
	Unprocessable(c, []gin.H{{"type": "bool_parsing", "loc": []any{"query", name},
		"msg": "Input should be a valid boolean, unable to interpret input", "input": raw}})
	return false, false
}

// FieldError is one validation error in fastddd's format.
type FieldError struct {
	Msg  string `json:"msg"`
	Name string `json:"name"`
	Type string `json:"type"`
}

func StringTooShort(name string, min int) FieldError {
	return FieldError{Msg: fmt.Sprintf("%d文字以上で入力してください。", min), Name: name, Type: "string_too_short"}
}

func StringTooLong(name string, max int) FieldError {
	return FieldError{Msg: fmt.Sprintf("%d文字以内で入力してください。", max), Name: name, Type: "string_too_long"}
}

// WriteFieldErrors responds 400 with fastddd's format, the current API's answer to invalid values.
func WriteFieldErrors(c *gin.Context, errs []FieldError) {
	c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"detail": errs})
}

// QueryRequired reads a required query parameter. If it is missing it responds 422 like FastAPI.
func QueryRequired(c *gin.Context, name string) (string, bool) {
	v, ok := c.GetQuery(name)
	if !ok {
		Unprocessable(c, []gin.H{{"type": "missing", "loc": []any{"query", name}, "msg": "Field required", "input": nil}})
		return "", false
	}
	return v, true
}

// QueryInt reads an optional integer query parameter. On failure it responds 422 like FastAPI.
func QueryInt(c *gin.Context, name string) (*int64, bool) {
	raw, ok := c.GetQuery(name)
	if !ok {
		return nil, true
	}
	n, ok := laxIntString(raw)
	if !ok {
		Unprocessable(c, []gin.H{{"type": "int_parsing", "loc": []any{"query", name},
			"msg": "Input should be a valid integer, unable to parse string as an integer", "input": raw}})
		return nil, false
	}
	return &n, true
}

// QueryChoice reads a query parameter that must be one of choices (an enum); missing gives def.
// On failure it responds 422 like FastAPI.
func QueryChoice(c *gin.Context, name, def string, choices ...string) (string, bool) {
	raw, ok := c.GetQuery(name)
	if !ok {
		return def, true
	}
	for _, ch := range choices {
		if raw == ch {
			return raw, true
		}
	}
	quoted := make([]string, len(choices))
	for i, ch := range choices {
		quoted[i] = "'" + ch + "'"
	}
	expected := strings.Join(quoted, ", ")
	if n := len(quoted); n > 1 {
		expected = strings.Join(quoted[:n-1], ", ") + " or " + quoted[n-1]
	}
	Unprocessable(c, []gin.H{{"type": "enum", "loc": []any{"query", name}, "msg": "Input should be " + expected,
		"input": raw, "ctx": gin.H{"expected": expected}}})
	return "", false
}

// Timestamp writes a time as pydantic does: UTC with "Z",
// and microseconds only when they are not zero.
func Timestamp(t time.Time) string {
	t = t.UTC().Truncate(time.Microsecond)
	if t.Nanosecond() == 0 {
		return t.Format("2006-01-02T15:04:05Z")
	}
	return t.Format("2006-01-02T15:04:05.000000Z")
}
