// Package domain is the public entry point of the group context's domain layer: groups of people
// who use things together, such as secrets (ADR-022).
package domain

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/group/domain/internal/repository"
	"github.com/IT-TEPPEN/auth/internal/group/domain/internal/value"
)

// Value objects (internal/value)

type (
	GroupID      = value.GroupID
	SystemUserID = value.SystemUserID
	AccountID    = value.AccountID
	GroupName    = value.GroupName
	Description  = value.Description
	GroupValues  = value.GroupValues
	GroupChange  = value.GroupChange

	Kind            = value.Kind
	Violation       = value.Violation
	FieldViolation  = value.FieldViolation
	ValidationError = value.ValidationError
	Violations      = value.Violations
)

const (
	GroupIDPrefix       = value.GroupIDPrefix
	GroupIDRandomLength = value.GroupIDRandomLength

	KindTooShort = value.KindTooShort
	KindTooLong  = value.KindTooLong
)

var (
	ErrInvalidGroupID      = value.ErrInvalidGroupID
	ErrInvalidAccountID    = value.ErrInvalidAccountID
	ErrInvalidSystemUserID = value.ErrInvalidSystemUserID
)

func NewGroupID(s string) (GroupID, error) { return value.NewGroupID(s) }

func NewAccountID(v int64) (AccountID, error) { return value.NewAccountID(v) }

func NewSystemUserID(s string) (SystemUserID, error) { return value.NewSystemUserID(s) }

func NewGroupName(s string) (GroupName, error) { return value.NewGroupName(s) }

func NewDescription(s string) (Description, error) { return value.NewDescription(s) }

// Restore... skip validation; only this context's domain and infra may call them (checked by archtest).

func RestoreGroupID(s string) GroupID { return value.RestoreGroupID(s) }

func RestoreAccountID(v int64) AccountID { return value.RestoreAccountID(v) }

func RestoreSystemUserID(s string) SystemUserID { return value.RestoreSystemUserID(s) }

func RestoreGroupName(s string) GroupName { return value.RestoreGroupName(s) }

func RestoreDescription(s string) Description { return value.RestoreDescription(s) }

// Entities (internal/model)

type (
	Group         = model.Group
	GroupSnapshot = model.GroupSnapshot

	Event        = model.Event
	GroupCreated = model.GroupCreated
	GroupChanged = model.GroupChanged
	GroupDeleted = model.GroupDeleted

	MemberAdded    = model.MemberAdded
	MemberRemoved  = model.MemberRemoved
	ManagerAdded   = model.ManagerAdded
	ManagerRemoved = model.ManagerRemoved

	SystemUserAdded   = model.SystemUserAdded
	SystemUserRemoved = model.SystemUserRemoved
)

var (
	ErrGroupNotFound    = model.ErrGroupNotFound
	ErrDuplicateGroupID = model.ErrDuplicateGroupID
	ErrVersionConflict  = model.ErrVersionConflict
	ErrNotMember        = model.ErrNotMember
	ErrNotManager       = model.ErrNotManager
	ErrLastManager      = model.ErrLastManager

	ErrSystemUserInAnotherGroup = model.ErrSystemUserInAnotherGroup
	ErrSystemUserNotInGroup     = model.ErrSystemUserNotInGroup
)

func NewGroup(id GroupID, values GroupValues, by AccountID, now time.Time) (*Group, error) {
	return model.NewGroup(id, values, by, now)
}

func RestoreGroup(s GroupSnapshot) *Group { return model.RestoreGroup(s) }

// Repositories (internal/repository)

type GroupRepository = repository.GroupRepository
