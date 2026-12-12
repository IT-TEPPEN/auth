// Package app is the public entry point of the system user context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/usecase"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// Ports

type AccountStatusPort = port.AccountStatusPort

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

	RenameSystemUserUsecase = usecase.RenameSystemUserUsecase
	RenameSystemUserDeps    = usecase.RenameSystemUserDeps
	RenameSystemUserInput   = usecase.RenameSystemUserInput
	RenameSystemUserOutput  = usecase.RenameSystemUserOutput

	AddApplicationURLsUsecase = usecase.AddApplicationURLsUsecase
	AddApplicationURLsDeps    = usecase.AddApplicationURLsDeps
	AddApplicationURLsInput   = usecase.AddApplicationURLsInput
	AddApplicationURLsOutput  = usecase.AddApplicationURLsOutput

	RemoveApplicationURLsUsecase = usecase.RemoveApplicationURLsUsecase
	RemoveApplicationURLsDeps    = usecase.RemoveApplicationURLsDeps
	RemoveApplicationURLsInput   = usecase.RemoveApplicationURLsInput
	RemoveApplicationURLsOutput  = usecase.RemoveApplicationURLsOutput

	DeleteSystemUserUsecase = usecase.DeleteSystemUserUsecase
	DeleteSystemUserDeps    = usecase.DeleteSystemUserDeps
	DeleteSystemUserInput   = usecase.DeleteSystemUserInput

	SetSystemUserActiveUsecase = usecase.SetSystemUserActiveUsecase
	SetSystemUserActiveDeps    = usecase.SetSystemUserActiveDeps
	SetSystemUserActiveInput   = usecase.SetSystemUserActiveInput
	SetSystemUserActiveOutput  = usecase.SetSystemUserActiveOutput

	AddManagerUsecase    = usecase.AddManagerUsecase
	AddManagerDeps       = usecase.AddManagerDeps
	AddManagerInput      = usecase.AddManagerInput
	AddManagerOutput     = usecase.AddManagerOutput
	RemoveManagerUsecase = usecase.RemoveManagerUsecase
	RemoveManagerDeps    = usecase.RemoveManagerDeps
	RemoveManagerInput   = usecase.RemoveManagerInput
	RemoveManagerOutput  = usecase.RemoveManagerOutput

	ListAccessKeysUsecase     = usecase.ListAccessKeysUsecase
	ListAccessKeysDeps        = usecase.ListAccessKeysDeps
	ListAccessKeysInput       = usecase.ListAccessKeysInput
	ListAccessKeysOutput      = usecase.ListAccessKeysOutput
	GetAccessKeyUsecase       = usecase.GetAccessKeyUsecase
	GetAccessKeyDeps          = usecase.GetAccessKeyDeps
	GetAccessKeyInput         = usecase.GetAccessKeyInput
	GetAccessKeyOutput        = usecase.GetAccessKeyOutput
	IssueAccessKeyUsecase     = usecase.IssueAccessKeyUsecase
	IssueAccessKeyDeps        = usecase.IssueAccessKeyDeps
	IssueAccessKeyInput       = usecase.IssueAccessKeyInput
	IssueAccessKeyOutput      = usecase.IssueAccessKeyOutput
	SetAccessKeyActiveUsecase = usecase.SetAccessKeyActiveUsecase
	SetAccessKeyActiveDeps    = usecase.SetAccessKeyActiveDeps
	SetAccessKeyActiveInput   = usecase.SetAccessKeyActiveInput
	SetAccessKeyActiveOutput  = usecase.SetAccessKeyActiveOutput
	RemoveAccessKeyUsecase    = usecase.RemoveAccessKeyUsecase
	RemoveAccessKeyDeps       = usecase.RemoveAccessKeyDeps
	RemoveAccessKeyInput      = usecase.RemoveAccessKeyInput

	ListSolelyManagedSystemUsersUsecase    = usecase.ListSolelyManagedSystemUsersUsecase
	ListSolelyManagedSystemUsersDeps       = usecase.ListSolelyManagedSystemUsersDeps
	ListSolelyManagedSystemUsersInput      = usecase.ListSolelyManagedSystemUsersInput
	ListSolelyManagedSystemUsersOutput     = usecase.ListSolelyManagedSystemUsersOutput
	DeleteSystemUserWithAccessKeysUsecase  = usecase.DeleteSystemUserWithAccessKeysUsecase
	DeleteSystemUserWithAccessKeysDeps     = usecase.DeleteSystemUserWithAccessKeysDeps
	DeleteSystemUserWithAccessKeysInput    = usecase.DeleteSystemUserWithAccessKeysInput
	RemoveManagerFromAllSystemUsersUsecase = usecase.RemoveManagerFromAllSystemUsersUsecase
	RemoveManagerFromAllSystemUsersDeps    = usecase.RemoveManagerFromAllSystemUsersDeps
	RemoveManagerFromAllSystemUsersInput   = usecase.RemoveManagerFromAllSystemUsersInput
	RemoveManagerFromAllSystemUsersOutput  = usecase.RemoveManagerFromAllSystemUsersOutput
	AuthenticateAccessKeyUsecase           = usecase.AuthenticateAccessKeyUsecase
	AuthenticateAccessKeyDeps              = usecase.AuthenticateAccessKeyDeps
	AuthenticateAccessKeyInput             = usecase.AuthenticateAccessKeyInput
	AuthenticateAccessKeyOutput            = usecase.AuthenticateAccessKeyOutput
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

func NewRenameSystemUserUsecase(deps RenameSystemUserDeps) *RenameSystemUserUsecase {
	return usecase.NewRenameSystemUserUsecase(deps)
}

func NewAddApplicationURLsUsecase(deps AddApplicationURLsDeps) *AddApplicationURLsUsecase {
	return usecase.NewAddApplicationURLsUsecase(deps)
}

func NewRemoveApplicationURLsUsecase(deps RemoveApplicationURLsDeps) *RemoveApplicationURLsUsecase {
	return usecase.NewRemoveApplicationURLsUsecase(deps)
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

func NewListAccessKeysUsecase(deps ListAccessKeysDeps) *ListAccessKeysUsecase {
	return usecase.NewListAccessKeysUsecase(deps)
}

func NewGetAccessKeyUsecase(deps GetAccessKeyDeps) *GetAccessKeyUsecase {
	return usecase.NewGetAccessKeyUsecase(deps)
}

func NewIssueAccessKeyUsecase(deps IssueAccessKeyDeps) *IssueAccessKeyUsecase {
	return usecase.NewIssueAccessKeyUsecase(deps)
}

func NewSetAccessKeyActiveUsecase(deps SetAccessKeyActiveDeps) *SetAccessKeyActiveUsecase {
	return usecase.NewSetAccessKeyActiveUsecase(deps)
}

func NewRemoveAccessKeyUsecase(deps RemoveAccessKeyDeps) *RemoveAccessKeyUsecase {
	return usecase.NewRemoveAccessKeyUsecase(deps)
}

func NewListSolelyManagedSystemUsersUsecase(deps ListSolelyManagedSystemUsersDeps) *ListSolelyManagedSystemUsersUsecase {
	return usecase.NewListSolelyManagedSystemUsersUsecase(deps)
}

func NewDeleteSystemUserWithAccessKeysUsecase(deps DeleteSystemUserWithAccessKeysDeps) *DeleteSystemUserWithAccessKeysUsecase {
	return usecase.NewDeleteSystemUserWithAccessKeysUsecase(deps)
}

func NewRemoveManagerFromAllSystemUsersUsecase(deps RemoveManagerFromAllSystemUsersDeps) *RemoveManagerFromAllSystemUsersUsecase {
	return usecase.NewRemoveManagerFromAllSystemUsersUsecase(deps)
}

func NewAuthenticateAccessKeyUsecase(deps AuthenticateAccessKeyDeps) *AuthenticateAccessKeyUsecase {
	return usecase.NewAuthenticateAccessKeyUsecase(deps)
}

func NewSetSystemUserActiveUsecase(deps SetSystemUserActiveDeps) *SetSystemUserActiveUsecase {
	return usecase.NewSetSystemUserActiveUsecase(deps)
}

// Errors

var (
	ErrNotFound            = usecase.ErrNotFound
	ErrNotAllowedUpdate    = usecase.ErrNotAllowedUpdate
	ErrNotAllowedDelete    = usecase.ErrNotAllowedDelete
	ErrNotAllowedIssueKey  = usecase.ErrNotAllowedIssueKey
	ErrNotAllowedRemoveKey = usecase.ErrNotAllowedRemoveKey
	ErrNotAllowedUpdateKey = usecase.ErrNotAllowedUpdateKey
	ErrManagerNotFound     = usecase.ErrManagerNotFound
	ErrNoActiveManagerLeft = usecase.ErrNoActiveManagerLeft
)
