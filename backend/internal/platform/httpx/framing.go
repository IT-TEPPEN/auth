package httpx

import "github.com/gin-gonic/gin"

// denyFraming keeps other sites from showing the screens in a frame, where a page laid over them
// could make people press the consent screen's buttons unknowingly (clickjacking). X-Frame-Options
// is for browsers without frame-ancestors.
func denyFraming(c *gin.Context) {
	c.Header("Content-Security-Policy", "frame-ancestors 'none'")
	c.Header("X-Frame-Options", "DENY")
}
