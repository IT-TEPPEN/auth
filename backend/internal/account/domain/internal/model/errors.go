package model

import "errors"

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

// ErrNotThisAccount: a link of another account.
var ErrNotThisAccount = errors.New("別のアカウントのリンクです")

// ErrNoVerificationCode: no code has been issued to the account.
var ErrNoVerificationCode = errors.New("検証用コードがありません")

var ErrWrongLinkPurpose = errors.New("リンクの用途が違います")

// ErrPasswordTokenNotFound is returned by the repository when the link to use up is gone.
var ErrPasswordTokenNotFound = errors.New("リンクが見つかりません")
