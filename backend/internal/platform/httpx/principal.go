package httpx

import "github.com/gin-gonic/gin"

// Principal is the signed-in user. The session middleware sets it; other contexts' handlers read it.
type Principal struct {
	AccountID int64
	Email     string
	IsAdmin   bool
	Claims    map[string]any
}

const principalKey = "httpx.principal"

func SetPrincipal(c *gin.Context, p *Principal) { c.Set(principalKey, p) }

// PrincipalOf returns nil if sign-in was not checked.
func PrincipalOf(c *gin.Context) *Principal {
	p, _ := c.Get(principalKey)
	principal, _ := p.(*Principal)
	return principal
}
