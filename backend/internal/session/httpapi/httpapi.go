// Package httpapi is the public entry point of the session context's HTTP layer.
package httpapi

import (
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/httpapi/internal/handler"
)

// Handler also provides RequireSignIn, RequireAccessToken and StartSession to other contexts.
type Handler = handler.Handler

func NewHandler(svc *app.Service) *Handler { return handler.NewHandler(svc) }
