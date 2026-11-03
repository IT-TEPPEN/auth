package usecase

import "errors"

// Use case errors. httpapi maps them to HTTP responses.
// Domain errors (*domain.ValidationError, domain.ErrDuplicateEmail, domain.ErrDuplicateEmployeeNum) are returned as is.
var (
	// ErrSignInFailed does not tell a wrong email, a wrong password and a locked account apart.
	ErrSignInFailed       = errors.New("メールアドレスもしくはパスワードが間違っています")
	ErrEmailNotRegistered = errors.New("メールアドレスは登録されていません")
	// ErrPasswordTokenNotFound also covers expired and used tokens.
	ErrPasswordTokenNotFound = errors.New("パスワード設定用のトークンがありません")
	ErrWrongCurrentPassword  = errors.New("パスワードが間違っています")
	ErrNotAllowedCreateUser  = errors.New("ユーザーの作成権限がありません")
	ErrAccountNotFound       = errors.New("アカウントがありません")

	ErrNoVerificationCode       = errors.New("検証用コードがありません")
	ErrVerificationCodeMismatch = errors.New("検証用コードが違います")
	// ErrVerificationCodeReissued: too many mistakes, so a new code was sent.
	ErrVerificationCodeReissued = errors.New("検証用コードを作り直しました")
)
