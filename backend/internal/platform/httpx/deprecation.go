package httpx

import (
	"log/slog"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Deprecated marks a route that will be removed (ADR-017 §2, ADR-018 §5). The response says so
// with the Deprecation header (RFC 9745) and names successor, a path, with Link; and each call is
// logged with "deprecated": true, so that the remaining callers can be counted before removal.
// since is when the route was deprecated. Sunset (RFC 8594) is added once a removal date is fixed.
func Deprecated(since time.Time, successor string) gin.HandlerFunc {
	deprecation := "@" + strconv.FormatInt(since.Unix(), 10)
	link := "<" + successor + `>; rel="successor-version"`
	return func(c *gin.Context) {
		c.Header("Deprecation", deprecation)
		if successor != "" {
			c.Header("Link", link)
		}
		c.Next()
		// After the handlers, so that the line names who called once sign-in has been checked.
		slog.InfoContext(c, "やめる予定の API が呼ばれました", slog.Bool("deprecated", true),
			slog.String("method", c.Request.Method), slog.String("route", c.FullPath()), slog.String("successor", successor))
	}
}
