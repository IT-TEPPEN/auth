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
	AppsHandler  = handler.AppsHandler
	AppsUsecases = handler.AppsUsecases
)

// issuerURL is ISSUER_URL (empty when not set); schemes is domain.HTTPOrHTTPS where http URLs are
// allowed, else domain.HTTPSOnly.
func NewAPIsHandler(usecases APIsUsecases, requireSignIn gin.HandlerFunc, issuerURL string, schemes domain.Schemes) *APIsHandler {
	return handler.NewAPIsHandler(usecases, requireSignIn, issuerURL, schemes)
}

func NewAppsHandler(usecases AppsUsecases, requireSignIn gin.HandlerFunc) *AppsHandler {
	return handler.NewAppsHandler(usecases, requireSignIn)
}
