package httpx

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// Paths called every few seconds by the load balancer; they would bury the other lines.
var unloggedPaths = map[string]bool{"/health": true, "/api/health-check": true}

// requestLog writes one line per request with a fixed set of fields (an allowlist, ADR-012). The
// query string, body and headers other than User-Agent are never logged: the query string carries
// secrets such as the password reset code (/vaildate-password-reset-code?code=). A routed request
// is logged by its route ("/api/users/:id"), anything else by its path alone.
func requestLog(c *gin.Context) {
	if unloggedPaths[c.Request.URL.Path] {
		c.Next()
		return
	}
	start := time.Now()
	c.Next()
	route := c.FullPath()
	if route == "" {
		route = c.Request.URL.Path
	}
	slog.InfoContext(c, "request",
		slog.String("method", c.Request.Method),
		slog.String("route", route),
		slog.Int("status", c.Writer.Status()),
		slog.Int64("duration_ms", time.Since(start).Milliseconds()),
		slog.String("credentials", string(credentialsOf(c))),
		slog.String("ip", c.ClientIP()),
		slog.String("user_agent", c.Request.UserAgent()),
	)
}
