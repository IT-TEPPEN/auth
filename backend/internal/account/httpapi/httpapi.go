// Package httpapi is the public entry point of the account context's HTTP layer.
package httpapi

import (
	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/httpapi/internal/handler"
)

type (
	Handler  = handler.Handler
	Usecases = handler.Usecases
	// SessionStarter issues tokens into cookies; the session context implements it.
	SessionStarter = handler.SessionStarter
	// Guards are the sign-in middlewares from the session context.
	Guards = handler.Guards
)

func NewHandler(svc *app.Service, usecases Usecases, sessions SessionStarter, guards Guards) *Handler {
	return handler.NewHandler(svc, usecases, sessions, guards)
}
