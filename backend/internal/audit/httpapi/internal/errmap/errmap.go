// Package errmap maps audit log errors to the API contract (status, error code and message, in the
// form of the other APIs; see design-concerns 3). Error codes are written only here.
package errmap

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/audit/app"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

var errorCodes = []httpx.ErrorCode{
	{Err: app.ErrNotAllowedList, Status: http.StatusForbidden, Code: "UAL001", Message: "監査ログの閲覧が許可されていません。"},
	{Err: app.ErrNotAllowedExport, Status: http.StatusForbidden, Code: "UAL002", Message: "監査ログの書き出しが許可されていません。"},
	{Err: app.ErrInvalidPeriod, Status: http.StatusBadRequest, Code: "UAL003", Message: "期間の終わりは、始まりより後にしてください。"},
	{Err: app.ErrTooManyToExport, Status: http.StatusBadRequest, Code: "UAL004",
		Message: fmt.Sprintf("書き出せるのは %d 件までです。期間などで絞り込んでください。", app.ExportLimit)},
}

func Write(c *gin.Context, err error) { httpx.WriteError(c, err, errorCodes) }
