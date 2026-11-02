package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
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
