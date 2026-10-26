package auth

import "errors"

// ユースケースのエラー。HTTP のステータスやエラーコードへの変換は、インターフェース層が行う。
//
// このほか、ドメインのエラー（*account.ValidationError、account.ErrDuplicateEmail、
// account.ErrDuplicateEmployeeNum）もそのまま返す。
var (
	// ErrSignInFailed は、メールアドレスかパスワードが違う（ロック中を含む。理由は区別しない）。
	ErrSignInFailed = errors.New("メールアドレスもしくはパスワードが間違っています")
	// ErrEmailNotRegistered は、パスワード再設定で、メールアドレスが登録されていない。
	ErrEmailNotRegistered = errors.New("メールアドレスは登録されていません")
	// ErrPasswordTokenNotFound は、パスワード設定用のトークンがない（期限切れ・使用済みを含む）。
	ErrPasswordTokenNotFound = errors.New("パスワード設定用のトークンがありません")
	// ErrWrongCurrentPassword は、パスワードの変更で、今のパスワードが違う。
	ErrWrongCurrentPassword = errors.New("パスワードが間違っています")
	// ErrNotAllowedCreateUser は、管理者でない人がユーザーを作ろうとした。
	ErrNotAllowedCreateUser = errors.New("ユーザーの作成権限がありません")

	ErrNoVerificationCode       = errors.New("検証用コードがありません")
	ErrVerificationCodeMismatch = errors.New("検証用コードが違います")
	// ErrVerificationCodeReissued は、間違えた回数が上限に達し、コードを作り直して送った。
	ErrVerificationCodeReissued = errors.New("検証用コードを作り直しました")

	ErrNotSignedIn            = errors.New("トークンがありません")
	ErrInvalidAccessToken     = errors.New("アクセストークンが正しくありません")
	ErrAccessTokenExpired     = errors.New("アクセストークンの期限が切れています")
	ErrInvalidRefreshToken    = errors.New("リフレッシュトークンが正しくありません")
	ErrRefreshSessionNotFound = errors.New("有効なリフレッシュセッションがありません")
)
