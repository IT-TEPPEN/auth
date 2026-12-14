package model

import "github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"

// Event is a change to an API. A change that leaves everything as it was makes no event.
type Event interface{ apiEvent() }

// APIRegistered: an administrator registered an API.
type APIRegistered struct {
	By         value.AccountID
	API        value.APIID
	Identifier value.Identifier
	Scopes     []value.Scope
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

func (APIRegistered) apiEvent()  {}
func (SelfAPICreated) apiEvent() {}
func (SelfAPIChanged) apiEvent() {}
