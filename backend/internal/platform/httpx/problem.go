package httpx

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/logging"
)

// Everything under V3Prefix answers in the shape of ADR-018: errors are RFC 9457 problem details.
// The other paths keep the shapes of the current API (fastapi.go).
const V3Prefix = "/api/v3"

// Codes of the failures that belong to no context (ADR-018 §3).
const (
	codeInvalidInput     = "UCM001"
	codeNotFound         = "UCM002"
	codeMethodNotAllowed = "UCM003"
	codeServerError      = "UCM004"
)

const problemContentType = "application/problem+json"

// InputError is one wrong field of a request to /api/v3 (ADR-018 §3).
type InputError struct {
	// In is "body", "query" or "path".
	In    string `json:"in"`
	Field string `json:"field"`
	// Code is one of the InputError* kinds.
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Kinds of InputError.Code. Clients branch on them, so a kind is never renamed.
const (
	InputMissing       = "missing"
	InputInvalidType   = "invalid_type"
	InputInvalidFormat = "invalid_format"
	InputTooShort      = "too_short"
	InputTooLong       = "too_long"
	InputTooSmall      = "too_small"
	InputTooLarge      = "too_large"
	InputNotOneOf      = "not_one_of"
	InputDuplicate     = "duplicate"
)

type problem struct {
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Code      string       `json:"code"`
	Detail    string       `json:"detail"`
	RequestID string       `json:"request_id,omitempty"`
	Errors    []InputError `json:"errors,omitempty"`
}

func isV3(c *gin.Context) bool {
	p := c.Request.URL.Path
	return p == V3Prefix || strings.HasPrefix(p, V3Prefix+"/")
}

// writeProblem uses "about:blank" as the type, so the title is the status's name (RFC 9457 §4.2.1)
// and clients branch on code.
func writeProblem(c *gin.Context, status int, code, detail string, errs []InputError) {
	p := problem{Type: "about:blank", Title: http.StatusText(status), Status: status, Code: code, Detail: detail, Errors: errs}
	if r, ok := logging.RequestOf(c); ok {
		p.RequestID = r.ID
	}
	body, _ := json.Marshal(p)
	c.Data(status, problemContentType, body)
	c.Abort()
}

// WriteInputErrors answers 400 with every wrong field at once (ADR-008 §6). Only for /api/v3.
func WriteInputErrors(c *gin.Context, errs []InputError) {
	writeProblem(c, http.StatusBadRequest, codeInvalidInput, "入力に誤りがあります。", errs)
}

func writeV3ServerError(c *gin.Context) {
	writeProblem(c, http.StatusInternalServerError, codeServerError, "サーバーでエラーが起きました。", nil)
}

// v3NoRoute answers a path under /api/v3 that gin does not route: 405 with Allow if another
// method takes it, else 404. There is no redirect for a trailing slash.
func v3NoRoute(c *gin.Context, routes gin.RoutesInfo) {
	var allow []string
	for _, r := range routes {
		if (route{segments: splitPath(r.Path)}).matches(c.Request.URL.Path) && !slices.Contains(allow, r.Method) {
			allow = append(allow, r.Method)
		}
	}
	if len(allow) > 0 {
		slices.Sort(allow)
		c.Header("Allow", strings.Join(allow, ", "))
		writeProblem(c, http.StatusMethodNotAllowed, codeMethodNotAllowed, "このメソッドは使えません。", nil)
		return
	}
	writeProblem(c, http.StatusNotFound, codeNotFound, "API が見つかりません。", nil)
}

// EncodeCursor makes the next_cursor of a list (ADR-018 §4) from what the API needs to find the
// next page. Clients must not read it, so its content can change without changing the API.
func EncodeCursor(position string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(position))
}

// DecodeCursor reports false for a cursor EncodeCursor did not make.
func DecodeCursor(cursor string) (string, bool) {
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	return string(b), err == nil
}
