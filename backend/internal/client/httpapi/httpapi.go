// Package httpapi is the public entry point of the client context's HTTP layer.
package httpapi

import (
	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/client/httpapi/internal/handler"
)

type (
	APIsHandler  = handler.APIsHandler
	APIsUsecases = handler.APIsUsecases
)

// schemes is domain.HTTPOrHTTPS in development, else domain.HTTPSOnly.
func NewAPIsHandler(usecases APIsUsecases, requireSignIn gin.HandlerFunc, schemes domain.Schemes) *APIsHandler {
	return handler.NewAPIsHandler(usecases, requireSignIn, schemes)
}
