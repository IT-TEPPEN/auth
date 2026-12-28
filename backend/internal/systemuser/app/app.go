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

	FindSystemUserUsecase = usecase.FindSystemUserUsecase
	FindSystemUserDeps    = usecase.FindSystemUserDeps
	FindSystemUserInput   = usecase.FindSystemUserInput
	FindSystemUserOutput  = usecase.FindSystemUserOutput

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

	ListSolelyManagedSystemUsersUsecase = usecase.ListSolelyManagedSystemUsersUsecase
	ListSolelyManagedSystemUsersDeps    = usecase.ListSolelyManagedSystemUsersDeps
	ListSolelyManagedSystemUsersInput   = usecase.ListSolelyManagedSystemUsersInput
	ListSolelyManagedSystemUsersOutput  = usecase.ListSolelyManagedSystemUsersOutput

	DeactivateUnmanagedSystemUserUsecase = usecase.DeactivateUnmanagedSystemUserUsecase
	DeactivateUnmanagedSystemUserDeps    = usecase.DeactivateUnmanagedSystemUserDeps
	DeactivateUnmanagedSystemUserInput   = usecase.DeactivateUnmanagedSystemUserInput

	DeleteUnmanagedSystemUserUsecase = usecase.DeleteUnmanagedSystemUserUsecase
	DeleteUnmanagedSystemUserDeps    = usecase.DeleteUnmanagedSystemUserDeps
	DeleteUnmanagedSystemUserInput   = usecase.DeleteUnmanagedSystemUserInput

	RemoveManagerFromAllSystemUsersUsecase = usecase.RemoveManagerFromAllSystemUsersUsecase
	RemoveManagerFromAllSystemUsersDeps    = usecase.RemoveManagerFromAllSystemUsersDeps
	RemoveManagerFromAllSystemUsersInput   = usecase.RemoveManagerFromAllSystemUsersInput
	RemoveManagerFromAllSystemUsersOutput  = usecase.RemoveManagerFromAllSystemUsersOutput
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

func NewFindSystemUserUsecase(deps FindSystemUserDeps) *FindSystemUserUsecase {
	return usecase.NewFindSystemUserUsecase(deps)
}

func NewListAssignableScopesUsecase(deps ListAssignableScopesDeps) *ListAssignableScopesUsecase {
	return usecase.NewListAssignableScopesUsecase(deps)
}

func NewDescribeSystemUsersUsecase(deps DescribeSystemUsersDeps) *DescribeSystemUsersUsecase {
	return usecase.NewDescribeSystemUsersUsecase(deps)
}

func NewListSolelyManagedSystemUsersUsecase(deps ListSolelyManagedSystemUsersDeps) *ListSolelyManagedSystemUsersUsecase {
	return usecase.NewListSolelyManagedSystemUsersUsecase(deps)
}

func NewDeactivateUnmanagedSystemUserUsecase(deps DeactivateUnmanagedSystemUserDeps) *DeactivateUnmanagedSystemUserUsecase {
	return usecase.NewDeactivateUnmanagedSystemUserUsecase(deps)
}

func NewDeleteUnmanagedSystemUserUsecase(deps DeleteUnmanagedSystemUserDeps) *DeleteUnmanagedSystemUserUsecase {
	return usecase.NewDeleteUnmanagedSystemUserUsecase(deps)
}

func NewRemoveManagerFromAllSystemUsersUsecase(deps RemoveManagerFromAllSystemUsersDeps) *RemoveManagerFromAllSystemUsersUsecase {
	return usecase.NewRemoveManagerFromAllSystemUsersUsecase(deps)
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
