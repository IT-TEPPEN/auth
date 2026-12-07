// Package httpapi is the public entry point of the audit context's HTTP layer.
package httpapi

import (
	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/audit/app"
	"github.com/IT-TEPPEN/auth/internal/audit/httpapi/internal/handler"
)

type Handler = handler.Handler

// requireSignIn is the session context's middleware.
func NewHandler(svc *app.Service, requireSignIn gin.HandlerFunc) *Handler {
	return handler.NewHandler(svc, requireSignIn)
}
