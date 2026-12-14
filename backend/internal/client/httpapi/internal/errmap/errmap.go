// Package errmap maps client errors to their answers in the API: status, error code and message.
// Error codes are written only here.
package errmap

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

var errorCodes = []httpx.ErrorCode{
	{Err: domain.ErrAPINotFound, Status: http.StatusNotFound, Code: "UAP001", Message: "指定された API はありません。"},
	{Err: app.ErrNotAllowedRegisterAPI, Status: http.StatusForbidden, Code: "UAP002", Message: "API を登録する権限がありません。"},
	{Err: domain.ErrDuplicateIdentifier, Status: http.StatusConflict, Code: "UAP003", Message: "同じ識別子の API がすでにあります。"},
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
		case domain.KindTooLong:
			e.Code, e.Message = httpx.InputTooLong, strconv.Itoa(field.Max)+" 文字までにしてください。"
			if field.Field == "scopes" {
				e.Message = strconv.Itoa(field.Max) + " 個までにしてください。"
			}
		case domain.KindDuplicate:
			e.Code, e.Message = httpx.InputDuplicate, "同じ名前のスコープがあります。"
		default: // only the identifier and the scope names have a format (ADR-025 §2-3)
			e.Code, e.Message = httpx.InputInvalidFormat, "英小文字で始め、英小文字・数字・_ . - : だけにしてください。"
			if field.Field == "identifier" {
				e.Message = "https の URL（ホスト名を含み、クエリ・フラグメント・末尾の / なし）にしてください。"
			}
		}
		errs = append(errs, e)
	}
	return errs
}
