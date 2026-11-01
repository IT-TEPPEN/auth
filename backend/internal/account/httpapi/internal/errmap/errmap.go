// Package errmap は、account のエラーを API の契約（Python 版と同じステータス・エラーコード・メッセージ）に変換する。
// エラーコードは、ここにだけ書く。
package errmap

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

// errorCodes は、account のエラーを Python 版のエラー（UAU・UUI）に対応させる。エラーコードは API の契約なので、ここにだけ書く。
var errorCodes = []httpx.ErrorCode{
	{Err: domain.ErrDuplicateEmail, Status: http.StatusConflict, Code: "UAU002", Message: "指定されたメールアドレスは既に登録されています。"},
	{Err: app.ErrVerificationCodeMismatch, Status: http.StatusBadRequest, Code: "UAU004", Message: "検証用コードの検証に失敗しました。"},
	{Err: app.ErrVerificationCodeReissued, Status: http.StatusBadRequest, Code: "UAU005", Message: "検証用コードの生成に失敗しました。"},
	{Err: app.ErrNoVerificationCode, Status: http.StatusBadRequest, Code: "UAU006", Message: "検証用コードが存在しません。"},
	{Err: app.ErrSignInFailed, Status: http.StatusBadRequest, Code: "UAU007", Message: "メールアドレスもしくはパスワードが間違っています。"},
	{Err: app.ErrEmailNotRegistered, Status: http.StatusNotFound, Code: "UAU008", Message: "指定されたメールアドレスは登録されていません。"},
	{Err: app.ErrPasswordTokenNotFound, Status: http.StatusNotFound, Code: "UAU009", Message: "指定されたパスワードリセットトークンは存在しません。"},
	{Err: app.ErrWrongCurrentPassword, Status: http.StatusBadRequest, Code: "UAU012", Message: "パスワードが間違っています。"},
	{Err: app.ErrAccountNotFound, Status: http.StatusNotFound, Code: "UAU013", Message: "指定されたユーザは存在しません。"},
	{Err: app.ErrNotAllowedCreateUser, Status: http.StatusForbidden, Code: "UAU101", Message: "ユーザの作成権限がありません。"},
	{Err: domain.ErrDuplicateEmployeeNum, Status: http.StatusConflict, Code: "UUI003", Message: "指定された社員番号は既に登録されています。"},
}

// fieldError は、入力チェックのエラー 1 件（Python 版の fastddd の形）。
type fieldError struct {
	Msg  string `json:"msg"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// Write はエラーを返す。入力チェックのエラーは、Python 版（pydantic と fastddd）と同じ形にする。
func Write(c *gin.Context, err error) {
	var ve *domain.ValidationError
	if errors.As(err, &ve) {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"detail": validationDetail(ve)})
		return
	}
	httpx.WriteError(c, err, errorCodes)
}

func validationDetail(ve *domain.ValidationError) []fieldError {
	out := make([]fieldError, 0, len(ve.Fields))
	for _, f := range ve.Fields {
		var typ, msg string
		switch f.Kind {
		case domain.KindTooShort:
			typ, msg = "string_too_short", fmt.Sprintf("%d文字以上で入力してください。", f.Min)
		case domain.KindTooLong:
			typ, msg = "string_too_long", fmt.Sprintf("%d文字以内で入力してください。", f.Max)
		case domain.KindMissing:
			typ, msg = "string_type", "文字列で入力してください。入力タイプ(<class 'NoneType'>)"
		default:
			typ, msg = "value_error", "正しいメールアドレスを入力してください。"
		}
		out = append(out, fieldError{Msg: msg, Name: f.Field, Type: typ})
	}
	return out
}
