package apperr

import (
	"reflect"
	"testing"
)

// 期待値は Python 版（pydantic の EmailStr）で確かめたもの
func TestNormalizeEmail(t *testing.T) {
	cases := map[string]string{
		"User@Example.COM":     "User@example.com",
		"ok@sub.example.co.jp": "ok@sub.example.co.jp",
		" a@example.com ":      "a@example.com",
		"Ａ@example.com":        "Ａ@example.com",
		"a@b":                  "",
		"a@localhost":          "",
		"x@example.test":       "",
		"a b@example.com":      "",
		"not-an-email":         "",
		"@example.com":         "",
	}
	for in, want := range cases {
		got, ok := NormalizeEmail(in)
		if want == "" {
			if ok {
				t.Errorf("%q: 正しいとみなしました（%q）", in, got)
			}
			continue
		}
		if !ok || got != want {
			t.Errorf("%q: got %q (%v), want %q", in, got, ok, want)
		}
	}
}

func TestCheckerMessages(t *testing.T) {
	short, long := "short", "123456789012"
	var c Checker
	c.String("password", &short, 8, 50)
	c.String("employee_num", &long, 1, 11)
	c.String("last_name", nil, 1, 50)

	want := []FieldError{
		{Msg: "8文字以上で入力してください。", Name: "password", Type: "string_too_short"},
		{Msg: "11文字以内で入力してください。", Name: "employee_num", Type: "string_too_long"},
		{Msg: "文字列で入力してください。入力タイプ(<class 'NoneType'>)", Name: "last_name", Type: "string_type"},
	}
	err, ok := c.Err().(*Error)
	if !ok || err.Status != 400 || !reflect.DeepEqual(err.Detail, want) {
		t.Errorf("err = %+v", c.Err())
	}
}
