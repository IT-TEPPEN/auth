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
	// ErrUserNotFound: no account with that ID, or it has no profile yet.
	ErrUserNotFound = errors.New("ユーザーがありません")

	ErrNotAllowedSetAdmin   = errors.New("ユーザーの権限を変更する権限がありません")
	ErrCantSetOwnAdmin      = errors.New("自分の権限は変更できません")
	ErrNotAllowedAssign     = errors.New("組織に割り当てる権限がありません")
	ErrNotAllowedUnassign   = errors.New("組織の割り当てを解除する権限がありません")
	ErrOrganizationNotFound = errors.New("割り当て先の組織がありません")

	ErrNoVerificationCode       = errors.New("検証用コードがありません")
	ErrVerificationCodeMismatch = errors.New("検証用コードが違います")
	// ErrVerificationCodeReissued: too many mistakes, so a new code was sent.
	ErrVerificationCodeReissued = errors.New("検証用コードを作り直しました")
)
