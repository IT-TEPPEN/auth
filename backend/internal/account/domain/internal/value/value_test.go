package value

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
)

// Expected values were checked against pydantic's EmailStr.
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
			var v *validation.Violation
			if !errors.As(err, &v) || v.Kind != validation.KindInvalidFormat {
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
	check := func(name string, err error, want *validation.Violation) {
		t.Helper()
		var got *validation.Violation
		errors.As(err, &got)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", name, got, want)
		}
	}
	_, err := NewPassword("1234567")
	check("7 文字のパスワード", err, &validation.Violation{Kind: validation.KindTooShort, Min: 8})
	_, err = NewPassword(strings.Repeat("a", 51))
	check("51 文字のパスワード", err, &validation.Violation{Kind: validation.KindTooLong, Max: 50})
	_, err = NewPassword("パスワード１２３") // counts characters, not bytes
	check("全角 8 文字のパスワード", err, nil)
	_, err = NewEmployeeNum("123456789012")
	check("12 桁の社員番号", err, &validation.Violation{Kind: validation.KindTooLong, Max: 11})
	_, err = NewPersonName("")
	check("空の氏名", err, &validation.Violation{Kind: validation.KindTooShort, Min: 1})
	_, err = NewPersonName(" \u3000 ")
	check("空白だけの氏名（全角の空白を含む）", err, &validation.Violation{Kind: validation.KindTooShort, Min: 1})
	n, err := NewPersonName("\u3000山田 ")
	check("前後に空白のある氏名", err, nil)
	if n.String() != "山田" {
		t.Errorf("前後の空白が残っています: %q", n.String())
	}
	_, err = NewPhsNumber("123")
	check("3 桁の PHS 番号", err, &validation.Violation{Kind: validation.KindTooShort, Min: 4})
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
	var vi *validation.Violation
	if _, err := Required(nil); !errors.As(err, &vi) || vi.Kind != validation.KindMissing {
		t.Errorf("nil: err = %v", err)
	}
}

func TestNewPasswordHash(t *testing.T) {
	for _, s := range []string{"", "$", "argon2id$x"} {
		if _, err := NewPasswordHash(s); !errors.Is(err, ErrInvalidPasswordHash) {
			t.Errorf("%q: err = %v", s, err)
		}
	}
	h, err := NewPasswordHash("$argon2id$v=19$x")
	if err != nil || h.Reveal() != "$argon2id$v=19$x" || h.IsZero() {
		t.Errorf("h = %v, err = %v", h, err)
	}
}

func TestNewSixDigitCode(t *testing.T) {
	for _, s := range []string{"", "12345", "1234567", "12345a", "１２３４５６"} {
		if _, err := NewSixDigitCode(s); !errors.Is(err, ErrInvalidSixDigitCode) {
			t.Errorf("%q: err = %v", s, err)
		}
	}
	c, err := NewSixDigitCode("012345")
	if err != nil || !c.Matches("012345") || c.Matches("12345") {
		t.Errorf("c = %v, err = %v", c, err)
	}
	if (SixDigitCode{}).Matches("") {
		t.Error("ゼロ値のコードが空の入力と一致しました")
	}
}

func TestNewTokenSecret(t *testing.T) {
	if _, err := NewTokenSecret(""); !errors.Is(err, ErrInvalidTokenSecret) {
		t.Errorf("err = %v", err)
	}
	if s, err := NewTokenSecret("abc"); err != nil || s.Reveal() != "abc" {
		t.Errorf("s = %v, err = %v", s, err)
	}
}

func TestNewOrganizationID(t *testing.T) {
	for _, v := range []int64{0, -1} {
		if _, err := NewOrganizationID(v); !errors.Is(err, ErrInvalidOrganizationID) {
			t.Errorf("%d: err = %v", v, err)
		}
	}
	if id, err := NewOrganizationID(3); err != nil || id.Int64() != 3 {
		t.Errorf("id = %v, err = %v", id, err)
	}
}

func TestParsePasswordTokenPurpose(t *testing.T) {
	for _, p := range []PasswordTokenPurpose{PurposeNewUser, PurposeResetPassword, PurposeSetNewPassword} {
		if got, err := ParsePasswordTokenPurpose(p.String()); err != nil || got != p {
			t.Errorf("%v: got = %v, err = %v", p, got, err)
		}
	}
	for _, s := range []string{"", "other"} {
		if _, err := ParsePasswordTokenPurpose(s); !errors.Is(err, ErrInvalidPasswordTokenPurpose) {
			t.Errorf("%q: err = %v", s, err)
		}
	}
}

func TestParseAccountStatus(t *testing.T) {
	for _, s := range []AccountStatus{StatusActive, StatusDeactivated, StatusDeleted} {
		got, err := ParseAccountStatus(s.String())
		if err != nil || got != s {
			t.Errorf("ParseAccountStatus(%q) = %v, %v", s, got, err)
		}
	}
	for _, s := range []string{"", "removed", "Active"} {
		if _, err := ParseAccountStatus(s); !errors.Is(err, ErrInvalidAccountStatus) {
			t.Errorf("ParseAccountStatus(%q): err = %v", s, err)
		}
	}
}
