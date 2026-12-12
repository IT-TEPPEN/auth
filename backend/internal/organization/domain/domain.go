// Package domain is the public entry point of the organization context's domain layer.
package domain

import (
	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/repository"
	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/value"
)

// Value objects (internal/value)

type (
	ID              = value.ID
	Name            = value.Name
	Kind            = value.Kind
	ValidationError = value.ValidationError
	AccountID       = value.AccountID
)

const (
	KindTooShort = value.KindTooShort
	KindTooLong  = value.KindTooLong
)

var (
	ErrInvalidID        = value.ErrInvalidID
	ErrInvalidAccountID = value.ErrInvalidAccountID
)

func NewID(v int64) (ID, error) { return value.NewID(v) }

func NewName(s string) (Name, error) { return value.NewName(s) }

func NewAccountID(v int64) (AccountID, error) { return value.NewAccountID(v) }

// The aggregate (internal/model)

type (
	Hierarchy    = model.Hierarchy
	Organization = model.Organization
	Snapshot     = model.Snapshot

	Event               = model.Event
	OrganizationAdded   = model.OrganizationAdded
	OrganizationRemoved = model.OrganizationRemoved
)

var (
	ErrNotFound       = model.ErrNotFound
	ErrParentNotFound = model.ErrParentNotFound
	ErrDuplicateName  = model.ErrDuplicateName
	ErrHasChildren    = model.ErrHasChildren
)

func NewHierarchy() *Hierarchy { return model.NewHierarchy() }

// Persistence. Restore... skips validation; only this context's domain and infra may call it (checked by archtest).

func RestoreID(v int64) ID { return value.RestoreID(v) }

func RestoreHierarchy(saved []Snapshot) *Hierarchy { return model.RestoreHierarchy(saved) }

// Repositories (internal/repository)

type OrganizationRepository = repository.OrganizationRepository
