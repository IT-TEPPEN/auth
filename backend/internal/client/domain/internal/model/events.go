package model

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

// Event is a change to an API, an app, a grant or SSO settings. A change that leaves everything as it was makes no event.
type Event interface{ clientEvent() }

// APIRegistered: an owner of the app, or an administrator, made the app's API.
type APIRegistered struct {
	By     value.AccountID
	API    value.APIID
	App    value.AppID
	Scopes []value.Scope
}

// APIChanged: an owner of the app, or an administrator, changed its API. Fields that did not change are the same before and after.
type APIChanged struct {
	By                                  value.AccountID
	API                                 value.APIID
	NameBefore, NameAfter               value.APIName
	DescriptionBefore, DescriptionAfter value.Description
	ScopesBefore, ScopesAfter           []value.Scope
}

// SelfAPICreated: the server registered the auth app's own API, not a person.
type SelfAPICreated struct {
	API    value.APIID
	Scopes []value.Scope
}

// SelfAPIChanged: the server brought the auth app's own API in line with the code.
type SelfAPIChanged struct {
	API                       value.APIID
	ScopesBefore, ScopesAfter []value.Scope
}

// TokenGrantReceiverApproved and TokenGrantReceiverWithdrawn: an administrator decided whether the API
// receives token grants (ADR-010 §1.3). Types are those it receives from now on.
type TokenGrantReceiverApproved struct {
	By    value.AccountID
	API   value.APIID
	Types []value.AuthorizationDetailsType
}

type TokenGrantReceiverWithdrawn struct {
	By  value.AccountID
	API value.APIID
}

// AppCreated: a person made an app and became its owner.
type AppCreated struct {
	By   value.AccountID
	App  value.AppID
	Name value.AppName
	URL  value.AppURL
}

// AppChanged: an owner or an administrator changed the name, the description or the URL.
// Fields that did not change are the same before and after.
type AppChanged struct {
	By                                  value.AccountID
	App                                 value.AppID
	NameBefore, NameAfter               value.AppName
	DescriptionBefore, DescriptionAfter value.Description
	URLBefore, URLAfter                 value.AppURL
}

// OwnerAdded and OwnerRemoved: an owner or an administrator changed who owns the app.
type OwnerAdded struct {
	By, Account value.AccountID
	App         value.AppID
}

type OwnerRemoved struct {
	By, Account value.AccountID
	App         value.AppID
}

// GrantFacts name a grant in its events: which app uses which scope of which API, and how.
type GrantFacts struct {
	ID    value.GrantID
	App   value.AppID
	API   value.APIID
	Scope value.ScopeName
	Mode  value.GrantMode
}

// GrantRequested: an owner of the app, or an administrator, asked for a scope (again, after a refusal).
type GrantRequested struct {
	By    value.AccountID
	Grant GrantFacts
}

// GrantApproved and GrantRejected: an owner of the API's app, or an administrator, decided.
type GrantApproved struct {
	By    value.AccountID
	Grant GrantFacts
}

// GrantApprovedByPolicy: the scope's grant policy let the app have it, so the request was approved
// as it was made, by nobody (ADR-026 §4).
type GrantApprovedByPolicy struct {
	Grant  GrantFacts
	Policy value.GrantPolicy
}

type GrantRejected struct {
	By    value.AccountID
	Grant GrantFacts
}

// GrantRevoked: either side ended the grant; Status is what it was.
type GrantRevoked struct {
	By     value.AccountID
	Grant  GrantFacts
	Status value.GrantStatus
}

func (APIRegistered) clientEvent()               {}
func (APIChanged) clientEvent()                  {}
func (SelfAPICreated) clientEvent()              {}
func (SelfAPIChanged) clientEvent()              {}
func (TokenGrantReceiverApproved) clientEvent()  {}
func (TokenGrantReceiverWithdrawn) clientEvent() {}
func (AppCreated) clientEvent()                  {}
func (AppChanged) clientEvent()                  {}
func (OwnerAdded) clientEvent()                  {}
func (OwnerRemoved) clientEvent()                {}
func (GrantRequested) clientEvent()              {}
func (GrantApproved) clientEvent()               {}
func (GrantApprovedByPolicy) clientEvent()       {}
func (GrantRejected) clientEvent()               {}
func (GrantRevoked) clientEvent()                {}

// AppApprovalRequested: an owner requested the approval (ADR-026 §8). URL is where the key was taken
// from, zero if the owner pasted it.
type AppApprovalRequested struct {
	By         value.AccountID
	App        value.AppID
	Key        value.PublicKey
	URL        value.AppURL
	Repository value.RepositoryURL
}

func (AppApprovalRequested) clientEvent() {}

// AppApproved: an administrator approved the app with a request's key (ADR-026 §8). Replaced is
// the key it had, zero if it had none.
type AppApproved struct {
	By         value.AccountID
	App        value.AppID
	Key        value.PublicKey
	URL        value.AppURL
	Repository value.RepositoryURL
	Replaced   value.PublicKey
}

func (AppApproved) clientEvent() {}

type AppApprovalRejected struct {
	By         value.AccountID
	App        value.AppID
	Key        value.PublicKey
	URL        value.AppURL
	Repository value.RepositoryURL
}

func (AppApprovalRejected) clientEvent() {}

type AppApprovalWithdrawn struct {
	By  value.AccountID
	App value.AppID
	Key value.PublicKey
}

func (AppApprovalWithdrawn) clientEvent() {}

type AppStopped struct {
	By  value.AccountID
	App value.AppID
}

func (AppStopped) clientEvent() {}

type AppResumed struct {
	By  value.AccountID
	App value.AppID
}

func (AppResumed) clientEvent() {}

// SSOSettingsCreated: an owner of the app, or an administrator, set the app up for SSO.
type SSOSettingsCreated struct {
	By                     value.AccountID
	App                    value.AppID
	ClientType             value.ClientType
	RedirectURIs           []value.RedirectURI
	PostLogoutRedirectURIs []value.RedirectURI
}

// SSOSettingsChanged: an owner of the app, or an administrator, changed its SSO settings. Fields
// that did not change are the same before and after. Making the app public removed its
// client_secrets.
type SSOSettingsChanged struct {
	By                                                        value.AccountID
	App                                                       value.AppID
	ClientTypeBefore, ClientTypeAfter                         value.ClientType
	RedirectURIsBefore, RedirectURIsAfter                     []value.RedirectURI
	PostLogoutRedirectURIsBefore, PostLogoutRedirectURIsAfter []value.RedirectURI
	ClientSecretsRemoved                                      []value.ClientSecretID
}

// ClientSecretIssued, ClientSecretActiveSet and ClientSecretRemoved: an owner of the app, or an
// administrator, changed its client_secrets. They carry no value or hash.
type ClientSecretIssued struct {
	By           value.AccountID
	App          value.AppID
	ClientSecret value.ClientSecretID
	Name         value.ClientSecretName
	ExpiresAt    time.Time
}

type ClientSecretActiveSet struct {
	By           value.AccountID
	App          value.AppID
	ClientSecret value.ClientSecretID
	Name         value.ClientSecretName
	Active       bool
}

type ClientSecretRemoved struct {
	By           value.AccountID
	App          value.AppID
	ClientSecret value.ClientSecretID
	Name         value.ClientSecretName
}

func (SSOSettingsCreated) clientEvent()    {}
func (SSOSettingsChanged) clientEvent()    {}
func (ClientSecretIssued) clientEvent()    {}
func (ClientSecretActiveSet) clientEvent() {}
func (ClientSecretRemoved) clientEvent()   {}

// ConsentGiven: a person allowed an app more scopes on the consent screen (ADR-026 §5). Scopes
// are all they have allowed it now.
type ConsentGiven struct {
	Account value.AccountID
	App     value.AppID
	Added   []value.APIScope
	Scopes  []value.APIScope
}

func (ConsentGiven) clientEvent() {}

// ConsentRevoked: a person took back what they allowed an app (ADR-026 §5).
type ConsentRevoked struct {
	Account value.AccountID
	App     value.AppID
	Scopes  []value.APIScope
}

func (ConsentRevoked) clientEvent() {}
