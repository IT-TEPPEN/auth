// Package app is the public entry point of the system user context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/usecase"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// Ports

type (
	AccountStatusPort = port.AccountStatusPort
	AppPort           = port.AppPort
	App               = port.App
	APIPort           = port.APIPort
	APIScope          = port.APIScope
)

// AuditEventOf is what the repository records in the audit log for each event of a change (ADR-012).
func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }

// Use cases

type (
	ListSystemUsersUsecase = usecase.ListSystemUsersUsecase
	ListSystemUsersDeps    = usecase.ListSystemUsersDeps
	ListSystemUsersInput   = usecase.ListSystemUsersInput
	ListSystemUsersOutput  = usecase.ListSystemUsersOutput

	GetSystemUserUsecase = usecase.GetSystemUserUsecase
	GetSystemUserDeps    = usecase.GetSystemUserDeps
	GetSystemUserInput   = usecase.GetSystemUserInput
	GetSystemUserOutput  = usecase.GetSystemUserOutput

	CreateSystemUserUsecase = usecase.CreateSystemUserUsecase
	CreateSystemUserDeps    = usecase.CreateSystemUserDeps
	CreateSystemUserInput   = usecase.CreateSystemUserInput
	CreateSystemUserOutput  = usecase.CreateSystemUserOutput

	ChangeSystemUserUsecase = usecase.ChangeSystemUserUsecase
	ChangeSystemUserDeps    = usecase.ChangeSystemUserDeps
	ChangeSystemUserInput   = usecase.ChangeSystemUserInput
	ChangeSystemUserOutput  = usecase.ChangeSystemUserOutput

	DeleteSystemUserUsecase = usecase.DeleteSystemUserUsecase
	DeleteSystemUserDeps    = usecase.DeleteSystemUserDeps
	DeleteSystemUserInput   = usecase.DeleteSystemUserInput

	AddManagerUsecase = usecase.AddManagerUsecase
	AddManagerDeps    = usecase.AddManagerDeps
	AddManagerInput   = usecase.AddManagerInput
	AddManagerOutput  = usecase.AddManagerOutput

	RemoveManagerUsecase = usecase.RemoveManagerUsecase
	RemoveManagerDeps    = usecase.RemoveManagerDeps
	RemoveManagerInput   = usecase.RemoveManagerInput
	RemoveManagerOutput  = usecase.RemoveManagerOutput

	FindSystemUserInternalUsecase = usecase.FindSystemUserInternalUsecase
	FindSystemUserInternalDeps    = usecase.FindSystemUserInternalDeps
	FindSystemUserInternalInput   = usecase.FindSystemUserInternalInput
	FindSystemUserInternalOutput  = usecase.FindSystemUserInternalOutput

	ListAssignableScopesUsecase = usecase.ListAssignableScopesUsecase
	ListAssignableScopesDeps    = usecase.ListAssignableScopesDeps
	ListAssignableScopesInput   = usecase.ListAssignableScopesInput
	ListAssignableScopesOutput  = usecase.ListAssignableScopesOutput

	DescribeSystemUsersUsecase = usecase.DescribeSystemUsersUsecase
	DescribeSystemUsersDeps    = usecase.DescribeSystemUsersDeps
	DescribeSystemUsersInput   = usecase.DescribeSystemUsersInput
	DescribeSystemUsersOutput  = usecase.DescribeSystemUsersOutput
	Description                = usecase.Description
	ScopeState                 = usecase.ScopeState
	ScopeInput                 = usecase.ScopeInput

	ListSolelyManagedSystemUsersInternalUsecase = usecase.ListSolelyManagedSystemUsersInternalUsecase
	ListSolelyManagedSystemUsersInternalDeps    = usecase.ListSolelyManagedSystemUsersInternalDeps
	ListSolelyManagedSystemUsersInternalInput   = usecase.ListSolelyManagedSystemUsersInternalInput
	ListSolelyManagedSystemUsersInternalOutput  = usecase.ListSolelyManagedSystemUsersInternalOutput

	DeactivateUnmanagedSystemUserInternalUsecase = usecase.DeactivateUnmanagedSystemUserInternalUsecase
	DeactivateUnmanagedSystemUserInternalDeps    = usecase.DeactivateUnmanagedSystemUserInternalDeps
	DeactivateUnmanagedSystemUserInternalInput   = usecase.DeactivateUnmanagedSystemUserInternalInput

	DeleteUnmanagedSystemUserInternalUsecase = usecase.DeleteUnmanagedSystemUserInternalUsecase
	DeleteUnmanagedSystemUserInternalDeps    = usecase.DeleteUnmanagedSystemUserInternalDeps
	DeleteUnmanagedSystemUserInternalInput   = usecase.DeleteUnmanagedSystemUserInternalInput

	RemoveManagerFromAllSystemUsersInternalUsecase = usecase.RemoveManagerFromAllSystemUsersInternalUsecase
	RemoveManagerFromAllSystemUsersInternalDeps    = usecase.RemoveManagerFromAllSystemUsersInternalDeps
	RemoveManagerFromAllSystemUsersInternalInput   = usecase.RemoveManagerFromAllSystemUsersInternalInput
	RemoveManagerFromAllSystemUsersInternalOutput  = usecase.RemoveManagerFromAllSystemUsersInternalOutput
)

func NewListSystemUsersUsecase(deps ListSystemUsersDeps) *ListSystemUsersUsecase {
	return usecase.NewListSystemUsersUsecase(deps)
}

func NewGetSystemUserUsecase(deps GetSystemUserDeps) *GetSystemUserUsecase {
	return usecase.NewGetSystemUserUsecase(deps)
}

func NewCreateSystemUserUsecase(deps CreateSystemUserDeps) *CreateSystemUserUsecase {
	return usecase.NewCreateSystemUserUsecase(deps)
}

func NewChangeSystemUserUsecase(deps ChangeSystemUserDeps) *ChangeSystemUserUsecase {
	return usecase.NewChangeSystemUserUsecase(deps)
}

func NewDeleteSystemUserUsecase(deps DeleteSystemUserDeps) *DeleteSystemUserUsecase {
	return usecase.NewDeleteSystemUserUsecase(deps)
}

func NewAddManagerUsecase(deps AddManagerDeps) *AddManagerUsecase {
	return usecase.NewAddManagerUsecase(deps)
}

func NewRemoveManagerUsecase(deps RemoveManagerDeps) *RemoveManagerUsecase {
	return usecase.NewRemoveManagerUsecase(deps)
}

func NewFindSystemUserInternalUsecase(deps FindSystemUserInternalDeps) *FindSystemUserInternalUsecase {
	return usecase.NewFindSystemUserInternalUsecase(deps)
}

func NewListAssignableScopesUsecase(deps ListAssignableScopesDeps) *ListAssignableScopesUsecase {
	return usecase.NewListAssignableScopesUsecase(deps)
}

func NewDescribeSystemUsersUsecase(deps DescribeSystemUsersDeps) *DescribeSystemUsersUsecase {
	return usecase.NewDescribeSystemUsersUsecase(deps)
}

func NewListSolelyManagedSystemUsersInternalUsecase(deps ListSolelyManagedSystemUsersInternalDeps) *ListSolelyManagedSystemUsersInternalUsecase {
	return usecase.NewListSolelyManagedSystemUsersInternalUsecase(deps)
}

func NewDeactivateUnmanagedSystemUserInternalUsecase(deps DeactivateUnmanagedSystemUserInternalDeps) *DeactivateUnmanagedSystemUserInternalUsecase {
	return usecase.NewDeactivateUnmanagedSystemUserInternalUsecase(deps)
}

func NewDeleteUnmanagedSystemUserInternalUsecase(deps DeleteUnmanagedSystemUserInternalDeps) *DeleteUnmanagedSystemUserInternalUsecase {
	return usecase.NewDeleteUnmanagedSystemUserInternalUsecase(deps)
}

func NewRemoveManagerFromAllSystemUsersInternalUsecase(deps RemoveManagerFromAllSystemUsersInternalDeps) *RemoveManagerFromAllSystemUsersInternalUsecase {
	return usecase.NewRemoveManagerFromAllSystemUsersInternalUsecase(deps)
}

// Errors

var (
	ErrNotFound            = usecase.ErrNotFound
	ErrAppNotFound         = usecase.ErrAppNotFound
	ErrNotAllowedCreate    = usecase.ErrNotAllowedCreate
	ErrAppNotApproved      = usecase.ErrAppNotApproved
	ErrNotAllowedUpdate    = usecase.ErrNotAllowedUpdate
	ErrNotAllowedRead      = usecase.ErrNotAllowedRead
	ErrNotAllowedDelete    = usecase.ErrNotAllowedDelete
	ErrManagerNotFound     = usecase.ErrManagerNotFound
	ErrNoActiveManagerLeft = usecase.ErrNoActiveManagerLeft
)
