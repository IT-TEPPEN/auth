// Package apperr は、API が返すエラーを表す。
//
// 形は現行の Python 版（FastAPI と fastddd）に合わせている:
//
//	業務エラー:       {"detail": "[UAU007] メールアドレスもしくはパスワードが間違っています。"}
//	入力チェックのエラー: {"detail": [{"msg": "...", "name": "password", "type": "string_too_short"}]}
package apperr

import (
	"fmt"
	"net/http"
)

// Error は、HTTP のステータスと、レスポンスの detail を持つエラー。
type Error struct {
	Status int
	Detail any
}

func (e *Error) Error() string { return fmt.Sprintf("%d: %v", e.Status, e.Detail) }

// New は「[コード] メッセージ」の業務エラーを作る。
func New(status int, code, message string) *Error {
	return &Error{Status: status, Detail: fmt.Sprintf("[%s] %s", code, message)}
}

// FieldError は入力チェックのエラー 1 件。
type FieldError struct {
	Msg  string `json:"msg"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// Validation は入力チェックのエラー（400）を作る。
func Validation(errs []FieldError) *Error {
	return &Error{Status: http.StatusBadRequest, Detail: errs}
}

// 認証（Python 版の UAU）
var (
	DuplicatedEmail        = New(http.StatusConflict, "UAU002", "指定されたメールアドレスは既に登録されています。")
	FailedToValidateCode   = New(http.StatusBadRequest, "UAU004", "検証用コードの検証に失敗しました。")
	ValidationCodeReissued = New(http.StatusBadRequest, "UAU005", "検証用コードの生成に失敗しました。")
	NoValidationCode       = New(http.StatusBadRequest, "UAU006", "検証用コードが存在しません。")
	FailedToSignIn         = New(http.StatusBadRequest, "UAU007", "メールアドレスもしくはパスワードが間違っています。")
	NotFoundEmail          = New(http.StatusNotFound, "UAU008", "指定されたメールアドレスは登録されていません。")
	NotFoundPasswordToken  = New(http.StatusNotFound, "UAU009", "指定されたパスワードリセットトークンは存在しません。")
	InvalidPassword        = New(http.StatusBadRequest, "UAU012", "パスワードが間違っています。")
	NotAllowedCreateUser   = New(http.StatusForbidden, "UAU101", "ユーザの作成権限がありません。")
)

// ユーザー情報（Python 版の UUI）
var (
	DuplicatedEmployeeNum = New(http.StatusConflict, "UUI003", "指定された社員番号は既に登録されています。")
)

// トークン（Python 版の UTK）
var (
	NoToken              = New(http.StatusUnauthorized, "UTK102", "トークンがありません。")
	NotFoundRefreshToken = New(http.StatusUnauthorized, "UTK104", "有効なリフレッシュトークンが見つかりませんでした。")
	InvalidAccessToken   = New(http.StatusUnauthorized, "UTK201", "Access Tokenが不正です。")
	ExpiredAccessToken   = New(http.StatusBadRequest, "UTK202", "Access Tokenの期限が切れています。")
	RefreshTokenError    = New(http.StatusUnauthorized, "UTK303", "Refresh Tokenのエラーが発生しました。")
)
