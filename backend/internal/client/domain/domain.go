// Package domain is the public entry point of the client context's domain layer: the APIs that
// receive tokens (ADR-010 §1.3, ADR-025).
package domain

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/repository"
	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

// Value objects (internal/value)

type (
	APIID       = value.APIID
	Identifier  = value.Identifier
	Schemes     = value.Schemes
	APIName     = value.APIName
	Description = value.Description
	ScopeName   = value.ScopeName
	Scope       = value.Scope
)

const (
	APIIDPrefix       = value.APIIDPrefix
	APIIDRandomLength = value.APIIDRandomLength
)

var (
	SelfAPIID   = value.SelfAPIID
	HTTPSOnly   = value.HTTPSOnly
	HTTPOrHTTPS = value.HTTPOrHTTPS

	ErrInvalidAPIID       = value.ErrInvalidAPIID
	ErrInvalidIdentifier  = value.ErrInvalidIdentifier
	ErrInvalidAPIName     = value.ErrInvalidAPIName
	ErrInvalidDescription = value.ErrInvalidDescription
	ErrInvalidScopeName   = value.ErrInvalidScopeName
)

func NewAPIID(s string) (APIID, error) { return value.NewAPIID(s) }

func NewIdentifier(s string, schemes Schemes) (Identifier, error) {
	return value.NewIdentifier(s, schemes)
}

func NewAPIName(s string) (APIName, error) { return value.NewAPIName(s) }

func NewDescription(s string) (Description, error) { return value.NewDescription(s) }

func NewScopeName(s string) (ScopeName, error) { return value.NewScopeName(s) }

func NewScope(name ScopeName, description Description) Scope {
	return value.NewScope(name, description)
}

func ScopeNames(scopes []Scope) []string { return value.ScopeNames(scopes) }

// Restore... skip validation; only this context's domain and infra may call them (checked by archtest).

func RestoreAPIID(s string) APIID { return value.RestoreAPIID(s) }

func RestoreIdentifier(s string) Identifier { return value.RestoreIdentifier(s) }

func RestoreAPIName(s string) APIName { return value.RestoreAPIName(s) }

func RestoreDescription(s string) Description { return value.RestoreDescription(s) }

func RestoreScopeName(s string) ScopeName { return value.RestoreScopeName(s) }

// Entities (internal/model)

type (
	API         = model.API
	APISnapshot = model.APISnapshot

	Event          = model.Event
	SelfAPICreated = model.SelfAPICreated
	SelfAPIChanged = model.SelfAPIChanged
)

var (
	ErrAPINotFound         = model.ErrAPINotFound
	ErrDuplicateAPIID      = model.ErrDuplicateAPIID
	ErrDuplicateIdentifier = model.ErrDuplicateIdentifier
	ErrNotSelfAPI          = model.ErrNotSelfAPI
)

func NewSelfAPI(identifier Identifier, now time.Time) (*API, error) {
	return model.NewSelfAPI(identifier, now)
}

func RestoreAPI(s APISnapshot) *API { return model.RestoreAPI(s) }

// Repositories (internal/repository)

type APIRepository = repository.APIRepository
