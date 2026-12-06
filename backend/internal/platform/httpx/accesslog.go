package httpx

import (
	"fmt"
	"io"
	"time"

	"github.com/gin-gonic/gin"
)

// Paths called every few seconds by the load balancer; they would bury the other lines.
var unloggedPaths = map[string]bool{"/health": true, "/api/health-check": true}

// requestLog writes one line per request in gin's default layout, but never the query string:
// it carries secrets (the password reset code in /vaildate-password-reset-code?code= and
// /api/validate-code?code=) and personal data (/api/users?email=). A routed request is logged by
// its route ("/api/users/:id"), anything else by its path alone.
func requestLog(out io.Writer) gin.HandlerFunc {
	return func(c *gin.Context) {
		if unloggedPaths[c.Request.URL.Path] {
			c.Next()
			return
		}
		start := time.Now()
		c.Next()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		fmt.Fprintf(out, "[GIN] %s | %3d | %13v | %15s | %-7s %q\n",
			start.Format("2006/01/02 - 15:04:05"),
			c.Writer.Status(),
			time.Since(start),
			c.ClientIP(),
			c.Request.Method,
			path,
		)
	}
}
