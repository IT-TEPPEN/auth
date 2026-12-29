// Package echoauth puts github.com/IT-TEPPEN/auth/clients/auth-go into Echo apps.
package echoauth

import (
	"net/http"

	teppenauth "github.com/IT-TEPPEN/auth/clients/auth-go"
	"github.com/labstack/echo/v5"
)

// HandlerFor is an echo.HandlerFunc that is given who makes the request.
type HandlerFor[W teppenauth.Who] func(who W, c *echo.Context) error

// AddRoutes: to e itself, as they are right under the URL of the app.
func AddRoutes(e *echo.Echo, auth *teppenauth.Auth) {
	for _, route := range auth.Routes() {
		e.Add(route.Method, route.Path, echo.WrapHandler(route.Handler))
	}
}

// AuthorizePerson is Auth.AuthorizePerson.
func AuthorizePerson(auth *teppenauth.Auth, scopes ...string) func(HandlerFor[teppenauth.Person]) echo.HandlerFunc {
	return inEcho(auth.AuthorizePerson(scopes...))
}

// AuthorizeSystemUser is Auth.AuthorizeSystemUser.
func AuthorizeSystemUser(
	auth *teppenauth.Auth, scope string, more ...string,
) func(HandlerFor[teppenauth.SystemUser]) echo.HandlerFunc {
	return inEcho(auth.AuthorizeSystemUser(scope, more...))
}

// AuthorizePersonOrSystemUser is Auth.AuthorizePersonOrSystemUser.
func AuthorizePersonOrSystemUser(
	auth *teppenauth.Auth, scope string, more ...string,
) func(HandlerFor[teppenauth.Who]) echo.HandlerFunc {
	return inEcho(auth.AuthorizePersonOrSystemUser(scope, more...))
}

func inEcho[W teppenauth.Who](
	authorize func(teppenauth.HandlerFor[W]) http.Handler,
) func(HandlerFor[W]) echo.HandlerFunc {
	return func(handler HandlerFor[W]) echo.HandlerFunc {
		return func(c *echo.Context) error {
			var err error
			authorize(func(who W, _ http.ResponseWriter, _ *http.Request) {
				err = handler(who, c)
			}).ServeHTTP(c.Response(), c.Request())
			return err
		}
	}
}

// RequireSignIn is Auth.RequireSignIn. With Echo.Use it is for every route, so an app that serves other
// apps gives it to a group.
func RequireSignIn(auth *teppenauth.Auth) echo.MiddlewareFunc {
	return echo.WrapMiddleware(auth.RequireSignIn)
}
