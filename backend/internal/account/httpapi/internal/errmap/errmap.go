// Package errmap maps account errors to their answers in the API: status, error code and message.
// Error codes are written only here.
package errmap

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/httpx"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

var errorCodes = []httpx.ErrorCode{
	{Err: domain.ErrDuplicateEmail, Status: http.StatusConflict, Code: "UAU002", Message: "指定されたメールアドレスは既に登録されています。"},
	{Err: app.ErrVerificationCodeMismatch, Status: http.StatusBadRequest, Code: "UAU004", Message: "検証用コードの検証に失敗しました。"},
	{Err: app.ErrVerificationCodeReissued, Status: http.StatusBadRequest, Code: "UAU005", Message: "検証用コードの生成に失敗しました。"},
	{Err: app.ErrNoVerificationCode, Status: http.StatusBadRequest, Code: "UAU006", Message: "検証用コードが存在しません。"},
	{Err: app.ErrSignInFailed, Status: http.StatusBadRequest, Code: "UAU007", Message: "メールアドレスもしくはパスワードが間違っています。"},
	{Err: app.ErrEmailNotRegistered, Status: http.StatusNotFound, Code: "UAU008", Message: "指定されたメールアドレスは登録されていません。"},
	{Err: app.ErrPasswordTokenNotFound, Status: http.StatusNotFound, Code: "UAU009", Message: "指定されたパスワードリセットトークンは存在しません。"},
	{Err: app.ErrWrongCurrentPassword, Status: http.StatusBadRequest, Code: "UAU012", Message: "パスワードが間違っています。"},
	{Err: app.ErrAccountNotFound, Status: http.StatusNotFound, Code: "UAU013", Message: "指定されたユーザは存在しません。"},
	{Err: app.ErrNotAllowedCreateUser, Status: http.StatusForbidden, Code: "UAU101", Message: "ユーザの作成権限がありません。"},
	{Err: app.ErrUserNotFound, Status: http.StatusNotFound, Code: "UAU013", Message: "指定されたユーザは存在しません。"},
	{Err: domain.ErrNoProfile, Status: http.StatusNotFound, Code: "UAU013", Message: "指定されたユーザは存在しません。"},
	{Err: app.ErrCantSetOwnAdmin, Status: http.StatusBadRequest, Code: "UAU014", Message: "自身の権限を変更することはできません。"},
	{Err: app.ErrOrganizationNotFound, Status: http.StatusNotFound, Code: "UAU017", Message: "割当先の組織が存在しないため、割り当てに失敗しました。"},
	{Err: app.ErrNotAllowedSetAdmin, Status: http.StatusForbidden, Code: "UAU103", Message: "ユーザの権限変更権限がありません。"},
	{Err: app.ErrNotAllowedAssign, Status: http.StatusForbidden, Code: "UAU105", Message: "組織の割り当て権限がありません。"},
	{Err: app.ErrNotAllowedUnassign, Status: http.StatusForbidden, Code: "UAU106", Message: "組織の割り当て解除権限がありません。"},
	// ADR-013.
	{Err: app.ErrNotAllowedSetActive, Status: http.StatusForbidden, Code: "UAU107", Message: "ユーザの無効化・有効化の権限がありません。"},
	{Err: app.ErrCantSetOwnActive, Status: http.StatusBadRequest, Code: "UAU018", Message: "自身を無効化・有効化することはできません。"},
	{Err: app.ErrCantDeactivateAdmin, Status: http.StatusBadRequest, Code: "UAU019", Message: "起動時の管理者は無効化できません。"},
	{Err: app.ErrNotAllowedDelete, Status: http.StatusForbidden, Code: "UAU108", Message: "ユーザの削除権限がありません。"},
	{Err: app.ErrCantDeleteSelf, Status: http.StatusBadRequest, Code: "UAU021", Message: "自身を削除することはできません。"},
	{Err: app.ErrCantDeleteAdmin, Status: http.StatusBadRequest, Code: "UAU022", Message: "起動時の管理者は削除できません。"},
	{Err: app.ErrUserDeleted, Status: http.StatusBadRequest, Code: "UAU023", Message: "削除されたユーザは変更できません。"},
	{Err: app.ErrLeavesSystemUsersUnmanaged, Status: http.StatusConflict, Code: "UAU020", Message: "このユーザだけが管理するシステムユーザがあります。"},
	{Err: app.ErrLeavesGroupsUnmanaged, Status: http.StatusConflict, Code: "UAU024", Message: "このユーザだけが管理するグループがあります。"},
	{Err: app.ErrLeavesAppsUnowned, Status: http.StatusConflict, Code: "UAU025", Message: "このユーザだけが持ち主のアプリがあります。"},
	{Err: domain.ErrProfileExists, Status: http.StatusConflict, Code: "UUI002", Message: "ユーザ情報は既に登録されています。"},
	{Err: domain.ErrDuplicateEmployeeNum, Status: http.StatusConflict, Code: "UUI003", Message: "指定された社員番号は既に登録されています。"},
}

// fieldError is one validation error in fastddd's format.
type fieldError struct {
	Msg  string `json:"msg"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// Write formats validation errors like pydantic and fastddd.
func Write(c *gin.Context, err error) {
	var ve *validation.Error
	if errors.As(err, &ve) {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"detail": validationDetail(ve)})
		return
	}
	var unmanaged *app.LeavesUnmanagedError
	if errors.As(err, &unmanaged) {
		writeUnmanaged(c, unmanaged)
		return
	}
	httpx.WriteError(c, err, errorCodes)
}

// invalidMessages are the messages for a malformed value, per field.
var invalidMessages = map[string]string{
	"email": "正しいメールアドレスを入力してください。",
}

func invalidMessage(field string) string {
	if msg, ok := invalidMessages[field]; ok {
		return msg
	}
	return "正しい形式で入力してください。"
}

func validationDetail(ve *validation.Error) []fieldError {
	out := make([]fieldError, 0, len(ve.Fields))
	for _, f := range ve.Fields {
		var typ, msg string
		switch f.Kind {
		case validation.KindTooShort:
			typ, msg = "string_too_short", fmt.Sprintf("%d文字以上で入力してください。", f.Min)
		case validation.KindTooLong:
			typ, msg = "string_too_long", fmt.Sprintf("%d文字以内で入力してください。", f.Max)
		case validation.KindMissing:
			typ, msg = "string_type", "文字列で入力してください。入力タイプ(<class 'NoneType'>)"
		default:
			typ, msg = "value_error", invalidMessage(f.Field)
		}
		out = append(out, fieldError{Msg: msg, Name: f.Field, Type: typ})
	}
	return out
}

// writeUnmanaged adds what would be left without an active manager, so that the admin can give them
// another manager first. groups and apps are there only when there are some, so that the answer about
// system users alone stays as it was.
func writeUnmanaged(c *gin.Context, e *app.LeavesUnmanagedError) {
	users := make([]gin.H, 0, len(e.SystemUsers))
	for _, u := range e.SystemUsers {
		users = append(users, gin.H{"id": u.ID, "app_id": u.AppID, "name": u.Name})
	}
	for _, code := range errorCodes {
		if errors.Is(e, code.Err) {
			body := gin.H{"detail": fmt.Sprintf("[%s] %s", code.Code, code.Message), "system_users": users}
			if len(e.Groups) > 0 {
				groups := make([]gin.H, 0, len(e.Groups))
				for _, g := range e.Groups {
					groups = append(groups, gin.H{"id": g.ID, "name": g.Name})
				}
				body["groups"] = groups
			}
			if len(e.Apps) > 0 {
				apps := make([]gin.H, 0, len(e.Apps))
				for _, a := range e.Apps {
					apps = append(apps, gin.H{"id": a.ID, "name": a.Name})
				}
				body["apps"] = apps
			}
			c.AbortWithStatusJSON(code.Status, body)
			return
		}
	}
}
