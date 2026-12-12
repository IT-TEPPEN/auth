// Package httpapi is the public entry point of the organization context's HTTP layer.
package httpapi

import (
	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/organization/httpapi/internal/handler"
)

type (
	Handler  = handler.Handler
	Usecases = handler.Usecases
)

// requireSignIn is the session context's middleware.
func NewHandler(usecases Usecases, requireSignIn gin.HandlerFunc) *Handler {
	return handler.NewHandler(usecases, requireSignIn)
}
