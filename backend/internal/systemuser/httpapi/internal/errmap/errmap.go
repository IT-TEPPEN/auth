// Package errmap maps system user errors to the API contract (status, error code and message of the Python version).
// Error codes are written only here.
package errmap

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

var errorCodes = []httpx.ErrorCode{
	{Err: domain.ErrDuplicateName, Status: http.StatusConflict, Code: "USU003", Message: "指定されたユーザ名は既に登録されています。"},
	{Err: app.ErrNotFound, Status: http.StatusNotFound, Code: "USU004", Message: "指定されたIDのシステムユーザは存在しません。"},
	{Err: app.ErrManagerNotFound, Status: http.StatusNotFound, Code: "USU005", Message: "管理者に追加するユーザが存在しないか、無効です。"},
	{Err: domain.ErrNotManager, Status: http.StatusNotFound, Code: "USU006", Message: "指定されたユーザはシステムユーザの管理者ではありません。"},
	{Err: domain.ErrLastManager, Status: http.StatusBadRequest, Code: "USU007", Message: "最後の管理者は外せません。"},
	{Err: app.ErrNoActiveManagerLeft, Status: http.StatusBadRequest, Code: "USU008", Message: "有効な管理者がいなくなるため外せません。"},
	{Err: domain.ErrAccessKeyNotFound, Status: http.StatusNotFound, Code: "USU201", Message: "指定されたIDのアクセスキーは存在しません。"},
	{Err: domain.ErrHasAccessKeys, Status: http.StatusBadRequest, Code: "USU202", Message: "アクセスキーを持つシステムユーザは削除できません。"},
	{Err: app.ErrNotAllowedDelete, Status: http.StatusForbidden, Code: "USU305", Message: "システムユーザの削除は許可されていません。"},
	{Err: app.ErrNotAllowedIssueKey, Status: http.StatusForbidden, Code: "USU306", Message: "アクセスキーの作成は許可されていません。"},
	{Err: app.ErrNotAllowedRemoveKey, Status: http.StatusForbidden, Code: "USU307", Message: "アクセスキーの削除は許可されていません。"},
	{Err: app.ErrNotAllowedUpdateKey, Status: http.StatusForbidden, Code: "USU308", Message: "アクセスキーの更新は許可されていません。"},
	{Err: app.ErrNotAllowedUpdate, Status: http.StatusForbidden, Code: "USU309", Message: "システムユーザの更新は許可されていません。"},
}

// Write answers invalid input with 400 in fastddd's format, as the Python version does for USU002.
func Write(c *gin.Context, err error) {
	var ve *domain.ValidationError
	if errors.As(err, &ve) {
		httpx.WriteFieldErrors(c, []httpx.FieldError{fieldError(ve)})
		return
	}
	httpx.WriteError(c, err, errorCodes)
}

// The Python version answers 500 for the kinds other than too_short and too_long (its validation
// of the access key and its lifetime is not mapped to a response); they follow fastddd's format here.
func fieldError(ve *domain.ValidationError) httpx.FieldError {
	switch ve.Kind {
	case domain.KindTooShort:
		return httpx.StringTooShort(ve.Field, ve.Limit)
	case domain.KindTooLong:
		return httpx.StringTooLong(ve.Field, ve.Limit)
	case domain.KindRequired:
		return httpx.FieldError{Msg: "必須項目です。", Name: ve.Field, Type: "missing"}
	case domain.KindInvalidChoice:
		return httpx.FieldError{Msg: strings.Join(domain.TimeUnitNames(), "・") + " のいずれかを入力してください。", Name: ve.Field, Type: "enum"}
	case domain.KindNotPositive:
		return httpx.FieldError{Msg: "1以上で入力してください。", Name: ve.Field, Type: "greater_than_equal"}
	default:
		return httpx.FieldError{Msg: "有効期限が長すぎます。", Name: ve.Field, Type: "value_error"}
	}
}
