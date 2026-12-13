package model

import (
	"errors"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

// Uniqueness violations, returned by the repository.
var (
	ErrDuplicateEmail       = errors.New("メールアドレスはすでに登録されています")
	ErrDuplicateEmployeeNum = errors.New("社員番号はすでに登録されています")
)

var (
	ErrProfileExists = errors.New("ユーザー情報はすでに登録されています")
	// ErrNoProfile: the operation needs a registered profile (the Python version keeps these on the profile).
	ErrNoProfile = errors.New("ユーザー情報が登録されていません")
)

// ErrAccountNotFound is returned by the repository when the account to change does not exist.
var ErrAccountNotFound = errors.New("アカウントが見つかりません")

// SignInRefused tells why an account was not signed in.
type SignInRefused struct{ Reason value.FailureReason }

func (e SignInRefused) Error() string {
	return "サインインできません（" + e.Reason.String() + "）"
}

// ErrDeactivated: a deactivated (or deleted) account cannot be changed this way.
var ErrDeactivated = errors.New("アカウントが無効です")

// ErrNoVerificationCode: no code has been issued to the account.
var ErrNoVerificationCode = errors.New("検証用コードがありません")

// ErrPasswordTokenNotFound: the account has no working link for the secret.
var ErrPasswordTokenNotFound = errors.New("リンクが見つかりません")
