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
	UserQuery       = usecase.UserQuery
	ProfileInput    = usecase.ProfileInput

	UnmanagedSystemUsersError = usecase.UnmanagedSystemUsersError
)

func NewService(d Deps) *Service { return usecase.NewService(d) }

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
