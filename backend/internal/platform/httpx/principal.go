package httpx

import (
	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/logging"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

const principalKey = "httpx.principal"

// SetPrincipal is called by the sign-in middleware. It also names the principal in the request's log lines.
func SetPrincipal(c *gin.Context, p principal.Principal) {
	c.Set(principalKey, p)
	if !p.IsAnonymous() {
		logging.SetActor(c, p.Type(), p.ID())
	}
}

// PrincipalOf returns principal.Anonymous if sign-in was not checked.
func PrincipalOf(c *gin.Context) principal.Principal {
	p, _ := c.Get(principalKey)
	got, _ := p.(principal.Principal)
	return got
}
