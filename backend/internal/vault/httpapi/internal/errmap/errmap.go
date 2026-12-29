// Package errmap maps vault errors to their answers in the API: status, error code and message.
// Error codes are written only here.
package errmap

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
	"github.com/IT-TEPPEN/auth/internal/vault/app"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

var errorCodes = []httpx.ErrorCode{
	{Err: domain.ErrItemNotFound, Status: http.StatusNotFound, Code: "USE001", Message: "指定された秘密の項目はありません。"},
	{Err: app.ErrNotAllowedReadItem, Status: http.StatusForbidden, Code: "USE002", Message: "この秘密の項目を見る権限がありません。"},
	{Err: app.ErrGroupNotFound, Status: http.StatusNotFound, Code: "USE003", Message: "指定されたグループはありません。"},
	{Err: app.ErrNotAllowedRegisterItem, Status: http.StatusForbidden, Code: "USE004", Message: "このグループに秘密の項目を登録する権限がありません。グループのメンバーだけが登録できます。"},
	{Err: domain.ErrDuplicateItemName, Status: http.StatusConflict, Code: "USE005", Message: "グループに同じ名前の秘密の項目があります。"},
	{Err: domain.ErrAlreadyExpired, Status: http.StatusUnprocessableEntity, Code: "USE006", Message: "期限の過ぎた秘密は預けられません。"},
	{Err: domain.ErrItemChanged, Status: http.StatusConflict, Code: "USE007", Message: "秘密の項目がほかの操作で先に変わりました。読み直してからやり直してください。"},
	{Err: app.ErrNotAllowedReplaceSecret, Status: http.StatusForbidden, Code: "USE008", Message: "この秘密を差し替える権限がありません。持ち主のグループのメンバーだけが差し替えられます。"},
	{Err: app.ErrNotAllowedChangeItem, Status: http.StatusForbidden, Code: "USE009", Message: "この秘密の項目を変える権限がありません。持ち主のグループの管理者だけが、使い方と自動の入れ替えの変更・停止・再開・削除をできます。"},
	{Err: domain.ErrShareWithOwner, Status: http.StatusUnprocessableEntity, Code: "USE010", Message: "持ち主のグループには共有できません。"},
	{Err: domain.ErrShareAlreadyExpired, Status: http.StatusUnprocessableEntity, Code: "USE011", Message: "期限の過ぎた共有はできません。"},
	{Err: app.ErrNotAllowedShareItem, Status: http.StatusForbidden, Code: "USE012", Message: "この秘密の項目を共有する権限がありません。持ち主のグループの管理者だけが共有できます。"},
	{Err: domain.ErrShareNotFound, Status: http.StatusNotFound, Code: "USE013", Message: "この秘密の項目は、指定されたグループに共有されていません。"},
	{Err: app.ErrNotAllowedUnshareItem, Status: http.StatusForbidden, Code: "USE014", Message: "この共有を外す権限がありません。持ち主のグループか、共有されたグループの管理者だけが外せます。"},
	{Err: app.ErrNotAllowedTakeOut, Status: http.StatusForbidden, Code: "USE015", Message: "この秘密を取り出す権限がありません。持ち主のグループと、共有されたグループのシステムユーザーだけが取り出せます。"},
	{Err: app.ErrNotAllowedTakeOutSuspended, Status: http.StatusForbidden, Code: "USE016", Message: "停止中の秘密の項目は取り出せません。持ち主のグループの管理者に再開を頼んでください。"},
	{Err: domain.ErrNoItemMatches, Status: http.StatusNotFound, Code: "USE017", Message: "条件に合う秘密の項目がありません。種類と属性を確かめてください。使えるのは、自分のグループの項目と、共有された項目だけです。"},
	{Err: domain.ErrItemsMatchMany, Status: http.StatusConflict, Code: "USE018", Message: "条件に合う秘密の項目が 2 つ以上あります。属性を足して、1 つに絞ってください。"},
	{Err: domain.ErrNotRotatable, Status: http.StatusUnprocessableEntity, Code: "USE019", Message: "この種類の秘密は、認証アプリからは入れ替えられません。新しい値に差し替えてください。"},
	{Err: domain.ErrItemSuspended, Status: http.StatusConflict, Code: "USE020", Message: "停止中の秘密の項目は入れ替えられません。再開してからやり直してください。"},
	{Err: app.ErrNotRotated, Status: http.StatusConflict, Code: "USE021", Message: "秘密を入れ替えられませんでした。属性と今の秘密の値が正しいか、認証アプリから接続先につながるかを確かめて、もう一度入れ替えてください。途中で止まっていても、続きから入れ替えます。"},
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
		case validation.KindTooLong:
			e.Code, e.Message = httpx.InputTooLong, tooLong(field)
		case validation.KindNotOneOf:
			e.Code, e.Message = httpx.InputNotOneOf, "選べる値のどれかにしてください。"
		case validation.KindDuplicate:
			e.Code, e.Message = httpx.InputDuplicate, "同じ値が 2 回あります。"
		default: // KindInvalidFormat
			e.Code, e.Message = httpx.InputInvalidFormat, "形式が正しくありません。"
		}
		errs = append(errs, e)
	}
	return errs
}

// tooLong: the lists bound how many they hold; the secrets also bound their size.
func tooLong(field validation.FieldViolation) string {
	max := strconv.Itoa(field.Max)
	switch {
	case field.Field == "secrets" && field.Max == domain.SecretsMaxBytes:
		return "秘密の値は、合わせて " + strconv.Itoa(field.Max>>10) + " KiB までにしてください。"
	case field.Field == "tags", field.Field == "attributes", field.Field == "secrets":
		return max + " 個までにしてください。"
	}
	return max + " 文字までにしてください。"
}
