package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ErrorCode maps an error to the API contract (status, code and message of the Python version).
type ErrorCode struct {
	Err     error
	Status  int
	Code    string
	Message string
}

// WriteError responds "[code] message", or 500 if err has no mapping.
func WriteError(c *gin.Context, err error, codes []ErrorCode) {
	for _, e := range codes {
		if errors.Is(err, e.Err) {
			c.AbortWithStatusJSON(e.Status, gin.H{"detail": fmt.Sprintf("[%s] %s", e.Code, e.Message)})
			return
		}
	}
	log.Printf("内部エラー: %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"detail": "Internal Server Error"})
}

type Field struct {
	Name     string
	Required bool // 422 if missing
	Nullable bool // null allowed
	Int      bool // an integer (pydantic's lax int) instead of a string; read it with IntValue
}

// BindBody validates the JSON body with FastAPI's rules and responds with FastAPI's 422 format on failure.
func BindBody(c *gin.Context, fields ...Field) (map[string]*string, bool) {
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		WriteError(c, err, nil)
		return nil, false
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		if anyRequired(fields) {
			Unprocessable(c, []gin.H{{"type": "missing", "loc": []any{"body"}, "msg": "Field required", "input": nil}})
			return nil, false
		}
		raw = []byte("{}")
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil || body == nil {
		Unprocessable(c, []gin.H{{"type": "model_attributes_type", "loc": []any{"body"},
			"msg": "Input should be a valid dictionary or object to extract fields from", "input": string(raw)}})
		return nil, false
	}

	values := map[string]*string{}
	var problems []gin.H
	for _, f := range fields {
		v, present := body[f.Name]
		switch {
		case !present:
			if f.Required {
				problems = append(problems, gin.H{"type": "missing", "loc": []any{"body", f.Name}, "msg": "Field required", "input": body})
			}
		case v == nil:
			if !f.Nullable {
				problems = append(problems, gin.H{"type": "string_type", "loc": []any{"body", f.Name}, "msg": "Input should be a valid string", "input": nil})
			}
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

func anyRequired(fields []Field) bool {
	for _, f := range fields {
		if f.Required {
			return true
		}
	}
	return false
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

// SetCookie uses Path=/, HttpOnly and SameSite=Lax like Starlette in the Python version.
// A zero expires makes a session cookie.
func SetCookie(c *gin.Context, name, value string, expires time.Time) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: name, Value: value, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: expires,
	})
}

func DeleteCookie(c *gin.Context, name string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: name, Value: "", Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode,
		MaxAge: -1, Expires: time.Unix(0, 0),
	})
}

func Cookie(c *gin.Context, name string) string {
	v, err := c.Cookie(name)
	if err != nil {
		return ""
	}
	return v
}

// Origin uses X-Forwarded-For (or the peer address) and User-Agent, as the Python version does.
func Origin(c *gin.Context) (ip, userAgent string) {
	ip = c.GetHeader("X-Forwarded-For")
	if ip == "" {
		ip = c.RemoteIP()
	}
	return ip, c.GetHeader("User-Agent")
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
	case float64:
		if x != math.Trunc(x) {
			return 0, gin.H{"type": "int_from_float", "msg": "Input should be a valid integer, got a number with a fractional part", "input": v}
		}
		return int64(x), nil
	case bool:
		if x {
			return 1, nil
		}
		return 0, nil
	case string:
		if n, err := strconv.ParseInt(strings.TrimSpace(x), 10, 64); err == nil {
			return n, nil
		}
		return 0, gin.H{"type": "int_parsing", "msg": "Input should be a valid integer, unable to parse string as an integer", "input": v}
	default:
		return 0, gin.H{"type": "int_type", "msg": "Input should be a valid integer", "input": v}
	}
}

// PathInt reads an integer path parameter. On failure it responds 422 like FastAPI and returns false.
func PathInt(c *gin.Context, name string) (int64, bool) {
	raw := c.Param(name)
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		Unprocessable(c, []gin.H{{"type": "int_parsing", "loc": []any{"path", name},
			"msg": "Input should be a valid integer, unable to parse string as an integer", "input": raw}})
		return 0, false
	}
	return n, true
}

// QueryInts reads a repeated integer query parameter (?id=1&id=2). On failure it responds 422 like FastAPI.
func QueryInts(c *gin.Context, name string) ([]int64, bool) {
	var out []int64
	var problems []gin.H
	for i, raw := range c.QueryArray(name) {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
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

// FieldError is one validation error in the Python version's fastddd format.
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

// WriteFieldErrors responds 400 with fastddd's format, as the Python version does for domain validation.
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
