// Package httpapi is the public entry point of the site context's HTTP layer.
package httpapi

import (
	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/site/app"
	"github.com/IT-TEPPEN/auth/internal/site/httpapi/internal/handler"
)

type Handler = handler.Handler

// requireSignIn is the session context's middleware.
func NewHandler(service *app.Service, requireSignIn gin.HandlerFunc) *Handler {
	return handler.NewHandler(service, requireSignIn)
}
