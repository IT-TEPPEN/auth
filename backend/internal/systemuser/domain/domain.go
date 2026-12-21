// Package domain is the public entry point of the system user context's domain layer.
package domain

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/systemuser/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain/internal/repository"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain/internal/value"
)

// Value objects (internal/value)

type (
	ID              = value.ID
	AppID           = value.AppID
	AccountID       = value.AccountID
	Name            = value.Name
	TriState        = value.TriState
	Filter          = value.Filter
	ValidationError = value.ValidationError
	Kind            = value.Kind
	Scope           = value.Scope
	Change          = value.Change
)

const (
	IDPrefix       = value.IDPrefix
	IDRandomLength = value.IDRandomLength

	KindRequired = value.KindRequired
	KindTooShort = value.KindTooShort
	KindTooLong  = value.KindTooLong
)

var (
	ErrInvalidID        = value.ErrInvalidID
	ErrInvalidAppID     = value.ErrInvalidAppID
	ErrInvalidAccountID = value.ErrInvalidAccountID
	ErrInvalidTriState  = value.ErrInvalidTriState
	ErrInvalidScope     = value.ErrInvalidScope

	Yes  = value.Yes
	No   = value.No
	Both = value.Both
)

func NewID(s string) (ID, error) { return value.NewID(s) }

func NewAppID(s string) (AppID, error) { return value.NewAppID(s) }

func NewAccountID(v int64) (AccountID, error) { return value.NewAccountID(v) }

func NewName(s string) (Name, error) { return value.NewName(s) }

func NewScope(api, name string) (Scope, error) { return value.NewScope(api, name) }

func ParseTriState(s string) (TriState, error) { return value.ParseTriState(s) }

func DefaultFilter() Filter { return value.DefaultFilter() }

// Entities (internal/model)

type (
	SystemUser         = model.SystemUser
	SystemUserSnapshot = model.SystemUserSnapshot

	Event                   = model.Event
	SystemUserCreated       = model.SystemUserCreated
	SystemUserRenamed       = model.SystemUserRenamed
	SystemUserActiveChanged = model.SystemUserActiveChanged
	SystemUserDeleted       = model.SystemUserDeleted
	ManagerAdded            = model.ManagerAdded
	ManagerRemoved          = model.ManagerRemoved
	ScopesChanged           = model.ScopesChanged
)

var (
	ErrNotFound        = model.ErrNotFound
	ErrDeleted         = model.ErrDeleted
	ErrVersionConflict = model.ErrVersionConflict
	ErrDuplicateName   = model.ErrDuplicateName
	ErrNotManager      = model.ErrNotManager
	ErrLastManager     = model.ErrLastManager

	ErrScopeNotAssignable = model.ErrScopeNotAssignable
)

func NewSystemUser(id ID, app AppID, name Name, owner AccountID, now time.Time) (*SystemUser, error) {
	return model.NewSystemUser(id, app, name, owner, now)
}

// Persistence. Restore... skips validation; only this context's domain and infra may call it (checked by archtest).

func RestoreID(s string) ID { return value.RestoreID(s) }

func RestoreAppID(s string) AppID { return value.RestoreAppID(s) }

func RestoreAccountID(v int64) AccountID { return value.RestoreAccountID(v) }

func RestoreName(s string) Name { return value.RestoreName(s) }

func RestoreScope(api, name string) Scope { return value.RestoreScope(api, name) }

func RestoreSystemUser(s SystemUserSnapshot) *SystemUser { return model.RestoreSystemUser(s) }

// Repositories (internal/repository)

type SystemUserRepository = repository.SystemUserRepository
