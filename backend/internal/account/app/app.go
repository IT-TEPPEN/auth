// Package app is the public entry point of the account context's application layer.
package app

import (
	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/app/internal/usecase"
)

// Ports (implemented by infra)

type (
	Transactor     = port.Transactor
	Locker         = port.Locker
	PasswordHasher = port.PasswordHasher
	Notifier       = port.Notifier
)

// Use cases

type (
	Service         = usecase.Service
	Deps            = usecase.Deps
	Actor           = usecase.Actor
	Origin          = usecase.Origin
	CreateUserInput = usecase.CreateUserInput
	AdminResult     = usecase.AdminResult
)

func NewService(d Deps) *Service { return usecase.NewService(d) }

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
)
