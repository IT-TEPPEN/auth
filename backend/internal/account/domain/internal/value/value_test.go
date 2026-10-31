package value

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// 期待値は Python 版（pydantic の EmailStr）で確かめたもの
func TestNewEmail(t *testing.T) {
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
		got, err := NewEmail(in)
		if want == "" {
			var v *Violation
			if !errors.As(err, &v) || v.Kind != KindInvalid {
				t.Errorf("%q: 正しいとみなしました（%q, %v）", in, got, err)
			}
			continue
		}
		if err != nil || got.String() != want {
			t.Errorf("%q: got %q (%v), want %q", in, got, err, want)
		}
	}
}

func TestLengthRules(t *testing.T) {
	check := func(name string, err error, want *Violation) {
		t.Helper()
		var got *Violation
		errors.As(err, &got)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", name, got, want)
		}
	}
	_, err := NewPassword("1234567")
	check("7 文字のパスワード", err, &Violation{Kind: KindTooShort, Min: 8})
	_, err = NewPassword(strings.Repeat("a", 51))
	check("51 文字のパスワード", err, &Violation{Kind: KindTooLong, Max: 50})
	_, err = NewPassword("パスワード１２３") // 文字数で数える
	check("全角 8 文字のパスワード", err, nil)
	_, err = NewEmployeeNum("123456789012")
	check("12 桁の社員番号", err, &Violation{Kind: KindTooLong, Max: 11})
	_, err = NewPersonName("")
	check("空の氏名", err, &Violation{Kind: KindTooShort, Min: 1})
	_, err = NewPhsNumber("123")
	check("3 桁の PHS 番号", err, &Violation{Kind: KindTooShort, Min: 4})
}

func TestID(t *testing.T) {
	if _, err := NewID(0); !errors.Is(err, ErrInvalidID) {
		t.Errorf("0: err = %v", err)
	}
	id, err := NewID(7)
	if err != nil || id.Int64() != 7 || id.IsZero() {
		t.Errorf("7: id=%v err=%v", id, err)
	}
	if !(ID{}).IsZero() {
		t.Error("ゼロ値が払い出し済みになっています")
	}
}

func TestRequired(t *testing.T) {
	s := "x"
	if v, err := Required(&s); err != nil || v != "x" {
		t.Errorf("v=%q err=%v", v, err)
	}
	var vi *Violation
	if _, err := Required(nil); !errors.As(err, &vi) || vi.Kind != KindMissing {
		t.Errorf("nil: err = %v", err)
	}
}
