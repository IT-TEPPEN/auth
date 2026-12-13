// Package app is the public entry point of the account context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/app/internal/usecase"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
)

// Ports (implemented by infra)

type (
	Transactor                = port.Transactor
	Locker                    = port.Locker
	PasswordHasherPort        = port.PasswordHasherPort
	NotifierPort              = port.NotifierPort
	AuditLog                  = port.AuditLog
	OrganizationDirectoryPort = port.OrganizationDirectoryPort
	SessionRevokerPort        = port.SessionRevokerPort
	ManagedSystemUsersPort    = port.ManagedSystemUsersPort
	SystemUserRef             = port.SystemUserRef
)

// Use cases

type (
	Service         = usecase.Service
	Deps            = usecase.Deps
	Origin          = usecase.Origin
	CreateUserInput = usecase.CreateUserInput
	AdminResult     = usecase.AdminResult
	User            = usecase.User
	ProfileInput    = usecase.ProfileInput

	UnmanagedSystemUsersError = usecase.UnmanagedSystemUsersError

	ListUsersUsecase = usecase.ListUsersUsecase
	ListUsersDeps    = usecase.ListUsersDeps
	ListUsersInput   = usecase.ListUsersInput
	ListUsersOutput  = usecase.ListUsersOutput

	GetUserUsecase = usecase.GetUserUsecase
	GetUserDeps    = usecase.GetUserDeps
	GetUserInput   = usecase.GetUserInput
	GetUserOutput  = usecase.GetUserOutput

	ListAccountsByIDUsecase = usecase.ListAccountsByIDUsecase
	ListAccountsByIDDeps    = usecase.ListAccountsByIDDeps
	ListAccountsByIDInput   = usecase.ListAccountsByIDInput
	ListAccountsByIDOutput  = usecase.ListAccountsByIDOutput

	RegisterProfileUsecase = usecase.RegisterProfileUsecase
	RegisterProfileDeps    = usecase.RegisterProfileDeps
	RegisterProfileInput   = usecase.RegisterProfileInput
	RegisterProfileOutput  = usecase.RegisterProfileOutput

	UpdateProfileUsecase = usecase.UpdateProfileUsecase
	UpdateProfileDeps    = usecase.UpdateProfileDeps
	UpdateProfileInput   = usecase.UpdateProfileInput
	UpdateProfileOutput  = usecase.UpdateProfileOutput

	SetAdminUsecase = usecase.SetAdminUsecase
	SetAdminDeps    = usecase.SetAdminDeps
	SetAdminInput   = usecase.SetAdminInput
	SetAdminOutput  = usecase.SetAdminOutput

	AssignOrganizationUsecase = usecase.AssignOrganizationUsecase
	AssignOrganizationDeps    = usecase.AssignOrganizationDeps
	AssignOrganizationInput   = usecase.AssignOrganizationInput
	AssignOrganizationOutput  = usecase.AssignOrganizationOutput

	UnassignOrganizationUsecase = usecase.UnassignOrganizationUsecase
	UnassignOrganizationDeps    = usecase.UnassignOrganizationDeps
	UnassignOrganizationInput   = usecase.UnassignOrganizationInput
)

func NewService(d Deps) *Service { return usecase.NewService(d) }

func NewListUsersUsecase(deps ListUsersDeps) *ListUsersUsecase {
	return usecase.NewListUsersUsecase(deps)
}

func NewGetUserUsecase(deps GetUserDeps) *GetUserUsecase {
	return usecase.NewGetUserUsecase(deps)
}

func NewListAccountsByIDUsecase(deps ListAccountsByIDDeps) *ListAccountsByIDUsecase {
	return usecase.NewListAccountsByIDUsecase(deps)
}

func NewRegisterProfileUsecase(deps RegisterProfileDeps) *RegisterProfileUsecase {
	return usecase.NewRegisterProfileUsecase(deps)
}

func NewUpdateProfileUsecase(deps UpdateProfileDeps) *UpdateProfileUsecase {
	return usecase.NewUpdateProfileUsecase(deps)
}

func NewSetAdminUsecase(deps SetAdminDeps) *SetAdminUsecase {
	return usecase.NewSetAdminUsecase(deps)
}

func NewAssignOrganizationUsecase(deps AssignOrganizationDeps) *AssignOrganizationUsecase {
	return usecase.NewAssignOrganizationUsecase(deps)
}

func NewUnassignOrganizationUsecase(deps UnassignOrganizationDeps) *UnassignOrganizationUsecase {
	return usecase.NewUnassignOrganizationUsecase(deps)
}

// AuditEventOf is the audit record of an account change; the repository writes it with the change.
func AuditEventOf(event domain.Event) (audit.Event, error) { return usecase.AuditEventOf(event) }

// Errors

var (
	ErrSignInFailed             = usecase.ErrSignInFailed
	ErrEmailNotRegistered       = usecase.ErrEmailNotRegistered
	ErrPasswordTokenNotFound    = usecase.ErrPasswordTokenNotFound
	ErrWrongCurrentPassword     = usecase.ErrWrongCurrentPassword
	ErrNotAllowedCreateUser     = usecase.ErrNotAllowedCreateUser
	ErrAccountNotFound          = usecase.ErrAccountNotFound
	ErrNoVerificationCode       = usecase.ErrNoVerificationCode
	ErrVerificationCodeMismatch = usecase.ErrVerificationCodeMismatch
	ErrVerificationCodeReissued = usecase.ErrVerificationCodeReissued
	ErrUserNotFound             = usecase.ErrUserNotFound
	ErrNotAllowedSetAdmin       = usecase.ErrNotAllowedSetAdmin
	ErrCantSetOwnAdmin          = usecase.ErrCantSetOwnAdmin
	ErrNotAllowedAssign         = usecase.ErrNotAllowedAssign
	ErrNotAllowedUnassign       = usecase.ErrNotAllowedUnassign
	ErrOrganizationNotFound     = usecase.ErrOrganizationNotFound
	ErrNotAllowedSetActive      = usecase.ErrNotAllowedSetActive
	ErrCantSetOwnActive         = usecase.ErrCantSetOwnActive
	ErrCantDeactivateAdmin      = usecase.ErrCantDeactivateAdmin
	ErrInvalidAccountStatus     = usecase.ErrInvalidAccountStatus

	ErrLeavesSystemUsersUnmanaged = usecase.ErrLeavesSystemUsersUnmanaged
	ErrNotAllowedDelete           = usecase.ErrNotAllowedDelete
	ErrCantDeleteSelf             = usecase.ErrCantDeleteSelf
	ErrCantDeleteAdmin            = usecase.ErrCantDeleteAdmin
	ErrUserDeleted                = usecase.ErrUserDeleted
)
