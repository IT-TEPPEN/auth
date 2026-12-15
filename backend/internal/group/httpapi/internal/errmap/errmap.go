// Package errmap maps group errors to their answers in the API: status, error code and message.
// Error codes are written only here.
package errmap

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/group/app"
	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

var errorCodes = []httpx.ErrorCode{
	{Err: domain.ErrGroupNotFound, Status: http.StatusNotFound, Code: "UGR001", Message: "指定されたグループはありません。"},
	{Err: app.ErrNotAllowedReadGroup, Status: http.StatusForbidden, Code: "UGR002", Message: "このグループを見る権限がありません。"},
	{Err: app.ErrNotAllowedChangeGroup, Status: http.StatusForbidden, Code: "UGR003", Message: "このグループを変える権限がありません。"},
	{Err: app.ErrNotAllowedDeleteGroup, Status: http.StatusForbidden, Code: "UGR004", Message: "このグループを消す権限がありません。"},
	{Err: domain.ErrVersionConflict, Status: http.StatusConflict, Code: "UGR005", Message: "グループがほかの操作で先に変わりました。読み直してから変えてください。"},
}

// Write responds 400 for input errors and 500 for unmapped errors.
func Write(c *gin.Context, err error) {
	var invalid *domain.ValidationError
	if errors.As(err, &invalid) {
		httpx.WriteInputErrors(c, inputErrors(invalid))
		return
	}
	httpx.WriteError(c, err, errorCodes)
}

func inputErrors(invalid *domain.ValidationError) []httpx.InputError {
	errs := make([]httpx.InputError, 0, len(invalid.Fields))
	for _, field := range invalid.Fields {
		e := httpx.InputError{In: "body", Field: field.Field}
		switch field.Kind {
		case domain.KindTooShort:
			e.Code, e.Message = httpx.InputTooShort, "入力してください。"
		default: // KindTooLong
			e.Code, e.Message = httpx.InputTooLong, strconv.Itoa(field.Max)+" 文字までにしてください。"
		}
		errs = append(errs, e)
	}
	return errs
}
