// Package errmap maps system user errors to their answers in the API: status, error code and message.
// Error codes are written only here.
package errmap

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

var errorCodes = []httpx.ErrorCode{
	{Err: app.ErrNotFound, Status: http.StatusNotFound, Code: "USY001", Message: "指定されたシステムユーザーはありません。"},
	{Err: app.ErrAppNotFound, Status: http.StatusNotFound, Code: "USY002", Message: "指定されたアプリはありません。"},
	{Err: app.ErrNotAllowedCreate, Status: http.StatusForbidden, Code: "USY003", Message: "システムユーザーを作れるのは、アプリの持ち主だけです。"},
	{Err: app.ErrAppNotApproved, Status: http.StatusConflict, Code: "USY004", Message: "承認されていないアプリは、システムユーザーを持てません。先に管理者にアプリを承認してもらってください。"},
	{Err: domain.ErrDuplicateName, Status: http.StatusConflict, Code: "USY005", Message: "アプリに同じ名前のシステムユーザーがあります。"},
	{Err: app.ErrNotAllowedUpdate, Status: http.StatusForbidden, Code: "USY006", Message: "このシステムユーザーを変える権限がありません。"},
	{Err: app.ErrNotAllowedDelete, Status: http.StatusForbidden, Code: "USY007", Message: "このシステムユーザーを消す権限がありません。"},
	{Err: domain.ErrVersionConflict, Status: http.StatusConflict, Code: "USY008", Message: "システムユーザーがほかの操作で先に変わりました。読み直してから変えてください。"},
	{Err: app.ErrManagerNotFound, Status: http.StatusNotFound, Code: "USY009", Message: "管理者に足すユーザーがいないか、無効です。"},
	{Err: domain.ErrNotManager, Status: http.StatusNotFound, Code: "USY010", Message: "指定されたユーザーは、システムユーザーの管理者ではありません。"},
	{Err: domain.ErrLastManager, Status: http.StatusConflict, Code: "USY011", Message: "最後の管理者は外せません。先にほかの人を管理者にしてください。"},
	{Err: app.ErrNoActiveManagerLeft, Status: http.StatusConflict, Code: "USY012", Message: "有効な管理者がいなくなるため外せません。先にほかの人を管理者にしてください。"},
	{Err: domain.ErrScopeNotAssignable, Status: http.StatusConflict, Code: "USY013", Message: "アプリがシステムユーザーとして使えないスコープは、割り当てられません。アプリの持ち主が、システムユーザー用に申し込んで許されたスコープを選んでください。"},
	{Err: app.ErrNotAllowedRead, Status: http.StatusForbidden, Code: "USY014", Message: "このシステムユーザーを見る権限がありません。"},
}

// Write responds 400 for input errors and 500 for unmapped errors.
func Write(c *gin.Context, err error) {
	var invalid *validation.Error
	if errors.As(err, &invalid) {
		httpx.WriteInputErrors(c, inputErrors(invalid))
		return
	}
	httpx.WriteError(c, err, errorCodes)
}

func inputErrors(invalid *validation.Error) []httpx.InputError {
	errs := make([]httpx.InputError, 0, len(invalid.Fields))
	for _, field := range invalid.Fields {
		e := httpx.InputError{In: "body", Field: field.Field}
		switch field.Kind {
		case validation.KindMissing:
			e.Code, e.Message = httpx.InputMissing, "入力してください。"
		case validation.KindTooShort:
			e.Code, e.Message = httpx.InputTooShort, "入力してください。"
		default: // KindTooLong
			e.Code, e.Message = httpx.InputTooLong, strconv.Itoa(field.Max)+" 文字までにしてください。"
		}
		errs = append(errs, e)
	}
	return errs
}
