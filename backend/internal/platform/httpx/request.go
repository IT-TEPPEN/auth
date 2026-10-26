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

// ErrorCode は、エラーを API の契約（Python 版と同じステータス・コード・メッセージ）に対応させる。
type ErrorCode struct {
	Err     error
	Status  int
	Code    string
	Message string
}

// WriteError は、codes に対応のあるエラーを「[コード] メッセージ」で返す。対応がなければ 500 にする。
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

// Field は、リクエストの本文の 1 項目の定義。
type Field struct {
	Name     string
	Required bool // 項目がないと 422
	Nullable bool // null を許す
}

// BindBody は、本文の JSON を FastAPI と同じ規則で確かめ、文字列の項目を返す。
// 合わなければ FastAPI と同じ形の 422 を返し、false を返す。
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

// Unprocessable は、FastAPI と同じ形の 422 を返す。
func Unprocessable(c *gin.Context, detail []gin.H) {
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"detail": detail})
}

// Value は、必須の項目の値を返す（BindBody で確かめた後に使う）。
func Value(v map[string]*string, name string) string {
	if p := v[name]; p != nil {
		return *p
	}
	return ""
}

// SetCookie は、Python 版（Starlette）と同じく、Path=/、HttpOnly、SameSite=Lax の Cookie を書く。
// expires がゼロならセッション Cookie。
func SetCookie(c *gin.Context, name, value string, expires time.Time) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: name, Value: value, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: expires,
	})
}

// DeleteCookie は Cookie を消す。
func DeleteCookie(c *gin.Context, name string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: name, Value: "", Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode,
		MaxAge: -1, Expires: time.Unix(0, 0),
	})
}

// Cookie は Cookie の値を返す。なければ空。
func Cookie(c *gin.Context, name string) string {
	v, err := c.Cookie(name)
	if err != nil {
		return ""
	}
	return v
}

// Origin は、Python 版と同じく、X-Forwarded-For（なければ接続元）と User-Agent を返す。
func Origin(c *gin.Context) (ip, userAgent string) {
	ip = c.GetHeader("X-Forwarded-For")
	if ip == "" {
		ip = c.RemoteIP()
	}
	return ip, c.GetHeader("User-Agent")
}
