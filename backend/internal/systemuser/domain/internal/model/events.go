package model

import "github.com/IT-TEPPEN/auth/internal/systemuser/domain/internal/value"

// Event is a change to a system user. A change that leaves everything as it was makes no event.
type Event interface{ systemUserEvent() }

type SystemUserCreated struct {
	By         value.AccountID
	SystemUser value.ID
	App        value.AppID
	Name       value.Name
}

type SystemUserRenamed struct {
	By            value.AccountID
	SystemUser    value.ID
	Before, After value.Name
}

type SystemUserActiveChanged struct {
	By         value.AccountID
	SystemUser value.ID
	Active     bool
}

type SystemUserDeleted struct {
	By         value.AccountID
	SystemUser value.ID
	Name       value.Name
}

type ManagerAdded struct {
	By         value.AccountID
	SystemUser value.ID
	Account    value.AccountID
}

type ManagerRemoved struct {
	By         value.AccountID
	SystemUser value.ID
	Account    value.AccountID
}

// ScopesChanged has the scopes before and after, each ordered by API, then by name.
type ScopesChanged struct {
	By            value.AccountID
	SystemUser    value.ID
	Before, After []value.Scope
}

func (SystemUserCreated) systemUserEvent()       {}
func (ScopesChanged) systemUserEvent()           {}
func (SystemUserRenamed) systemUserEvent()       {}
func (SystemUserActiveChanged) systemUserEvent() {}
func (SystemUserDeleted) systemUserEvent()       {}
func (ManagerAdded) systemUserEvent()            {}
func (ManagerRemoved) systemUserEvent()          {}
