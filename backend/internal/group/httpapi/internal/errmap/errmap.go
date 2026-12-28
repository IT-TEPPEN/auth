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
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

var errorCodes = []httpx.ErrorCode{
	{Err: domain.ErrGroupNotFound, Status: http.StatusNotFound, Code: "UGR001", Message: "指定されたグループはありません。"},
	{Err: app.ErrNotAllowedReadGroup, Status: http.StatusForbidden, Code: "UGR002", Message: "このグループを見る権限がありません。"},
	{Err: app.ErrNotAllowedChangeGroup, Status: http.StatusForbidden, Code: "UGR003", Message: "このグループを変える権限がありません。"},
	{Err: app.ErrNotAllowedDeleteGroup, Status: http.StatusForbidden, Code: "UGR004", Message: "このグループを消す権限がありません。"},
	{Err: domain.ErrVersionConflict, Status: http.StatusConflict, Code: "UGR005", Message: "グループがほかの操作で先に変わりました。読み直してから変えてください。"},
	{Err: app.ErrAccountNotFound, Status: http.StatusNotFound, Code: "UGR006", Message: "足すユーザーがいないか、無効です。"},
	{Err: domain.ErrNotMember, Status: http.StatusNotFound, Code: "UGR007", Message: "指定されたユーザーは、グループのメンバーではありません。"},
	{Err: domain.ErrNotManager, Status: http.StatusNotFound, Code: "UGR008", Message: "指定されたユーザーは、グループの管理者ではありません。"},
	{Err: domain.ErrLastManager, Status: http.StatusConflict, Code: "UGR009", Message: "最後の管理者は外せません。先にほかの人を管理者にしてください。"},
	{Err: app.ErrNoActiveManagerLeft, Status: http.StatusConflict, Code: "UGR010", Message: "有効な管理者がいなくなるため外せません。先にほかの人を管理者にしてください。"},
	{Err: app.ErrNotAllowedAddSystemUser, Status: http.StatusForbidden, Code: "UGR011", Message: "システムユーザーの管理者でないため、グループに入れられません。"},
	{Err: app.ErrSystemUserNotFound, Status: http.StatusNotFound, Code: "UGR012", Message: "システムユーザーがいないか、削除されています。"},
	{Err: domain.ErrSystemUserInAnotherGroup, Status: http.StatusConflict, Code: "UGR013", Message: "このシステムユーザーは、ほかのグループに入っています。システムユーザーが入れるグループは 1 つだけです。"},
	{Err: app.ErrGroupHasItems, Status: http.StatusConflict, Code: "UGR015", Message: "秘密の項目か、ほかのグループから共有された項目が残っているグループは消せません。先に項目を削除し、共有を外してください。"},
	{Err: domain.ErrSystemUserNotInGroup, Status: http.StatusNotFound, Code: "UGR014", Message: "このシステムユーザーは、グループに入っていません。"},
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
		case validation.KindTooShort:
			e.Code, e.Message = httpx.InputTooShort, "入力してください。"
		default: // KindTooLong
			e.Code, e.Message = httpx.InputTooLong, strconv.Itoa(field.Max)+" 文字までにしてください。"
		}
		errs = append(errs, e)
	}
	return errs
}
