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
	PasswordHasherPort        = port.PasswordHasherPort
	NotifierPort              = port.NotifierPort
	AuditLogPort              = port.AuditLogPort
	OrganizationDirectoryPort = port.OrganizationDirectoryPort
	SessionRevokerPort        = port.SessionRevokerPort
	ManagedSystemUsersPort    = port.ManagedSystemUsersPort
	SystemUserRef             = port.SystemUserRef
	ManagedGroupsPort         = port.ManagedGroupsPort
	GroupRef                  = port.GroupRef
	ManagedAppsPort           = port.ManagedAppsPort
	AppRef                    = port.AppRef
)

// Use cases

type (
	Origin          = usecase.Origin
	CreateUserInput = usecase.CreateUserInput
	User            = usecase.User
	ProfileInput    = usecase.ProfileInput

	LeavesUnmanagedError = usecase.LeavesUnmanagedError

	ListUsersUsecase = usecase.ListUsersUsecase
	ListUsersDeps    = usecase.ListUsersDeps
	ListUsersInput   = usecase.ListUsersInput
	ListUsersOutput  = usecase.ListUsersOutput

	GetUserUsecase = usecase.GetUserUsecase
	GetUserDeps    = usecase.GetUserDeps
	GetUserInput   = usecase.GetUserInput
	GetUserOutput  = usecase.GetUserOutput

	ListAccountsByIDInternalUsecase = usecase.ListAccountsByIDInternalUsecase
	ListAccountsByIDInternalDeps    = usecase.ListAccountsByIDInternalDeps
	ListAccountsByIDInternalInput   = usecase.ListAccountsByIDInternalInput
	ListAccountsByIDInternalOutput  = usecase.ListAccountsByIDInternalOutput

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

	SendPasswordResetLinkUsecase = usecase.SendPasswordResetLinkUsecase
	SendPasswordResetLinkDeps    = usecase.SendPasswordResetLinkDeps
	SendPasswordResetLinkInput   = usecase.SendPasswordResetLinkInput

	ExchangeResetCodeUsecase = usecase.ExchangeResetCodeUsecase
	ExchangeResetCodeDeps    = usecase.ExchangeResetCodeDeps
	ExchangeResetCodeInput   = usecase.ExchangeResetCodeInput
	ExchangeResetCodeOutput  = usecase.ExchangeResetCodeOutput

	ResetPasswordUsecase = usecase.ResetPasswordUsecase
	ResetPasswordDeps    = usecase.ResetPasswordDeps
	ResetPasswordInput   = usecase.ResetPasswordInput

	UpdatePasswordUsecase = usecase.UpdatePasswordUsecase
	UpdatePasswordDeps    = usecase.UpdatePasswordDeps
	UpdatePasswordInput   = usecase.UpdatePasswordInput

	SendVerificationCodeUsecase = usecase.SendVerificationCodeUsecase
	SendVerificationCodeDeps    = usecase.SendVerificationCodeDeps
	SendVerificationCodeInput   = usecase.SendVerificationCodeInput

	VerifyEmailUsecase = usecase.VerifyEmailUsecase
	VerifyEmailDeps    = usecase.VerifyEmailDeps
	VerifyEmailInput   = usecase.VerifyEmailInput

	SignUpUsecase = usecase.SignUpUsecase
	SignUpDeps    = usecase.SignUpDeps
	SignUpInput   = usecase.SignUpInput
	SignUpOutput  = usecase.SignUpOutput

	SignInUsecase = usecase.SignInUsecase
	SignInDeps    = usecase.SignInDeps
	SignInInput   = usecase.SignInInput
	SignInOutput  = usecase.SignInOutput

	CreateUserUsecase = usecase.CreateUserUsecase
	CreateUserDeps    = usecase.CreateUserDeps
	CreateUserOutput  = usecase.CreateUserOutput

	SetUserActiveUsecase = usecase.SetUserActiveUsecase
	SetUserActiveDeps    = usecase.SetUserActiveDeps
	SetUserActiveInput   = usecase.SetUserActiveInput
	SetUserActiveOutput  = usecase.SetUserActiveOutput

	DeleteUserUsecase = usecase.DeleteUserUsecase
	DeleteUserDeps    = usecase.DeleteUserDeps
	DeleteUserInput   = usecase.DeleteUserInput
	DeleteUserOutput  = usecase.DeleteUserOutput

	EnsureAdminInternalUsecase = usecase.EnsureAdminInternalUsecase
	EnsureAdminInternalDeps    = usecase.EnsureAdminInternalDeps
	EnsureAdminInternalInput   = usecase.EnsureAdminInternalInput
	EnsureAdminInternalOutput  = usecase.EnsureAdminInternalOutput

	GetAccountInternalUsecase = usecase.GetAccountInternalUsecase
	GetAccountInternalDeps    = usecase.GetAccountInternalDeps
	GetAccountInternalInput   = usecase.GetAccountInternalInput
	GetAccountInternalOutput  = usecase.GetAccountInternalOutput
)

func NewEnsureAdminInternalUsecase(deps EnsureAdminInternalDeps) *EnsureAdminInternalUsecase {
	return usecase.NewEnsureAdminInternalUsecase(deps)
}

func NewGetAccountInternalUsecase(deps GetAccountInternalDeps) *GetAccountInternalUsecase {
	return usecase.NewGetAccountInternalUsecase(deps)
}

func NewListUsersUsecase(deps ListUsersDeps) *ListUsersUsecase {
	return usecase.NewListUsersUsecase(deps)
}

func NewGetUserUsecase(deps GetUserDeps) *GetUserUsecase {
	return usecase.NewGetUserUsecase(deps)
}

func NewListAccountsByIDInternalUsecase(deps ListAccountsByIDInternalDeps) *ListAccountsByIDInternalUsecase {
	return usecase.NewListAccountsByIDInternalUsecase(deps)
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

func NewSendPasswordResetLinkUsecase(deps SendPasswordResetLinkDeps) *SendPasswordResetLinkUsecase {
	return usecase.NewSendPasswordResetLinkUsecase(deps)
}

func NewExchangeResetCodeUsecase(deps ExchangeResetCodeDeps) *ExchangeResetCodeUsecase {
	return usecase.NewExchangeResetCodeUsecase(deps)
}

func NewResetPasswordUsecase(deps ResetPasswordDeps) *ResetPasswordUsecase {
	return usecase.NewResetPasswordUsecase(deps)
}

func NewUpdatePasswordUsecase(deps UpdatePasswordDeps) *UpdatePasswordUsecase {
	return usecase.NewUpdatePasswordUsecase(deps)
}

func NewSendVerificationCodeUsecase(deps SendVerificationCodeDeps) *SendVerificationCodeUsecase {
	return usecase.NewSendVerificationCodeUsecase(deps)
}

func NewVerifyEmailUsecase(deps VerifyEmailDeps) *VerifyEmailUsecase {
	return usecase.NewVerifyEmailUsecase(deps)
}

func NewSignUpUsecase(deps SignUpDeps) *SignUpUsecase { return usecase.NewSignUpUsecase(deps) }

func NewSignInUsecase(deps SignInDeps) *SignInUsecase { return usecase.NewSignInUsecase(deps) }

func NewCreateUserUsecase(deps CreateUserDeps) *CreateUserUsecase {
	return usecase.NewCreateUserUsecase(deps)
}

func NewSetUserActiveUsecase(deps SetUserActiveDeps) *SetUserActiveUsecase {
	return usecase.NewSetUserActiveUsecase(deps)
}

func NewDeleteUserUsecase(deps DeleteUserDeps) *DeleteUserUsecase {
	return usecase.NewDeleteUserUsecase(deps)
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
	ErrLeavesGroupsUnmanaged      = usecase.ErrLeavesGroupsUnmanaged
	ErrLeavesAppsUnowned          = usecase.ErrLeavesAppsUnowned
	ErrNotAllowedDelete           = usecase.ErrNotAllowedDelete
	ErrCantDeleteSelf             = usecase.ErrCantDeleteSelf
	ErrCantDeleteAdmin            = usecase.ErrCantDeleteAdmin
	ErrUserDeleted                = usecase.ErrUserDeleted
)
