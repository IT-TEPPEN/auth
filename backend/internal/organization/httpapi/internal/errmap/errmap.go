// Package errmap maps organization errors to their answers in the API: status, error code and message.
// Error codes are written only here.
package errmap

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/organization/app"
	"github.com/IT-TEPPEN/auth/internal/organization/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

var errorCodes = []httpx.ErrorCode{
	{Err: domain.ErrNotFound, Status: http.StatusNotFound, Code: "UOR002", Message: "組織が見つかりません。"},
	{Err: app.ErrNotAllowedAdd, Status: http.StatusForbidden, Code: "UOR101", Message: "組織の追加が許可されていません。"},
	{Err: domain.ErrParentNotFound, Status: http.StatusBadRequest, Code: "UOR102", Message: "親組織が存在しないため、組織の追加ができません。"},
	{Err: domain.ErrDuplicateName, Status: http.StatusConflict, Code: "UOR103", Message: "同じ名前の組織が既に存在するため、組織の追加ができません。"},
	{Err: app.ErrNotAllowedRemove, Status: http.StatusForbidden, Code: "UOR104", Message: "組織の削除が許可されていません。"},
	{Err: domain.ErrHasChildren, Status: http.StatusBadRequest, Code: "UOR105", Message: "子組織が存在するため、組織の削除ができません。"},
}

func Write(c *gin.Context, err error) {
	var ve *validation.Error
	if errors.As(err, &ve) {
		errs := make([]httpx.FieldError, 0, len(ve.Fields))
		for _, f := range ve.Fields {
			if f.Kind == validation.KindTooLong {
				errs = append(errs, httpx.StringTooLong(f.Field, f.Max))
			} else {
				errs = append(errs, httpx.StringTooShort(f.Field, f.Min))
			}
		}
		httpx.WriteFieldErrors(c, errs)
		return
	}
	httpx.WriteError(c, err, errorCodes)
}
