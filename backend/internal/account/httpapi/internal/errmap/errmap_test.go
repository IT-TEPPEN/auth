package errmap

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

func respond(t *testing.T, err error) (int, any) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("GET", "/", nil)
	Write(c, err)
	if rec.Code == 500 {
		return rec.Code, rec.Body.String()
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return rec.Code, body["detail"]
}

func TestBusinessErrorsAnswerTheirCodes(t *testing.T) {
	status, detail := respond(t, fmt.Errorf("包んでも: %w", app.ErrSignInFailed))
	if status != 400 || detail != "[UAU007] メールアドレスもしくはパスワードが間違っています。" {
		t.Errorf("%d %v", status, detail)
	}
	status, detail = respond(t, domain.ErrDuplicateEmployeeNum)
	if status != 409 || detail != "[UUI003] 指定された社員番号は既に登録されています。" {
		t.Errorf("%d %v", status, detail)
	}
}

func TestValidationErrorsUsePydanticMessages(t *testing.T) {
	_, _, err := domain.ValidateSignUp("not-an-email", "short")
	status, detail := respond(t, err)
	want := []any{
		map[string]any{"msg": "正しいメールアドレスを入力してください。", "name": "email", "type": "value_error"},
		map[string]any{"msg": "8文字以上で入力してください。", "name": "password", "type": "string_too_short"},
	}
	if status != 400 || !reflect.DeepEqual(detail, want) {
		t.Errorf("%d %v", status, detail)
	}

	_, err = domain.ValidateNewPassword(nil)
	_, detail = respond(t, err)
	want = []any{map[string]any{"msg": "文字列で入力してください。入力タイプ(<class 'NoneType'>)", "name": "password", "type": "string_type"}}
	if !reflect.DeepEqual(detail, want) {
		t.Errorf("未入力: %v", detail)
	}
}

func TestInvalidFormatMessageDependsOnField(t *testing.T) {
	err := &validation.Error{Fields: []validation.FieldViolation{
		{Field: "email", Violation: validation.Violation{Kind: validation.KindInvalidFormat}},
		{Field: "code", Violation: validation.Violation{Kind: validation.KindInvalidFormat}},
	}}
	_, detail := respond(t, err)
	want := []any{
		map[string]any{"msg": "正しいメールアドレスを入力してください。", "name": "email", "type": "value_error"},
		map[string]any{"msg": "正しい形式で入力してください。", "name": "code", "type": "value_error"},
	}
	if !reflect.DeepEqual(detail, want) {
		t.Errorf("%v", detail)
	}
}

// Starlette's 500 is plain text.
func TestUnknownErrorIs500(t *testing.T) {
	status, detail := respond(t, errors.New("DB が落ちた"))
	if status != 500 || detail != "Internal Server Error" {
		t.Errorf("%d %v", status, detail)
	}
}

// The admin gets the system users that would be left unmanaged (ADR-013 6).
func TestUnmanagedSystemUsersAreListed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("PATCH", "/", nil)
	Write(c, fmt.Errorf("account.Service.SetActive: %w", &app.LeavesUnmanagedError{
		SystemUsers: []app.SystemUserRef{{ID: "sysuser-abcd1234", AppID: "app-abcd", Name: "batch", Active: true}},
	}))
	want := `{"detail":"[UAU020] このユーザだけが管理するシステムユーザがあります。","system_users":[{"app_id":"app-abcd","id":"sysuser-abcd1234","name":"batch"}]}`
	if rec.Code != 409 || rec.Body.String() != want {
		t.Errorf("%d %s", rec.Code, rec.Body.String())
	}
}

// Groups come with the system users in one answer, so that one confirmation covers both (ADR-022 §3).
func TestUnmanagedGroupsAreListedWithTheSystemUsers(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  *app.LeavesUnmanagedError
		want string
	}{
		{"groups only", &app.LeavesUnmanagedError{Groups: []app.GroupRef{{ID: "group-abcd", Name: "営業部"}}},
			`{"detail":"[UAU024] このユーザだけが管理するグループがあります。","groups":[{"id":"group-abcd","name":"営業部"}],"system_users":[]}`},
		{"apps only", &app.LeavesUnmanagedError{Apps: []app.AppRef{{ID: "app-abcd", Name: "経費"}}},
			`{"apps":[{"id":"app-abcd","name":"経費"}],"detail":"[UAU025] このユーザだけが持ち主のアプリがあります。","system_users":[]}`},
		{"both", &app.LeavesUnmanagedError{
			SystemUsers: []app.SystemUserRef{{ID: "sysuser-abcd1234", AppID: "app-abcd", Name: "batch", Active: true}},
			Groups:      []app.GroupRef{{ID: "group-abcd", Name: "営業部"}},
		}, `{"detail":"[UAU020] このユーザだけが管理するシステムユーザがあります。","groups":[{"id":"group-abcd","name":"営業部"}],"system_users":[{"app_id":"app-abcd","id":"sysuser-abcd1234","name":"batch"}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest("DELETE", "/", nil)
			Write(c, fmt.Errorf("account.DeleteUserUsecase.Run: %w", tc.err))
			if rec.Code != 409 || rec.Body.String() != tc.want {
				t.Errorf("%d %s", rec.Code, rec.Body.String())
			}
		})
	}
}
