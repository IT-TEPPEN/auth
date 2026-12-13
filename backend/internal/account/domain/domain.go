// Package domain is the public entry point of the account context's domain layer.
// Other layers may use only what this file exports; the implementation lives under domain/internal.
package domain

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/notification"
	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/policy"
	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/repository"
	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

// Value objects (internal/value)

type (
	ID                   = value.ID
	Email                = value.Email
	Password             = value.Password
	PasswordHash         = value.PasswordHash
	EmployeeNum          = value.EmployeeNum
	PersonName           = value.PersonName
	PhsNumber            = value.PhsNumber
	OrganizationID       = value.OrganizationID
	SixDigitCode         = value.SixDigitCode
	TokenSecret          = value.TokenSecret
	PasswordTokenPurpose = value.PasswordTokenPurpose
	FailureReason        = value.FailureReason
	AccountStatus        = value.AccountStatus
	Profile              = value.Profile
	ProfileInput         = value.ProfileInput
	NewUserInput         = value.NewUserInput
	SignInAttempt        = value.SignInAttempt
	Origin               = value.Origin
)

var (
	PurposeNewUser        = value.PurposeNewUser
	PurposeResetPassword  = value.PurposeResetPassword
	PurposeSetNewPassword = value.PurposeSetNewPassword
)

var (
	FailureEmailNotFound     = value.FailureEmailNotFound
	FailurePasswordIncorrect = value.FailurePasswordIncorrect
	FailureLocked            = value.FailureLocked
	FailureDeactivated       = value.FailureDeactivated
)

var (
	StatusActive      = value.StatusActive
	StatusDeactivated = value.StatusDeactivated
	StatusDeleted     = value.StatusDeleted
)

func ParseAccountStatus(s string) (AccountStatus, error) { return value.ParseAccountStatus(s) }

func NewID(v int64) (ID, error) { return value.NewID(v) }

func NewEmail(s string) (Email, error) { return value.NewEmail(s) }

func NewPassword(s string) (Password, error) { return value.NewPassword(s) }

// NewPasswordHash is used by infra, which produces the hashes.
func NewPasswordHash(s string) (PasswordHash, error) { return value.NewPasswordHash(s) }

func NewOrganizationID(v int64) (OrganizationID, error) { return value.NewOrganizationID(v) }

func NewSixDigitCode(s string) (SixDigitCode, error) { return value.NewSixDigitCode(s) }

func NewTokenSecret(s string) (TokenSecret, error) { return value.NewTokenSecret(s) }

func ParsePasswordTokenPurpose(s string) (PasswordTokenPurpose, error) {
	return value.ParsePasswordTokenPurpose(s)
}

func LinkPurposes() []PasswordTokenPurpose { return value.LinkPurposes() }

func ValidateSignUp(email, password string) (Email, Password, error) {
	return value.ValidateSignUp(email, password)
}

func ValidateNewUser(in NewUserInput) (Email, *Profile, error) { return value.ValidateNewUser(in) }

// NewProfile reports all invalid fields in one ValidationError.
func NewProfile(in ProfileInput) (*Profile, error) { return value.NewProfile(in) }

func ValidateNewPassword(s *string) (Password, error) { return value.ValidateNewPassword(s) }

func NewOrigin(ip, userAgent string) Origin { return value.NewOrigin(ip, userAgent) }

func SucceededAttempt(email string, from Origin) SignInAttempt {
	return value.SucceededAttempt(email, from)
}

func FailedAttempt(email string, reason FailureReason, from Origin) SignInAttempt {
	return value.FailedAttempt(email, reason, from)
}

// Validation errors (internal/value)

type (
	ValidationError = value.ValidationError
	FieldViolation  = value.FieldViolation
	Violation       = value.Violation
	Kind            = value.Kind
)

const (
	KindMissing  = value.KindMissing
	KindTooShort = value.KindTooShort
	KindTooLong  = value.KindTooLong
	KindInvalid  = value.KindInvalid
)

// Entities (internal/model)

type (
	Account          = model.Account
	VerificationCode = model.VerificationCode
	CheckResult      = model.CheckResult
	PasswordToken    = model.PasswordToken
)

// Events (internal/model)

type (
	Event                    = model.Event
	Change                   = model.Change
	LockedByFailures         = model.LockedByFailures
	ProfileRegistered        = model.ProfileRegistered
	ProfileUpdated           = model.ProfileUpdated
	AdminSet                 = model.AdminSet
	OrganizationAssigned     = model.OrganizationAssigned
	OrganizationUnassigned   = model.OrganizationUnassigned
	PasswordChanged          = model.PasswordChanged
	PasswordReset            = model.PasswordReset
	EmailVerified            = model.EmailVerified
	PasswordResetLinkIssued  = model.PasswordResetLinkIssued
	PasswordLinkOpened       = model.PasswordLinkOpened
	VerificationCodeReplaced = model.VerificationCodeReplaced
	EmailVerificationFailed  = model.EmailVerificationFailed
)

const (
	CodeVerified = model.CodeVerified
	CodeMismatch = model.CodeMismatch
	CodeReissue  = model.CodeReissue
	CodeMissing  = model.CodeMissing
)

var (
	ErrInvalidID             = value.ErrInvalidID
	ErrInvalidPasswordHash   = value.ErrInvalidPasswordHash
	ErrInvalidSixDigitCode   = value.ErrInvalidSixDigitCode
	ErrInvalidTokenSecret    = value.ErrInvalidTokenSecret
	ErrInvalidAccountStatus  = value.ErrInvalidAccountStatus
	ErrDuplicateEmail        = model.ErrDuplicateEmail
	ErrDuplicateEmployeeNum  = model.ErrDuplicateEmployeeNum
	ErrProfileExists         = model.ErrProfileExists
	ErrNoProfile             = model.ErrNoProfile
	ErrAccountNotFound       = model.ErrAccountNotFound
	ErrNotThisAccount        = model.ErrNotThisAccount
	ErrNoVerificationCode    = model.ErrNoVerificationCode
	ErrWrongLinkPurpose      = model.ErrWrongLinkPurpose
	ErrPasswordTokenNotFound = model.ErrPasswordTokenNotFound
)

func SignUp(id ID, email Email, hash PasswordHash) (*Account, error) {
	return model.SignUp(id, email, hash)
}

func CreateByAdmin(id ID, email Email, unusable PasswordHash, p *Profile) (*Account, error) {
	return model.CreateByAdmin(id, email, unusable, p)
}

func NewAdmin(id ID, email Email, hash PasswordHash) (*Account, error) {
	return model.NewAdmin(id, email, hash)
}

func NewVerificationCode(id ID, code SixDigitCode, now time.Time) (*VerificationCode, error) {
	return model.NewVerificationCode(id, code, now)
}

func NewPasswordToken(secret TokenSecret, accountID ID, purpose PasswordTokenPurpose, now time.Time) (PasswordToken, error) {
	return model.NewPasswordToken(secret, accountID, purpose, now)
}

// Persistence. Restore... skips validation; only this context's domain and infra may call it (checked by archtest).

type (
	AccountSnapshot          = model.AccountSnapshot
	ProfileSnapshot          = model.ProfileSnapshot
	VerificationCodeSnapshot = model.VerificationCodeSnapshot
)

func RestoreID(v int64) ID { return value.RestoreID(v) }

func RestoreSixDigitCode(s string) SixDigitCode { return value.RestoreSixDigitCode(s) }

func RestoreAccount(s AccountSnapshot) *Account { return model.RestoreAccount(s) }

func RestoreVerificationCode(id ID, code SixDigitCode, failedCount int, expiresAt time.Time) *VerificationCode {
	return model.RestoreVerificationCode(id, code, failedCount, expiresAt)
}

func RestorePasswordToken(secret TokenSecret, accountID ID, purpose PasswordTokenPurpose, expiresAt time.Time) PasswordToken {
	return model.RestorePasswordToken(secret, accountID, purpose, expiresAt)
}

// Domain rules (internal/policy)

type FailureVerdict = policy.FailureVerdict

const LockAfterFailures = policy.LockAfterFailures

func JudgeFailures(recent []bool) FailureVerdict { return policy.JudgeFailures(recent) }

// Notifications (internal/notification)

type Notification = notification.Notification

func ConsecutiveFailureWarning(to Email) Notification {
	return notification.ConsecutiveFailureWarning(to)
}

func AccountLocked(to Email) Notification { return notification.AccountLocked(to) }

func NewUserCreated(to Email, link string) Notification { return notification.NewUserCreated(to, link) }

func PasswordResetRequested(to Email, link string) Notification {
	return notification.PasswordResetRequested(to, link)
}

func VerificationCodeIssued(to Email, code SixDigitCode) Notification {
	return notification.VerificationCodeIssued(to, code)
}

func PasswordSetupLink(host string, code TokenSecret) string {
	return notification.PasswordSetupLink(host, code)
}

// Repositories (internal/repository)

type (
	AccountRepository          = repository.AccountRepository
	SignInAttemptRepository    = repository.SignInAttemptRepository
	PasswordTokenRepository    = repository.PasswordTokenRepository
	VerificationCodeRepository = repository.VerificationCodeRepository
	UserFilter                 = repository.UserFilter
)
