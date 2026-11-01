// Package app は、account コンテキストのアプリケーション層の、外に公開する入り口。
//
// 中身は app/internal の下にあり、app の外からは直接 import できない。
//
//	internal/port     外部サービスのポート（トランザクション、ロック、パスワードのハッシュ、通知）
//	internal/usecase  ユースケースとエラー
package app

import (
	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/app/internal/usecase"
)

// ---- ポート（infra が実装する） ----

type (
	Transactor     = port.Transactor
	Locker         = port.Locker
	PasswordHasher = port.PasswordHasher
	Notifier       = port.Notifier
)

// ---- ユースケース ----

type (
	Service         = usecase.Service
	Deps            = usecase.Deps
	Actor           = usecase.Actor
	Origin          = usecase.Origin
	CreateUserInput = usecase.CreateUserInput
	AdminResult     = usecase.AdminResult
)

// NewService はユースケースを作る。
func NewService(d Deps) *Service { return usecase.NewService(d) }

// ---- エラー ----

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
