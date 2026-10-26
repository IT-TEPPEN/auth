package httpx

import "github.com/gin-gonic/gin"

// Principal は、サインインを確かめた、操作する人。
// session コンテキストのミドルウェアが置き、ほかのコンテキストのハンドラーが読む。
type Principal struct {
	AccountID int64
	Email     string
	IsAdmin   bool
	// Claims はアクセストークンの中身。
	Claims map[string]any
}

const principalKey = "httpx.principal"

// SetPrincipal は、操作する人をリクエストに置く。
func SetPrincipal(c *gin.Context, p *Principal) { c.Set(principalKey, p) }

// PrincipalOf は、リクエストに置かれた操作する人を返す。サインインを確かめていなければ nil。
func PrincipalOf(c *gin.Context) *Principal {
	p, _ := c.Get(principalKey)
	principal, _ := p.(*Principal)
	return principal
}
