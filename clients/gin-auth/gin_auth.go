// Package ginauth puts the sign-in and the API of github.com/IT-TEPPEN/auth/clients/auth-go into Gin apps.
package ginauth

import (
	"net/http"

	teppenauth "github.com/IT-TEPPEN/auth/clients/auth-go"
	"github.com/gin-gonic/gin"
)

// AddRoutes: to the engine itself, as they are right under the URL of the app.
func AddRoutes(engine *gin.Engine, signIn *teppenauth.SignIn) {
	for _, route := range signIn.Routes() {
		engine.Handle(route.Method, route.Path, gin.WrapF(route.Handler))
	}
}

// Middleware is for SignIn.Require and API.RequireScopes.
func Middleware(require func(http.Handler) http.Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		letIn := false
		next := func(_ http.ResponseWriter, r *http.Request) {
			letIn = true
			c.Request = r
			c.Next()
		}
		require(http.HandlerFunc(next)).ServeHTTP(c.Writer, c.Request)
		if !letIn {
			c.Abort()
		}
	}
}
