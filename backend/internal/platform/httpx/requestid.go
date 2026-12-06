package httpx

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/logging"
)

// The Root of an AWS X-Ray trace ID, which the ALB adds as X-Amzn-Trace-Id
// ("Root=1-67891233-abcdef012345678912345678;Parent=...;Sampled=1"). The format check keeps a
// client-sent header from putting arbitrary text in the logs.
var traceRoot = regexp.MustCompile(`^1-[0-9a-f]{8}-[0-9a-f]{24}$`)

// requestID gives every request an ID for its log lines and audit events, returned in X-Request-Id
// so that a user can quote it. Behind the ALB it is the trace ID, which the ALB's access log has too.
func requestID(c *gin.Context) {
	id := traceID(c.GetHeader("X-Amzn-Trace-Id"))
	if id == "" {
		id = newRequestID()
	}
	c.Request = c.Request.WithContext(logging.StartRequest(c.Request.Context(), id))
	c.Header("X-Request-Id", id)
	c.Next()
}

func traceID(header string) string {
	for _, field := range strings.Split(header, ";") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(field), "Root="); ok && traceRoot.MatchString(v) {
			return v
		}
	}
	return ""
}

func newRequestID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // never fails (crypto/rand since Go 1.24)
	return hex.EncodeToString(b)
}
