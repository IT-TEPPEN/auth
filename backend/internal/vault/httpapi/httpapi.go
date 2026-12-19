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

func NewItemsHandler(usecases ItemsUsecases, requireSignIn gin.HandlerFunc) *ItemsHandler {
	return handler.NewItemsHandler(usecases, requireSignIn)
}
