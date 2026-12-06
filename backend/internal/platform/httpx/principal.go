package httpx

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/logging"
)

// Principal is the signed-in user. The session middleware sets it; other contexts' handlers read it.
type Principal struct {
	AccountID int64
	Email     string
	IsAdmin   bool
	Claims    map[string]any
}

const principalKey = "httpx.principal"

// SetPrincipal also names the user in the request's log lines.
func SetPrincipal(c *gin.Context, p *Principal) {
	c.Set(principalKey, p)
	logging.SetActor(c, "user", strconv.FormatInt(p.AccountID, 10))
}

// PrincipalOf returns nil if sign-in was not checked.
func PrincipalOf(c *gin.Context) *Principal {
	p, _ := c.Get(principalKey)
	principal, _ := p.(*Principal)
	return principal
}
