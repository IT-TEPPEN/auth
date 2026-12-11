// Package httpapi is the public entry point of the system user context's HTTP layer.
package httpapi

import (
	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/systemuser/app"
	"github.com/IT-TEPPEN/auth/internal/systemuser/httpapi/internal/handler"
)

type Handler = handler.Handler

// requireSignIn is the session context's middleware.
func NewHandler(service *app.Service, requireSignIn gin.HandlerFunc) *Handler {
	return handler.NewHandler(service, requireSignIn)
}
