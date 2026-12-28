// Package httpapi is the public entry point of the vault context's HTTP layer.
package httpapi

import (
	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/vault/httpapi/internal/handler"
)

type (
	ItemsHandler  = handler.ItemsHandler
	ItemsUsecases = handler.ItemsUsecases
)

// takeOut checks the access token of a take-out (POST /api/v3/secrets/{id}/take-out).
func NewItemsHandler(usecases ItemsUsecases, requireSignIn, takeOut gin.HandlerFunc) *ItemsHandler {
	return handler.NewItemsHandler(usecases, requireSignIn, takeOut)
}
