// Package httpapi is the public entry point of the organization context's HTTP layer.
package httpapi

import (
	"github.com/IT-TEPPEN/auth/internal/organization/httpapi/internal/handler"
)

type (
	Handler  = handler.Handler
	Usecases = handler.Usecases
	Guards   = handler.Guards
)

func NewHandler(usecases Usecases, guards Guards) *Handler {
	return handler.NewHandler(usecases, guards)
}
