// Package errmap maps client errors to their answers in the API: status, error code and message.
// Error codes are written only here.
package errmap

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
)

var errorCodes = []httpx.ErrorCode{
	{Err: domain.ErrAPINotFound, Status: http.StatusNotFound, Code: "UAP001", Message: "指定された API はありません。"},
	{Err: app.ErrNotAllowedRegisterAPI, Status: http.StatusForbidden, Code: "UAP002", Message: "このアプリに API を作る権限がありません。"},
	{Err: app.ErrNotAllowedChangeAPI, Status: http.StatusForbidden, Code: "UAP004", Message: "この API を変える権限がありません。"},
	{Err: domain.ErrVersionConflict, Status: http.StatusConflict, Code: "UAP005", Message: "API がほかの操作で先に変わりました。読み直してから変えてください。"},
	{Err: domain.ErrIdentifierImmutable, Status: http.StatusConflict, Code: "UAP006", Message: "API の識別子は変えられません。"},
	{Err: domain.ErrSelfAPIImmutable, Status: http.StatusConflict, Code: "UAP007", Message: "認証アプリ自身の API は変えられません。"},
	{Err: domain.ErrAppHasAPI, Status: http.StatusConflict, Code: "UAP008", Message: "このアプリには、もう API があります。"},
	{Err: domain.ErrScopeInUse, Status: http.StatusConflict, Code: "UAP009", Message: "許可か申し込みのあるスコープは消せません。先に取り消してください。"},

	{Err: domain.ErrGrantNotFound, Status: http.StatusNotFound, Code: "UAG001", Message: "指定された許可はありません。"},
	{Err: domain.ErrNoSuchScope, Status: http.StatusNotFound, Code: "UAG002", Message: "API に、指定されたスコープはありません。"},
	{Err: app.ErrNotAllowedReadGrants, Status: http.StatusForbidden, Code: "UAG003", Message: "この許可の一覧を見る権限がありません。"},
	{Err: app.ErrNotAllowedRequestGrant, Status: http.StatusForbidden, Code: "UAG004", Message: "このアプリで申し込む権限がありません。"},
	{Err: app.ErrNotAllowedDecideGrant, Status: http.StatusForbidden, Code: "UAG005", Message: "この申し込みを許すか断る権限がありません。"},
	{Err: app.ErrNotAllowedRevokeGrant, Status: http.StatusForbidden, Code: "UAG006", Message: "この許可を取り消す権限がありません。"},
	{Err: domain.ErrOwnAPI, Status: http.StatusConflict, Code: "UAG007", Message: "アプリ自身の API には申し込めません。"},
	{Err: domain.ErrNotRequested, Status: http.StatusConflict, Code: "UAG008", Message: "許した申し込みは断れません。取り消してください。"},
	{Err: domain.ErrDuplicateGrant, Status: http.StatusConflict, Code: "UAG009", Message: "同じ申し込みがほかの操作と重なりました。読み直してください。"},

	{Err: domain.ErrAppNotFound, Status: http.StatusNotFound, Code: "UCA001", Message: "指定されたアプリはありません。"},
	{Err: app.ErrNotAllowedReadApp, Status: http.StatusForbidden, Code: "UCA002", Message: "このアプリを見る権限がありません。"},
	{Err: app.ErrNotAllowedChangeApp, Status: http.StatusForbidden, Code: "UCA003", Message: "このアプリを変える権限がありません。"},
	{Err: domain.ErrAppVersionConflict, Status: http.StatusConflict, Code: "UCA004", Message: "アプリがほかの操作で先に変わりました。読み直してから変えてください。"},
	{Err: app.ErrAccountNotFound, Status: http.StatusNotFound, Code: "UCA005", Message: "足すユーザーがいないか、無効です。"},
	{Err: domain.ErrNotOwner, Status: http.StatusNotFound, Code: "UCA006", Message: "指定されたユーザーは、アプリの持ち主ではありません。"},
	{Err: domain.ErrLastOwner, Status: http.StatusConflict, Code: "UCA007", Message: "最後の持ち主は外せません。先にほかの人を持ち主にしてください。"},
	{Err: app.ErrNoActiveOwnerLeft, Status: http.StatusConflict, Code: "UCA008", Message: "有効な持ち主がいなくなるため外せません。先にほかの人を持ち主にしてください。"},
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
		default:
			e.Code, e.Message = httpx.InputInvalidFormat, formatMessage(field.Field)
		}
		errs = append(errs, e)
	}
	return errs
}

func formatMessage(field string) string {
	if strings.HasSuffix(field, ".grant_policy") {
		return "after_approval か on_request にしてください。"
	}
	switch field {
	case "api_id":
		return "API の ID ではありません。"
	case "mode":
		return "delegated か system_user にしてください。"
	default: // the scope names (ADR-025 §3)
		return "英小文字で始め、英小文字・数字・_ . - : だけにしてください。"
	}
}
