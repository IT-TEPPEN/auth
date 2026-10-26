package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IT-TEPPEN/auth/internal/application/auth"
	"github.com/IT-TEPPEN/auth/internal/domain/account"
)

func respond(t *testing.T, err error) (int, any) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("GET", "/", nil)
	writeError(c, err)
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return rec.Code, body["detail"]
}

func TestBusinessErrorsUsePythonCodes(t *testing.T) {
	status, detail := respond(t, fmt.Errorf("包んでも: %w", auth.ErrSignInFailed))
	if status != 400 || detail != "[UAU007] メールアドレスもしくはパスワードが間違っています。" {
		t.Errorf("%d %v", status, detail)
	}
	status, detail = respond(t, account.ErrDuplicateEmployeeNum)
	if status != 409 || detail != "[UUI003] 指定された社員番号は既に登録されています。" {
		t.Errorf("%d %v", status, detail)
	}
}

func TestValidationErrorsUsePydanticMessages(t *testing.T) {
	var v account.Violations
	_, err := account.NewPassword("short")
	v.Add("password", err)
	_, err = account.NewEmail("not-an-email")
	v.Add("email", err)
	v.Missing("last_name")

	status, detail := respond(t, v.Err())

	want := []any{
		map[string]any{"msg": "8文字以上で入力してください。", "name": "password", "type": "string_too_short"},
		map[string]any{"msg": "正しいメールアドレスを入力してください。", "name": "email", "type": "value_error"},
		map[string]any{"msg": "文字列で入力してください。入力タイプ(<class 'NoneType'>)", "name": "last_name", "type": "string_type"},
	}
	if status != 400 || !reflect.DeepEqual(detail, want) {
		t.Errorf("%d %v", status, detail)
	}
}

func TestUnknownErrorIs500(t *testing.T) {
	status, detail := respond(t, errors.New("DB が落ちた"))
	if status != 500 || detail != "Internal Server Error" {
		t.Errorf("%d %v", status, detail)
	}
}
