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
	AccountID       = value.AccountID
	Name            = value.Name
	ApplicationURL  = value.ApplicationURL
	AccessKeyID     = value.AccessKeyID
	AccessKeyName   = value.AccessKeyName
	Description     = value.Description
	AccessKeySecret = value.AccessKeySecret
	AccessKeyHash   = value.AccessKeyHash
	TimeUnit        = value.TimeUnit
	KeyLifetime     = value.KeyLifetime
	TriState        = value.TriState
	Filter          = value.Filter
	ValidationError = value.ValidationError
	Kind            = value.Kind
)

const (
	IDPrefix                    = value.IDPrefix
	IDRandomLength              = value.IDRandomLength
	AccessKeySecretRandomLength = value.AccessKeySecretRandomLength

	KindRequired      = value.KindRequired
	KindTooShort      = value.KindTooShort
	KindTooLong       = value.KindTooLong
	KindInvalidChoice = value.KindInvalidChoice
	KindNotPositive   = value.KindNotPositive
	KindTooLarge      = value.KindTooLarge
)

var (
	ErrInvalidID              = value.ErrInvalidID
	ErrInvalidAccountID       = value.ErrInvalidAccountID
	ErrInvalidAccessKeyID     = value.ErrInvalidAccessKeyID
	ErrInvalidAccessKeySecret = value.ErrInvalidAccessKeySecret
	ErrInvalidTriState        = value.ErrInvalidTriState

	Yes  = value.Yes
	No   = value.No
	Both = value.Both
)

func NewID(s string) (ID, error) { return value.NewID(s) }

func NewAccountID(v int64) (AccountID, error) { return value.NewAccountID(v) }

func NewName(s string) (Name, error) { return value.NewName(s) }

func NewApplicationURLs(ss []string) ([]ApplicationURL, error) { return value.NewApplicationURLs(ss) }

func NewAccessKeyID(s string) (AccessKeyID, error) { return value.NewAccessKeyID(s) }

func NewAccessKeyName(s *string) (AccessKeyName, error) { return value.NewAccessKeyName(s) }

func NewDescription(s *string) Description { return value.NewDescription(s) }

func NewAccessKeySecret(random string) (AccessKeySecret, error) {
	return value.NewAccessKeySecret(random)
}

func HashAccessKey(raw string) AccessKeyHash { return value.HashAccessKey(raw) }

func NewKeyLifetime(amount *int64, unit *string) (KeyLifetime, error) {
	return value.NewKeyLifetime(amount, unit)
}

func TimeUnitNames() []string { return value.TimeUnitNames() }

func ParseTriState(s string) (TriState, error) { return value.ParseTriState(s) }

func DefaultFilter() Filter { return value.DefaultFilter() }

// Entities (internal/model)

type (
	SystemUser         = model.SystemUser
	SystemUserSnapshot = model.SystemUserSnapshot
	AccessKey          = model.AccessKey
	AccessKeySnapshot  = model.AccessKeySnapshot

	Event                           = model.Event
	SystemUserCreated               = model.SystemUserCreated
	SystemUserRenamed               = model.SystemUserRenamed
	ApplicationURLsChanged          = model.ApplicationURLsChanged
	SystemUserActiveChanged         = model.SystemUserActiveChanged
	SystemUserDeleted               = model.SystemUserDeleted
	SystemUserDeletedWithAccessKeys = model.SystemUserDeletedWithAccessKeys
	ManagerAdded                    = model.ManagerAdded
	ManagerRemoved                  = model.ManagerRemoved
	AccessKeyIssued                 = model.AccessKeyIssued
	AccessKeyActiveChanged          = model.AccessKeyActiveChanged
	AccessKeyRemoved                = model.AccessKeyRemoved
)

var (
	ErrNotFound          = model.ErrNotFound
	ErrDeleted           = model.ErrDeleted
	ErrDuplicateName     = model.ErrDuplicateName
	ErrHasAccessKeys     = model.ErrHasAccessKeys
	ErrAccessKeyNotFound = model.ErrAccessKeyNotFound
	ErrInvalidAccessKey  = model.ErrInvalidAccessKey
	ErrNotManager        = model.ErrNotManager
	ErrLastManager       = model.ErrLastManager
)

func NewSystemUser(id ID, name Name, owner AccountID, urls []ApplicationURL, now time.Time) (*SystemUser, error) {
	return model.NewSystemUser(id, name, owner, urls, now)
}

// Persistence. Restore... skips validation; only this context's domain and infra may call it (checked by archtest).

func RestoreID(s string) ID { return value.RestoreID(s) }

func RestoreAccountID(v int64) AccountID { return value.RestoreAccountID(v) }

func RestoreName(s string) Name { return value.RestoreName(s) }

func RestoreApplicationURL(s string) ApplicationURL { return value.RestoreApplicationURL(s) }

func RestoreAccessKeyID(s string) AccessKeyID { return value.RestoreAccessKeyID(s) }

func RestoreAccessKeyName(s string) AccessKeyName { return value.RestoreAccessKeyName(s) }

func RestoreDescription(s *string) Description { return value.RestoreDescription(s) }

func RestoreAccessKeyHash(s string) AccessKeyHash { return value.RestoreAccessKeyHash(s) }

func RestoreSystemUser(s SystemUserSnapshot) *SystemUser { return model.RestoreSystemUser(s) }

// Repositories (internal/repository)

type SystemUserRepository = repository.SystemUserRepository
