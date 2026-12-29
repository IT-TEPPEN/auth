// Package ginauth puts github.com/IT-TEPPEN/auth/clients/auth-go into Gin apps.
package ginauth

import (
	"context"
	"net/http"

	teppenauth "github.com/IT-TEPPEN/auth/clients/auth-go"
	"github.com/gin-gonic/gin"
)

// HandlerFor is a gin.HandlerFunc that is given who makes the request.
type HandlerFor[W teppenauth.Who] func(who W, c *gin.Context)

// AddRoutes: to the engine itself, as they are right under the URL of the app.
func AddRoutes(engine *gin.Engine, auth *teppenauth.Auth) {
	for _, route := range auth.Routes() {
		engine.Handle(route.Method, route.Path, gin.WrapF(route.Handler))
	}
}

// AuthorizePerson is Auth.AuthorizePerson.
func AuthorizePerson(auth *teppenauth.Auth, scopes ...string) func(HandlerFor[teppenauth.Person]) gin.HandlerFunc {
	return inGin(auth.AuthorizePerson(scopes...))
}

// AuthorizeSystemUser is Auth.AuthorizeSystemUser.
func AuthorizeSystemUser(
	auth *teppenauth.Auth, scope string, more ...string,
) func(HandlerFor[teppenauth.SystemUser]) gin.HandlerFunc {
	return inGin(auth.AuthorizeSystemUser(scope, more...))
}

// AuthorizePersonOrSystemUser is Auth.AuthorizePersonOrSystemUser.
func AuthorizePersonOrSystemUser(
	auth *teppenauth.Auth, scope string, more ...string,
) func(HandlerFor[teppenauth.Who]) gin.HandlerFunc {
	return inGin(auth.AuthorizePersonOrSystemUser(scope, more...))
}

func inGin[W teppenauth.Who](
	authorize func(teppenauth.HandlerFor[W]) http.Handler,
) func(HandlerFor[W]) gin.HandlerFunc {
	return func(handler HandlerFor[W]) gin.HandlerFunc {
		return func(c *gin.Context) {
			letIn := false
			authorize(func(who W, _ http.ResponseWriter, _ *http.Request) {
				letIn = true
				handler(who, c)
			}).ServeHTTP(c.Writer, c.Request)
			if !letIn {
				c.Abort()
			}
		}
	}
}

type contextKey struct{}

// RequireSignIn is Auth.RequireSignIn, for the routes that are added after it.
func RequireSignIn(auth *teppenauth.Auth) gin.HandlerFunc {
	type passed struct {
		c     *gin.Context
		letIn bool
	}
	guard := auth.RequireSignIn(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		on := r.Context().Value(contextKey{}).(*passed)
		on.letIn = true
		on.c.Next()
	}))
	return func(c *gin.Context) {
		on := &passed{c: c}
		guard.ServeHTTP(c.Writer, c.Request.WithContext(context.WithValue(c.Request.Context(), contextKey{}, on)))
		if !on.letIn {
			c.Abort()
		}
	}
}
