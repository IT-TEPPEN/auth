package model

import "github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"

// Event is a change to an API or an app. A change that leaves everything as it was makes no event.
type Event interface{ clientEvent() }

// APIRegistered: an owner of the app, or an administrator, made the app's API.
type APIRegistered struct {
	By         value.AccountID
	API        value.APIID
	App        value.AppID
	Identifier value.Identifier
	Scopes     []value.Scope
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
	API        value.APIID
	Identifier value.Identifier
	Scopes     []value.Scope
}

// SelfAPIChanged: the server brought the auth app's own API in line with ISSUER_URL and the code.
type SelfAPIChanged struct {
	API                               value.APIID
	IdentifierBefore, IdentifierAfter value.Identifier
	ScopesBefore, ScopesAfter         []value.Scope
}

// APIIdentifierReissued: the server gave an app's API the identifier of the current ISSUER_URL.
type APIIdentifierReissued struct {
	API                               value.APIID
	IdentifierBefore, IdentifierAfter value.Identifier
}

// AppCreated: a person made an app and became its owner.
type AppCreated struct {
	By   value.AccountID
	App  value.AppID
	Name value.AppName
}

// AppChanged: an owner or an administrator changed the name or the description. Fields that did
// not change are the same before and after.
type AppChanged struct {
	By                                  value.AccountID
	App                                 value.AppID
	NameBefore, NameAfter               value.AppName
	DescriptionBefore, DescriptionAfter value.Description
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

func (APIRegistered) clientEvent()         {}
func (APIChanged) clientEvent()            {}
func (SelfAPICreated) clientEvent()        {}
func (SelfAPIChanged) clientEvent()        {}
func (APIIdentifierReissued) clientEvent() {}
func (AppCreated) clientEvent()            {}
func (AppChanged) clientEvent()            {}
func (OwnerAdded) clientEvent()            {}
func (OwnerRemoved) clientEvent()          {}
