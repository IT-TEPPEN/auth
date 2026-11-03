// Package domain is the public entry point of the organization context's domain layer.
package domain

import (
	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/policy"
	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/repository"
	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/value"
)

// Value objects (internal/value)

type (
	ID              = value.ID
	Name            = value.Name
	Kind            = value.Kind
	ValidationError = value.ValidationError
)

const (
	KindTooShort = value.KindTooShort
	KindTooLong  = value.KindTooLong
)

var ErrInvalidID = value.ErrInvalidID

func NewID(v int64) (ID, error) { return value.NewID(v) }

func NewName(s string) (Name, error) { return value.NewName(s) }

// Entities (internal/model)

type Organization = model.Organization

var (
	ErrParentNotFound = model.ErrParentNotFound
	ErrDuplicateName  = model.ErrDuplicateName
	ErrHasChildren    = model.ErrHasChildren
)

func NewOrganization(id ID, name Name, parent *ID) (*Organization, error) {
	return model.NewOrganization(id, name, parent)
}

// Persistence. Restore... skips validation; only this context's domain and infra may call it (checked by archtest).

func RestoreID(v int64) ID { return value.RestoreID(v) }

func RestoreName(s string) Name { return value.RestoreName(s) }

func RestoreOrganization(id ID, name Name, parent *ID) *Organization {
	return model.RestoreOrganization(id, name, parent)
}

// Domain rules (internal/policy)

func CheckAddition(existing []*Organization, o *Organization) error {
	return policy.CheckAddition(existing, o)
}

func CheckRemoval(descendants []*Organization) error { return policy.CheckRemoval(descendants) }

// Repositories (internal/repository)

type Repository = repository.Repository
