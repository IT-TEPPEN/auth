package model

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/systemuser/domain/internal/value"
)

// Event is a change to a system user. A change that leaves everything as it was makes no event.
type Event interface{ systemUserEvent() }

type SystemUserCreated struct {
	By              value.AccountID
	SystemUser      value.ID
	Name            value.Name
	ApplicationURLs []value.ApplicationURL
}

type SystemUserRenamed struct {
	By            value.AccountID
	SystemUser    value.ID
	Before, After value.Name
}

type ApplicationURLsChanged struct {
	By            value.AccountID
	SystemUser    value.ID
	Before, After []value.ApplicationURL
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

type SystemUserDeletedWithAccessKeys struct {
	By                value.AccountID
	SystemUser        value.ID
	Name              value.Name
	RemovedAccessKeys int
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

type AccessKeyIssued struct {
	By         value.AccountID
	SystemUser value.ID
	AccessKey  value.AccessKeyID
	Name       value.AccessKeyName
	ExpiresAt  *time.Time
}

type AccessKeyActiveChanged struct {
	By         value.AccountID
	SystemUser value.ID
	AccessKey  value.AccessKeyID
	Active     bool
}

type AccessKeyRemoved struct {
	By         value.AccountID
	SystemUser value.ID
	AccessKey  value.AccessKeyID
	Name       value.AccessKeyName
}

func (SystemUserCreated) systemUserEvent()               {}
func (SystemUserRenamed) systemUserEvent()               {}
func (ApplicationURLsChanged) systemUserEvent()          {}
func (SystemUserActiveChanged) systemUserEvent()         {}
func (SystemUserDeleted) systemUserEvent()               {}
func (SystemUserDeletedWithAccessKeys) systemUserEvent() {}
func (ManagerAdded) systemUserEvent()                    {}
func (ManagerRemoved) systemUserEvent()                  {}
func (AccessKeyIssued) systemUserEvent()                 {}
func (AccessKeyActiveChanged) systemUserEvent()          {}
func (AccessKeyRemoved) systemUserEvent()                {}
