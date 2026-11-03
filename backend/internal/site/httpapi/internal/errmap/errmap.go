// Package errmap maps site errors to the API contract (status, error code and message of the Python version).
// Error codes are written only here.
package errmap

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/site/app"
	"github.com/IT-TEPPEN/auth/internal/site/domain"
)

var errorCodes = []httpx.ErrorCode{
	{Err: app.ErrNotAllowedAdd, Status: http.StatusForbidden, Code: "USI002", Message: "サイトの追加を許可されていません。"},
	{Err: app.ErrNotAllowedDelete, Status: http.StatusForbidden, Code: "USI003", Message: "サイトの削除を許可されていません。"},
	{Err: app.ErrNotFound, Status: http.StatusNotFound, Code: "USI004", Message: "指定されたサイトが存在しません。"},
	{Err: app.ErrPageUnavailable, Status: http.StatusNotFound, Code: "USI005", Message: "指定URLへのリクエストが正常に終了しませんでした。"},
	{Err: app.ErrNotRegistered, Status: http.StatusBadRequest, Code: "USI006", Message: "登録されていないサイトのOGPは取得できません。"},
}

func Write(c *gin.Context, err error) {
	// The Python version answers 500 here: fastddd does not know pydantic's URL error types.
	if errors.Is(err, domain.ErrInvalidURL) {
		httpx.WriteFieldErrors(c, []httpx.FieldError{{Msg: "正しいURLを入力してください。", Name: "url", Type: "url_parsing"}})
		return
	}
	httpx.WriteError(c, err, errorCodes)
}
