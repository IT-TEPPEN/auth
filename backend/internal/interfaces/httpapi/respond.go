package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/apperr"
	"github.com/IT-TEPPEN/auth/internal/application/auth"
)

// writeError はエラーを返す。apperr.Error 以外は 500 にする。
func writeError(c *gin.Context, err error) {
	var ae *apperr.Error
	if errors.As(err, &ae) {
		c.AbortWithStatusJSON(ae.Status, gin.H{"detail": ae.Detail})
		return
	}
	log.Printf("内部エラー: %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"detail": "Internal Server Error"})
}

// bodyField は、リクエストの本文の 1 項目の定義。
type bodyField struct {
	name     string
	required bool // 項目がないと 422
	nullable bool // null を許す
}

// bindBody は、本文の JSON を FastAPI と同じ規則で確かめ、文字列の項目を返す。
// 合わなければ FastAPI と同じ形の 422 を返し、false を返す。
func bindBody(c *gin.Context, fields ...bodyField) (map[string]*string, bool) {
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		writeError(c, err)
		return nil, false
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		if anyRequired(fields) {
			unprocessable(c, []gin.H{{"type": "missing", "loc": []any{"body"}, "msg": "Field required", "input": nil}})
			return nil, false
		}
		raw = []byte("{}")
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil || body == nil {
		unprocessable(c, []gin.H{{"type": "model_attributes_type", "loc": []any{"body"},
			"msg": "Input should be a valid dictionary or object to extract fields from", "input": string(raw)}})
		return nil, false
	}

	values := map[string]*string{}
	var problems []gin.H
	for _, f := range fields {
		v, present := body[f.name]
		switch {
		case !present:
			if f.required {
				problems = append(problems, gin.H{"type": "missing", "loc": []any{"body", f.name}, "msg": "Field required", "input": body})
			}
		case v == nil:
			if !f.nullable {
				problems = append(problems, gin.H{"type": "string_type", "loc": []any{"body", f.name}, "msg": "Input should be a valid string", "input": nil})
			}
		default:
			s, ok := v.(string)
			if !ok {
				problems = append(problems, gin.H{"type": "string_type", "loc": []any{"body", f.name}, "msg": "Input should be a valid string", "input": v})
				continue
			}
			values[f.name] = &s
		}
	}
	if len(problems) > 0 {
		unprocessable(c, problems)
		return nil, false
	}
	return values, true
}

func anyRequired(fields []bodyField) bool {
	for _, f := range fields {
		if f.required {
			return true
		}
	}
	return false
}

func unprocessable(c *gin.Context, detail []gin.H) {
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"detail": detail})
}

// value は、必須の項目の値を返す（bindBody で確かめた後に使う）。
func value(v map[string]*string, name string) string {
	if p := v[name]; p != nil {
		return *p
	}
	return ""
}

// クッキーは Python 版（Starlette）と同じく、Path=/、HttpOnly、SameSite=Lax にする。
func setCookie(c *gin.Context, name, value string, expires time.Time) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: name, Value: value, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: expires,
	})
}

func deleteCookie(c *gin.Context, name string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: name, Value: "", Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode,
		MaxAge: -1, Expires: time.Unix(0, 0),
	})
}

func setTokenCookies(c *gin.Context, t *auth.Tokens) {
	setCookie(c, "access_token", t.AccessToken, time.Time{})
	setCookie(c, "refresh_token", t.RefreshToken, time.Time{})
}

func cookie(c *gin.Context, name string) string {
	v, err := c.Cookie(name)
	if err != nil {
		return ""
	}
	return v
}

// requestInfo は、Python 版と同じく X-Forwarded-For（なければ接続元）と User-Agent を返す。
func requestInfo(c *gin.Context) auth.RequestInfo {
	ip := c.GetHeader("X-Forwarded-For")
	if ip == "" {
		ip = c.RemoteIP()
	}
	return auth.RequestInfo{IP: ip, UserAgent: c.GetHeader("User-Agent")}
}
