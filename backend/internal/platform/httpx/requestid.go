package httpx

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/logging"
)

var (
	// W3C Trace Context: "00-<trace ID: 32 hex>-<parent ID: 16 hex>-<flags: 2 hex>". Later versions
	// may append fields, so only the prefix is checked; version ff is invalid.
	traceparent = regexp.MustCompile(`^([0-9a-f]{2})-([0-9a-f]{32})-[0-9a-f]{16}-[0-9a-f]{2}(-|$)`)
	// The Root of an AWS X-Ray trace ID, which the ALB adds as X-Amzn-Trace-Id
	// ("Root=1-67891233-abcdef012345678912345678;Parent=...;Sampled=1").
	amznRoot = regexp.MustCompile(`^1-([0-9a-f]{8})-([0-9a-f]{24})$`)
)

// requestID gives every request its own ID, returned in X-Request-Id so that a user can quote it,
// and a trace ID shared by the calls across applications (ADR-012). The trace ID comes from the
// caller when the header has the right format, so that a header cannot put arbitrary text in the
// logs; it only links log lines and is never trusted for anything else.
func requestID(c *gin.Context) {
	id := randomHex(16)
	trace := traceID(c.GetHeader("traceparent"), c.GetHeader("X-Amzn-Trace-Id"))
	if trace == "" {
		trace = randomHex(16)
	}
	c.Request = c.Request.WithContext(logging.StartRequest(c.Request.Context(), logging.Request{
		ID: id, TraceID: trace, IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	}))
	c.Header("X-Request-Id", id)
	c.Next()
}

// traceID returns 32 hex digits, the form of both standards (an X-Ray ID without "1-" and the
// hyphen), or "" if neither header has a usable one.
func traceID(w3c, amzn string) string {
	if m := traceparent.FindStringSubmatch(w3c); m != nil && m[1] != "ff" && strings.Trim(m[2], "0") != "" {
		return m[2]
	}
	for _, field := range strings.Split(amzn, ";") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(field), "Root="); ok {
			if m := amznRoot.FindStringSubmatch(v); m != nil {
				return m[1] + m[2]
			}
		}
	}
	return ""
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b) // never fails (crypto/rand since Go 1.24)
	return hex.EncodeToString(b)
}
