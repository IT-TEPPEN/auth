// Package domain is the public entry point of the client context's domain layer: the apps and their
// owners (ADR-026 §1), and the APIs that receive tokens (ADR-010 §1.3, ADR-025).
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
	AccountID   = value.AccountID
	APIInput    = value.APIInput
	ScopeInput  = value.ScopeInput
	APIValues   = value.APIValues

	APIChangeInput = value.APIChangeInput
	APIChange      = value.APIChange

	AppID          = value.AppID
	AppName        = value.AppName
	AppInput       = value.AppInput
	AppValues      = value.AppValues
	AppChangeInput = value.AppChangeInput
	AppChange      = value.AppChange

	Kind            = value.Kind
	Violation       = value.Violation
	FieldViolation  = value.FieldViolation
	ValidationError = value.ValidationError
)

const (
	APIIDPrefix       = value.APIIDPrefix
	APIIDRandomLength = value.APIIDRandomLength
	AppIDPrefix       = value.AppIDPrefix
	AppIDRandomLength = value.AppIDRandomLength

	KindTooShort      = value.KindTooShort
	KindTooLong       = value.KindTooLong
	KindInvalidFormat = value.KindInvalidFormat
	KindDuplicate     = value.KindDuplicate
)

var (
	SelfAPIID   = value.SelfAPIID
	HTTPSOnly   = value.HTTPSOnly
	HTTPOrHTTPS = value.HTTPOrHTTPS

	ErrInvalidAPIID     = value.ErrInvalidAPIID
	ErrInvalidAppID     = value.ErrInvalidAppID
	ErrInvalidAccountID = value.ErrInvalidAccountID
)

func NewAPIID(s string) (APIID, error) { return value.NewAPIID(s) }

func NewIdentifier(s string, schemes Schemes) (Identifier, error) {
	return value.NewIdentifier(s, schemes)
}

func NewAccountID(v int64) (AccountID, error) { return value.NewAccountID(v) }

func NewAppID(s string) (AppID, error) { return value.NewAppID(s) }

// ValidateApp returns a *ValidationError with every violation.
func ValidateApp(in AppInput) (AppValues, error) { return value.ValidateApp(in) }

// ValidateAppChange returns a *ValidationError with every violation.
func ValidateAppChange(in AppChangeInput) (AppChange, error) { return value.ValidateAppChange(in) }

// ValidateAPI returns a *ValidationError with every violation.
func ValidateAPI(in APIInput) (APIValues, error) { return value.ValidateAPI(in) }

// APIIdentifier issues an API's identifier from ISSUER_URL (ADR-026 §6).
func APIIdentifier(issuerURL string, id APIID, schemes Schemes) (Identifier, error) {
	return value.APIIdentifier(issuerURL, id, schemes)
}

// ValidateAPIChange returns a *ValidationError with every violation.
func ValidateAPIChange(in APIChangeInput) (APIChange, error) { return value.ValidateAPIChange(in) }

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

func RestoreAppID(s string) AppID { return value.RestoreAppID(s) }

func RestoreAppName(s string) AppName { return value.RestoreAppName(s) }

func RestoreAccountID(v int64) AccountID { return value.RestoreAccountID(v) }

// Entities (internal/model)

type (
	API         = model.API
	APISnapshot = model.APISnapshot

	Event                 = model.Event
	APIRegistered         = model.APIRegistered
	APIChanged            = model.APIChanged
	SelfAPICreated        = model.SelfAPICreated
	SelfAPIChanged        = model.SelfAPIChanged
	APIIdentifierReissued = model.APIIdentifierReissued

	App          = model.App
	AppSnapshot  = model.AppSnapshot
	AppCreated   = model.AppCreated
	AppChanged   = model.AppChanged
	OwnerAdded   = model.OwnerAdded
	OwnerRemoved = model.OwnerRemoved
)

var (
	ErrAPINotFound         = model.ErrAPINotFound
	ErrDuplicateAPIID      = model.ErrDuplicateAPIID
	ErrDuplicateIdentifier = model.ErrDuplicateIdentifier
	ErrNotSelfAPI          = model.ErrNotSelfAPI
	ErrMissingIdentifier   = model.ErrMissingIdentifier
	ErrVersionConflict     = model.ErrVersionConflict
	ErrIdentifierImmutable = model.ErrIdentifierImmutable
	ErrSelfAPIImmutable    = model.ErrSelfAPIImmutable
	ErrAppHasAPI           = model.ErrAppHasAPI

	ErrAppNotFound        = model.ErrAppNotFound
	ErrDuplicateAppID     = model.ErrDuplicateAppID
	ErrAppVersionConflict = model.ErrAppVersionConflict
	ErrNotOwner           = model.ErrNotOwner
	ErrLastOwner          = model.ErrLastOwner
)

func NewAPI(id APIID, app AppID, identifier Identifier, values APIValues, by AccountID, now time.Time) (*API, error) {
	return model.NewAPI(id, app, identifier, values, by, now)
}

func NewSelfAPI(identifier Identifier, now time.Time) (*API, error) {
	return model.NewSelfAPI(identifier, now)
}

func RestoreAPI(s APISnapshot) *API { return model.RestoreAPI(s) }

func NewApp(id AppID, values AppValues, by AccountID, now time.Time) (*App, error) {
	return model.NewApp(id, values, by, now)
}

func RestoreApp(s AppSnapshot) *App { return model.RestoreApp(s) }

// Repositories (internal/repository)

type (
	APIRepository = repository.APIRepository
	AppRepository = repository.AppRepository
)
