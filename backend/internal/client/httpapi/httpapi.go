// Package httpapi is the public entry point of the client context's HTTP layer.
package httpapi

import (
	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/client/httpapi/internal/handler"
)

type (
	APIsHandler    = handler.APIsHandler
	APIsUsecases   = handler.APIsUsecases
	AppsHandler    = handler.AppsHandler
	AppsUsecases   = handler.AppsUsecases
	GrantsHandler  = handler.GrantsHandler
	GrantsUsecases = handler.GrantsUsecases

	SSOSettingsHandler  = handler.SSOSettingsHandler
	SSOSettingsUsecases = handler.SSOSettingsUsecases

	RegistrationsHandler  = handler.RegistrationsHandler
	RegistrationsUsecases = handler.RegistrationsUsecases
)

// issuerURL is ISSUER_URL, which the identifiers in the bodies are built from.
func NewAPIsHandler(usecases APIsUsecases, requireSignIn gin.HandlerFunc, issuerURL domain.IssuerURL) *APIsHandler {
	return handler.NewAPIsHandler(usecases, requireSignIn, issuerURL)
}

func NewAppsHandler(usecases AppsUsecases, requireSignIn gin.HandlerFunc) *AppsHandler {
	return handler.NewAppsHandler(usecases, requireSignIn)
}

func NewSSOSettingsHandler(usecases SSOSettingsUsecases, requireSignIn gin.HandlerFunc) *SSOSettingsHandler {
	return handler.NewSSOSettingsHandler(usecases, requireSignIn)
}

func NewGrantsHandler(usecases GrantsUsecases, requireSignIn gin.HandlerFunc) *GrantsHandler {
	return handler.NewGrantsHandler(usecases, requireSignIn)
}

// verificationURI is the screen where an administrator enters the user code (RFC 8628 §3.2).
func NewRegistrationsHandler(usecases RegistrationsUsecases, requireSignIn gin.HandlerFunc, verificationURI string) *RegistrationsHandler {
	return handler.NewRegistrationsHandler(usecases, requireSignIn, verificationURI)
}
