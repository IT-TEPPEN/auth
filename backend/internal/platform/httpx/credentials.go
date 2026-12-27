package httpx

import "github.com/gin-gonic/gin"

// Credentials is what a request was sent with, in the request log. It does not say that they were
// valid: the status and the actor do.
type Credentials string

const (
	NoCredentials     Credentials = "none"
	CookieCredentials Credentials = "cookie"
	BearerCredentials Credentials = "bearer"
)

const credentialsKey = "httpx.credentials"

// SetCredentials is called by whoever reads the credentials of the request.
func SetCredentials(c *gin.Context, credentials Credentials) { c.Set(credentialsKey, credentials) }

func credentialsOf(c *gin.Context) Credentials {
	v, _ := c.Get(credentialsKey)
	if credentials, ok := v.(Credentials); ok {
		return credentials
	}
	return NoCredentials
}
