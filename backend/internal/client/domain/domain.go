// Package domain is the public entry point of the client context's domain layer: the apps and their
// owners (ADR-026 §1), the APIs that receive tokens (ADR-010 §1.3, ADR-025), the grants of
// their scopes to apps (ADR-026 §4), and the apps' SSO settings (ADR-010 §1.1).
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
	IssuerURL   = value.IssuerURL
	Schemes     = value.Schemes
	APIName     = value.APIName
	Description = value.Description
	ScopeName   = value.ScopeName
	ConsentID   = value.ConsentID
	Scope       = value.Scope
	AccountID   = value.AccountID
	APIValues   = value.APIValues

	APIChange = value.APIChange

	AppID     = value.AppID
	AppName   = value.AppName
	AppURL    = value.AppURL
	AppValues = value.AppValues
	AppChange = value.AppChange

	GrantID      = value.GrantID
	GrantMode    = value.GrantMode
	GrantPolicy  = value.GrantPolicy
	GrantStatus  = value.GrantStatus
	GrantRequest = value.GrantRequest

	UserCode            = value.UserCode
	DeviceCodeHash      = value.DeviceCodeHash
	PublicKey           = value.PublicKey
	RegistrationStatus  = value.RegistrationStatus
	RegistrationRequest = value.RegistrationRequest
	RepositoryURL       = value.RepositoryURL

	ClientType  = value.ClientType
	RedirectURI = value.RedirectURI
	SSOValues   = value.SSOValues
	SSOChange   = value.SSOChange

	ClientSecretID       = value.ClientSecretID
	ClientSecretName     = value.ClientSecretName
	ClientSecretHash     = value.ClientSecretHash
	ClientSecretLifetime = value.ClientSecretLifetime

	Kind            = value.Kind
	Violation       = value.Violation
	FieldViolation  = value.FieldViolation
	ValidationError = value.ValidationError
	Violations      = value.Violations
)

const (
	APIIDPrefix         = value.APIIDPrefix
	APIIDRandomLength   = value.APIIDRandomLength
	AppIDPrefix         = value.AppIDPrefix
	AppIDRandomLength   = value.AppIDRandomLength
	GrantIDPrefix       = value.GrantIDPrefix
	GrantIDRandomLength = value.GrantIDRandomLength

	RegistrationLifetime    = value.RegistrationLifetime
	ApprovalRequestLifetime = value.ApprovalRequestLifetime
	RegistrationInterval    = value.RegistrationInterval

	MaxWaitingRegistrations = model.MaxWaitingRegistrations
	MaxRedirectURIs         = value.MaxRedirectURIs
	MaxScopes               = value.MaxScopes

	ClientSecretIDPrefix        = value.ClientSecretIDPrefix
	ClientSecretIDRandomLength  = value.ClientSecretIDRandomLength
	ClientSecretPrefix          = value.ClientSecretPrefix
	ClientSecretRandomLength    = value.ClientSecretRandomLength
	MaxClientSecretLifetimeDays = value.MaxClientSecretLifetimeDays
	MaxClientSecrets            = model.MaxClientSecrets
	UserCodeLetters             = value.UserCodeLetters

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
	ErrInvalidGrantID   = value.ErrInvalidGrantID

	ErrInvalidUserCode   = value.ErrInvalidUserCode
	ErrInvalidDeviceCode = value.ErrInvalidDeviceCode
	ErrInvalidPublicKey  = value.ErrInvalidPublicKey

	Confidential = value.Confidential
	Public       = value.Public

	Delegated     = value.Delegated
	AfterApproval = value.AfterApproval
	OnRequest     = value.OnRequest

	OnRequestByApprovedApp = value.OnRequestByApprovedApp
	SystemUser             = value.SystemUser
	Requested              = value.Requested
	Approved               = value.Approved
	Rejected               = value.Rejected

	RegistrationStarted   = value.RegistrationStarted
	RegistrationRequested = value.RegistrationRequested
	RegistrationApproved  = value.RegistrationApproved
	RegistrationRejected  = value.RegistrationRejected
)

func NewUserCode(s string) (UserCode, error) { return value.NewUserCode(s) }

func NewDeviceCodeHash(s string) (DeviceCodeHash, error) { return value.NewDeviceCodeHash(s) }

func NewPublicKey(jwk, thumbprint string) (PublicKey, error) {
	return value.NewPublicKey(jwk, thumbprint)
}

// ValidateApprovalRequest returns a *ValidationError with every violation.
func ValidateApprovalRequest(repositoryURL string) (RepositoryURL, error) {
	return value.ValidateApprovalRequest(repositoryURL)
}

func NewClientType(s string) (ClientType, error) { return value.NewClientType(s) }

// NewRedirectURIs returns a *ValidationError that names the redirect_uris field.
func NewRedirectURIs(in []string) ([]RedirectURI, error) { return value.NewRedirectURIs(in) }

// NewPostLogoutRedirectURIs returns a *ValidationError that names the post_logout_redirect_uris field.
func NewPostLogoutRedirectURIs(in []string) ([]RedirectURI, error) {
	return value.NewPostLogoutRedirectURIs(in)
}

// ValidateClientSecret returns a *ValidationError with every violation.
func ValidateClientSecret(name string, expiresInDays int64) (ClientSecretName, ClientSecretLifetime, error) {
	return value.ValidateClientSecret(name, expiresInDays)
}

func NewClientSecretID(s string) (ClientSecretID, error) { return value.NewClientSecretID(s) }

// NewClientSecretHash takes the SHA-256 hex of a client_secret.
func NewClientSecretHash(s string) (ClientSecretHash, error) { return value.NewClientSecretHash(s) }

func RedirectURIStrings(uris []RedirectURI) []string { return value.RedirectURIStrings(uris) }

func NewGrantID(s string) (GrantID, error) { return value.NewGrantID(s) }

func NewGrantMode(s string) (GrantMode, error) { return value.NewGrantMode(s) }

func NewGrantPolicy(s string) (GrantPolicy, error) { return value.NewGrantPolicy(s) }

func NewAPIID(s string) (APIID, error) { return value.NewAPIID(s) }

func NewIdentifier(s string, schemes Schemes) (Identifier, error) {
	return value.NewIdentifier(s, schemes)
}

func NewAccountID(v int64) (AccountID, error) { return value.NewAccountID(v) }

func NewAppID(s string) (AppID, error) { return value.NewAppID(s) }

func NewAppName(s string) (AppName, error) { return value.NewAppName(s) }

func NewAppURL(s string, schemes Schemes) (AppURL, error) { return value.NewAppURL(s, schemes) }

func NewAPIName(s string) (APIName, error) { return value.NewAPIName(s) }

func NewDescription(s string) (Description, error) { return value.NewDescription(s) }

func NewScopeName(s string) (ScopeName, error) { return value.NewScopeName(s) }

// NewIssuerURL takes ISSUER_URL, the base of the API identifiers (ADR-026 §6).
func NewIssuerURL(s string, schemes Schemes) (IssuerURL, error) {
	return value.NewIssuerURL(s, schemes)
}

func NewScope(name ScopeName, description Description, grantPolicy GrantPolicy) Scope {
	return value.NewScope(name, description, grantPolicy)
}

func ScopeNames(scopes []Scope) []string { return value.ScopeNames(scopes) }

func ScopeNamesOf(scopes []Scope, policy GrantPolicy) []string {
	return value.ScopeNamesOf(scopes, policy)
}

// Restore... skip validation; only this context's domain and infra may call them (checked by archtest).

func RestoreAPIID(s string) APIID { return value.RestoreAPIID(s) }

func RestoreAPIName(s string) APIName { return value.RestoreAPIName(s) }

func RestoreDescription(s string) Description { return value.RestoreDescription(s) }

func RestoreScopeName(s string) ScopeName { return value.RestoreScopeName(s) }

func RestoreAppID(s string) AppID { return value.RestoreAppID(s) }

func RestoreAppName(s string) AppName { return value.RestoreAppName(s) }

func RestoreAppURL(s string) AppURL { return value.RestoreAppURL(s) }

func RestoreAccountID(v int64) AccountID { return value.RestoreAccountID(v) }

func RestoreGrantID(s string) GrantID { return value.RestoreGrantID(s) }

func RestoreGrantMode(s string) GrantMode { return value.RestoreGrantMode(s) }

func RestoreGrantPolicy(s string) GrantPolicy { return value.RestoreGrantPolicy(s) }

func RestoreGrantStatus(s string) GrantStatus { return value.RestoreGrantStatus(s) }

func RestoreUserCode(s string) UserCode { return value.RestoreUserCode(s) }

func RestoreDeviceCodeHash(s string) DeviceCodeHash { return value.RestoreDeviceCodeHash(s) }

func RestorePublicKey(jwk, thumbprint string) PublicKey {
	return value.RestorePublicKey(jwk, thumbprint)
}

func RestoreRepositoryURL(s string) RepositoryURL { return value.RestoreRepositoryURL(s) }

func RestoreClientType(s string) ClientType { return value.RestoreClientType(s) }

func RestoreRedirectURI(s string) RedirectURI { return value.RestoreRedirectURI(s) }

func RestoreClientSecretID(s string) ClientSecretID { return value.RestoreClientSecretID(s) }

func RestoreClientSecretName(s string) ClientSecretName { return value.RestoreClientSecretName(s) }

func RestoreClientSecretHash(s string) ClientSecretHash { return value.RestoreClientSecretHash(s) }

func RestoreRegistrationStatus(s string) RegistrationStatus {
	return value.RestoreRegistrationStatus(s)
}

// Entities (internal/model)

type (
	API         = model.API
	APISnapshot = model.APISnapshot

	Event          = model.Event
	APIRegistered  = model.APIRegistered
	APIChanged     = model.APIChanged
	SelfAPICreated = model.SelfAPICreated
	SelfAPIChanged = model.SelfAPIChanged

	App          = model.App
	AppSnapshot  = model.AppSnapshot
	AppCreated   = model.AppCreated
	AppChanged   = model.AppChanged
	OwnerAdded   = model.OwnerAdded
	OwnerRemoved = model.OwnerRemoved

	Approval                = model.Approval
	Registration            = model.Registration
	AppApprovalRequested    = model.AppApprovalRequested
	AppApproved             = model.AppApproved
	AppRegistrationRejected = model.AppRegistrationRejected
	AppApprovalWithdrawn    = model.AppApprovalWithdrawn

	SSOSettings         = model.SSOSettings
	SSOSettingsSnapshot = model.SSOSettingsSnapshot
	SSOSettingsCreated  = model.SSOSettingsCreated
	SSOSettingsChanged  = model.SSOSettingsChanged

	ClientSecret          = model.ClientSecret
	ClientSecretSnapshot  = model.ClientSecretSnapshot
	ClientSecretIssued    = model.ClientSecretIssued
	ClientSecretActiveSet = model.ClientSecretActiveSet
	ClientSecretRemoved   = model.ClientSecretRemoved

	Consent         = model.Consent
	ConsentSnapshot = model.ConsentSnapshot
	ConsentGiven    = model.ConsentGiven

	Grant                 = model.Grant
	GrantSnapshot         = model.GrantSnapshot
	GrantFacts            = model.GrantFacts
	GrantRequested        = model.GrantRequested
	GrantApproved         = model.GrantApproved
	GrantApprovedByPolicy = model.GrantApprovedByPolicy
	GrantRejected         = model.GrantRejected
	GrantRevoked          = model.GrantRevoked
)

var (
	ErrAPINotFound         = model.ErrAPINotFound
	ErrDuplicateAPIID      = model.ErrDuplicateAPIID
	ErrNotSelfAPI          = model.ErrNotSelfAPI
	ErrVersionConflict     = model.ErrVersionConflict
	ErrIdentifierImmutable = model.ErrIdentifierImmutable
	ErrSelfAPIImmutable    = model.ErrSelfAPIImmutable
	ErrAppHasAPI           = model.ErrAppHasAPI

	ErrAppNotFound        = model.ErrAppNotFound
	ErrDuplicateAppID     = model.ErrDuplicateAppID
	ErrAppVersionConflict = model.ErrAppVersionConflict
	ErrNotOwner           = model.ErrNotOwner
	ErrLastOwner          = model.ErrLastOwner

	ErrRegistrationNotFound     = model.ErrRegistrationNotFound
	ErrTooManyRegistrations     = model.ErrTooManyRegistrations
	ErrRegistrationExpired      = model.ErrRegistrationExpired
	ErrRegistrationDecided      = model.ErrRegistrationDecided
	ErrRegistrationNotRequested = model.ErrRegistrationNotRequested
	ErrRegistrationRequested    = model.ErrRegistrationRequested
	ErrNotApproved              = model.ErrNotApproved
	ErrSlowDown                 = model.ErrSlowDown
	ErrDuplicateUserCode        = model.ErrDuplicateUserCode

	ErrSSONotFound           = model.ErrSSONotFound
	ErrAppHasSSO             = model.ErrAppHasSSO
	ErrSSOVersionConflict    = model.ErrSSOVersionConflict
	ErrHTTPRedirectForPublic = model.ErrHTTPRedirectForPublic
	ErrClientSecretNotFound  = model.ErrClientSecretNotFound
	ErrPublicClientSecret    = model.ErrPublicClientSecret
	ErrTooManyClientSecrets  = model.ErrTooManyClientSecrets
	ErrInvalidClientSecretID = value.ErrInvalidClientSecretID

	ErrGrantNotFound    = model.ErrGrantNotFound
	ErrDuplicateGrantID = model.ErrDuplicateGrantID
	ErrDuplicateGrant   = model.ErrDuplicateGrant
	ErrNoSuchScope      = model.ErrNoSuchScope
	ErrOwnAPI           = model.ErrOwnAPI
	ErrNotRequested     = model.ErrNotRequested
	ErrScopeInUse       = model.ErrScopeInUse
)

func NewAPI(id APIID, app AppID, values APIValues, by AccountID, now time.Time) (*API, error) {
	return model.NewAPI(id, app, values, by, now)
}

func NewSelfAPI(now time.Time) *API { return model.NewSelfAPI(now) }

func RestoreAPI(s APISnapshot) *API { return model.RestoreAPI(s) }

func NewApp(id AppID, values AppValues, by AccountID, now time.Time) (*App, error) {
	return model.NewApp(id, values, by, now)
}

func RestoreApp(s AppSnapshot) *App { return model.RestoreApp(s) }

// NewSSOSettings: settings is the schemes the server allows (HTTPOrHTTPS in development or with
// ALLOW_HTTP_URLS); public apps' redirect URIs follow them.
func NewSSOSettings(app AppID, values SSOValues, by AccountID, settings Schemes, now time.Time) (*SSOSettings, error) {
	return model.NewSSOSettings(app, values, by, settings, now)
}

func RestoreSSOSettings(s SSOSettingsSnapshot) *SSOSettings { return model.RestoreSSOSettings(s) }

func NewGrant(id GrantID, app *App, api *API, request GrantRequest, by AccountID, now time.Time) (*Grant, error) {
	return model.NewGrant(id, app, api, request, by, now)
}

func RestoreGrant(s GrantSnapshot) *Grant { return model.RestoreGrant(s) }

// NoConsent is the consent of a person who has allowed the app nothing yet.
func NoConsent(id ConsentID) *Consent { return model.NoConsent(id) }

func NewConsentID(app AppID, account AccountID) (ConsentID, error) {
	return value.NewConsentID(app, account)
}

func RestoreConsent(s ConsentSnapshot) *Consent { return model.RestoreConsent(s) }

// Repositories (internal/repository)

type (
	APIRepository   = repository.APIRepository
	AppRepository   = repository.AppRepository
	GrantRepository = repository.GrantRepository

	SSOSettingsRepository = repository.SSOSettingsRepository
	ConsentRepository     = repository.ConsentRepository
)
