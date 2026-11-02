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
)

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

// Validation errors (internal/value)

type (
	ValidationError = value.ValidationError
	FieldViolation  = value.FieldViolation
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
	Profile          = model.Profile
	ProfileInput     = model.ProfileInput
	NewUserInput     = model.NewUserInput
	VerificationCode = model.VerificationCode
	CheckResult      = model.CheckResult

	PasswordToken = model.PasswordToken

	SignInAttempt = model.SignInAttempt
	Origin        = model.Origin
)

const (
	CodeVerified = model.CodeVerified
	CodeMismatch = model.CodeMismatch
	CodeReissue  = model.CodeReissue
)

var (
	ErrInvalidID            = value.ErrInvalidID
	ErrInvalidPasswordHash  = value.ErrInvalidPasswordHash
	ErrInvalidSixDigitCode  = value.ErrInvalidSixDigitCode
	ErrInvalidTokenSecret   = value.ErrInvalidTokenSecret
	ErrDuplicateEmail       = model.ErrDuplicateEmail
	ErrDuplicateEmployeeNum = model.ErrDuplicateEmployeeNum
	ErrProfileExists        = model.ErrProfileExists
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

func ValidateSignUp(email, password string) (Email, Password, error) {
	return model.ValidateSignUp(email, password)
}

func ValidateNewUser(in NewUserInput) (Email, *Profile, error) { return model.ValidateNewUser(in) }

func ValidateNewPassword(s *string) (Password, error) { return model.ValidateNewPassword(s) }

func NewVerificationCode(id ID, code SixDigitCode, now time.Time) (*VerificationCode, error) {
	return model.NewVerificationCode(id, code, now)
}

func NewPasswordToken(id ID, purpose PasswordTokenPurpose, now time.Time) (PasswordToken, error) {
	return model.NewPasswordToken(id, purpose, now)
}

func NewOrigin(ip, userAgent string) Origin { return model.NewOrigin(ip, userAgent) }

func SucceededAttempt(email string, from Origin) SignInAttempt {
	return model.SucceededAttempt(email, from)
}

func FailedAttempt(email string, reason FailureReason, from Origin) SignInAttempt {
	return model.FailedAttempt(email, reason, from)
}

// Persistence. Restore... skips validation; only this context's domain and infra may call it (checked by archtest).

type (
	AccountSnapshot = model.AccountSnapshot
	ProfileSnapshot = model.ProfileSnapshot
)

func RestoreID(v int64) ID { return value.RestoreID(v) }

func RestoreSixDigitCode(s string) SixDigitCode { return value.RestoreSixDigitCode(s) }

func RestoreAccount(s AccountSnapshot) *Account { return model.RestoreAccount(s) }

func RestoreVerificationCode(id ID, code SixDigitCode, failedCount int, expiresAt time.Time) *VerificationCode {
	return model.RestoreVerificationCode(id, code, failedCount, expiresAt)
}

func RestorePasswordToken(id ID, purpose PasswordTokenPurpose, expiresAt time.Time) PasswordToken {
	return model.RestorePasswordToken(id, purpose, expiresAt)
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

func PasswordSetupLink(host, code string) string { return notification.PasswordSetupLink(host, code) }

// Repositories (internal/repository)

type (
	Repository        = repository.Repository
	SignInAttempts    = repository.SignInAttempts
	PasswordTokens    = repository.PasswordTokens
	VerificationCodes = repository.VerificationCodes
)
