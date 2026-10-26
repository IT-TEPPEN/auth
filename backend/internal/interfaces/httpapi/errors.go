package httpapi

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/application/auth"
	"github.com/IT-TEPPEN/auth/internal/domain/account"
)

// apiError は、API の契約としてのエラー（Python 版と同じステータス・コード・メッセージ）。
type apiError struct {
	status  int
	code    string
	message string
}

// errorCodes は、ユースケースとドメインのエラーを、Python 版のエラーに対応させる。
var errorCodes = []struct {
	err error
	api apiError
}{
	// 認証（Python 版の UAU）
	{account.ErrDuplicateEmail, apiError{http.StatusConflict, "UAU002", "指定されたメールアドレスは既に登録されています。"}},
	{auth.ErrVerificationCodeMismatch, apiError{http.StatusBadRequest, "UAU004", "検証用コードの検証に失敗しました。"}},
	{auth.ErrVerificationCodeReissued, apiError{http.StatusBadRequest, "UAU005", "検証用コードの生成に失敗しました。"}},
	{auth.ErrNoVerificationCode, apiError{http.StatusBadRequest, "UAU006", "検証用コードが存在しません。"}},
	{auth.ErrSignInFailed, apiError{http.StatusBadRequest, "UAU007", "メールアドレスもしくはパスワードが間違っています。"}},
	{auth.ErrEmailNotRegistered, apiError{http.StatusNotFound, "UAU008", "指定されたメールアドレスは登録されていません。"}},
	{auth.ErrPasswordTokenNotFound, apiError{http.StatusNotFound, "UAU009", "指定されたパスワードリセットトークンは存在しません。"}},
	{auth.ErrWrongCurrentPassword, apiError{http.StatusBadRequest, "UAU012", "パスワードが間違っています。"}},
	{auth.ErrNotAllowedCreateUser, apiError{http.StatusForbidden, "UAU101", "ユーザの作成権限がありません。"}},
	// ユーザー情報（Python 版の UUI）
	{account.ErrDuplicateEmployeeNum, apiError{http.StatusConflict, "UUI003", "指定された社員番号は既に登録されています。"}},
	// トークン（Python 版の UTK）
	{auth.ErrNotSignedIn, apiError{http.StatusUnauthorized, "UTK102", "トークンがありません。"}},
	{auth.ErrRefreshSessionNotFound, apiError{http.StatusUnauthorized, "UTK104", "有効なリフレッシュトークンが見つかりませんでした。"}},
	{auth.ErrInvalidAccessToken, apiError{http.StatusUnauthorized, "UTK201", "Access Tokenが不正です。"}},
	{auth.ErrAccessTokenExpired, apiError{http.StatusBadRequest, "UTK202", "Access Tokenの期限が切れています。"}},
	{auth.ErrInvalidRefreshToken, apiError{http.StatusUnauthorized, "UTK303", "Refresh Tokenのエラーが発生しました。"}},
}

// fieldError は、入力チェックのエラー 1 件（Python 版の fastddd の形）。
type fieldError struct {
	Msg  string `json:"msg"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// writeError はエラーを返す。対応がないエラーは 500 にする。
func writeError(c *gin.Context, err error) {
	var ve *account.ValidationError
	if errors.As(err, &ve) {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"detail": validationDetail(ve)})
		return
	}
	for _, e := range errorCodes {
		if errors.Is(err, e.err) {
			c.AbortWithStatusJSON(e.api.status, gin.H{"detail": fmt.Sprintf("[%s] %s", e.api.code, e.api.message)})
			return
		}
	}
	log.Printf("内部エラー: %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"detail": "Internal Server Error"})
}

// validationDetail は、ドメインの ValidationError を、Python 版（pydantic と fastddd）と同じメッセージにする。
func validationDetail(ve *account.ValidationError) []fieldError {
	out := make([]fieldError, 0, len(ve.Fields))
	for _, f := range ve.Fields {
		var typ, msg string
		switch f.Kind {
		case account.KindTooShort:
			typ, msg = "string_too_short", fmt.Sprintf("%d文字以上で入力してください。", f.Min)
		case account.KindTooLong:
			typ, msg = "string_too_long", fmt.Sprintf("%d文字以内で入力してください。", f.Max)
		case account.KindMissing:
			typ, msg = "string_type", "文字列で入力してください。入力タイプ(<class 'NoneType'>)"
		default:
			typ, msg = "value_error", "正しいメールアドレスを入力してください。"
		}
		out = append(out, fieldError{Msg: msg, Name: f.Field, Type: typ})
	}
	return out
}
