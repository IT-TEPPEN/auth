// Package httpapi is the public entry point of the session context's HTTP layer.
package httpapi

import (
	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/httpapi/internal/handler"
)

// Handler also provides RequireSignIn, RequireAccessToken and StartSession to other contexts.
type (
	Handler  = handler.Handler
	Usecases = handler.Usecases
)

func NewHandler(usecases Usecases) *Handler { return handler.NewHandler(usecases) }

type SigningKeysHandler = handler.SigningKeysHandler

// requireSignIn is Handler.RequireSignIn.
func NewSigningKeysHandler(listSigningKeysUsecase *app.ListSigningKeysUsecase, requireSignIn gin.HandlerFunc) *SigningKeysHandler {
	return handler.NewSigningKeysHandler(listSigningKeysUsecase, requireSignIn)
}
