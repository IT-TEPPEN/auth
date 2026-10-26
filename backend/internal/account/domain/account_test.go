package domain

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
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

func TestNewProfileCollectsAllViolations(t *testing.T) {
	long, empty, phs := "123456789012", "", "12"
	_, err := NewProfile(ProfileInput{EmployeeNum: &long, LastName: &empty, PhsNumber: &phs})

	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("err = %v", err)
	}
	want := []FieldViolation{
		{Field: "employee_num", Violation: Violation{Kind: KindTooLong, Max: 11}},
		{Field: "last_name", Violation: Violation{Kind: KindTooShort, Min: 1}},
		{Field: "first_name", Violation: Violation{Kind: KindMissing}},
		{Field: "phs_number", Violation: Violation{Kind: KindTooShort, Min: 4}},
	}
	if !reflect.DeepEqual(ve.Fields, want) {
		t.Errorf("got %+v", ve.Fields)
	}
}

func mustEmail(t *testing.T, s string) Email {
	t.Helper()
	e, err := NewEmail(s)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestEntitiesNeedIssuedID(t *testing.T) {
	email := mustEmail(t, "a@example.com")
	if _, err := SignUp(0, email, "h"); !errors.Is(err, ErrInvalidID) {
		t.Errorf("SignUp: err = %v", err)
	}
	if _, err := NewAdmin(0, email, "h"); !errors.Is(err, ErrInvalidID) {
		t.Errorf("NewAdmin: err = %v", err)
	}
	if _, err := NewVerificationCode(0, "123456", time.Now()); !errors.Is(err, ErrInvalidID) {
		t.Errorf("NewVerificationCode: err = %v", err)
	}
	if _, err := NewPasswordToken(0, PurposeNewUser, time.Now()); !errors.Is(err, ErrInvalidID) {
		t.Errorf("NewPasswordToken: err = %v", err)
	}
}

func TestNewAdmin(t *testing.T) {
	a, err := NewAdmin(1, mustEmail(t, "admin@example.com"), "h")
	if err != nil {
		t.Fatal(err)
	}
	if !a.IsAdmin() || !a.EmailVerified() || !a.Initialized() || a.Profile().EmployeeNum().String() != "admin" {
		t.Errorf("admin = %+v", a.Snapshot())
	}
}

func TestAddAdminProfile(t *testing.T) {
	a, _ := SignUp(1, mustEmail(t, "admin@example.com"), "h")
	if err := a.AddAdminProfile(); err != nil || !a.IsAdmin() || !a.Initialized() {
		t.Fatalf("err = %v, account = %+v", err, a.Snapshot())
	}
	if err := a.AddAdminProfile(); !errors.Is(err, ErrProfileExists) {
		t.Errorf("2 回目: err = %v", err)
	}
}

func TestSnapshotRoundTrip(t *testing.T) {
	num, last, first, phs := "A001", "山田", "太郎", "1234"
	p, err := NewProfile(ProfileInput{EmployeeNum: &num, LastName: &last, FirstName: &first, PhsNumber: &phs})
	if err != nil {
		t.Fatal(err)
	}
	a, _ := CreateByAdmin(7, mustEmail(t, "a@example.com"), "h", p)
	a.Lock(time.Unix(100, 0))

	if got := RestoreAccount(a.Snapshot()).Snapshot(); !reflect.DeepEqual(got, a.Snapshot()) {
		t.Errorf("got %+v, want %+v", got, a.Snapshot())
	}
}

func TestChangePasswordUnlocks(t *testing.T) {
	a, _ := SignUp(1, mustEmail(t, "a@example.com"), "old")
	a.Lock(time.Now())
	if a.CanSignIn() {
		t.Fatal("ロックしたのにサインインできます")
	}

	a.ChangePassword("new")

	if !a.CanSignIn() || a.PasswordHash() != "new" {
		t.Errorf("account = %+v", a.Snapshot())
	}
}

func TestRehashKeepsLock(t *testing.T) {
	a, _ := SignUp(1, mustEmail(t, "a@example.com"), "old")
	a.Lock(time.Now())
	a.Rehash("new")
	if a.CanSignIn() {
		t.Error("保存し直しでロックが解除されました")
	}
}

func TestJudgeFailures(t *testing.T) {
	const ok, ng = true, false
	cases := []struct {
		name   string
		recent []bool // 新しい順
		want   FailureVerdict
	}{
		{"2 回目の失敗", []bool{ng, ng, ok}, FailureVerdict{}},
		{"初めての 3 回連続", []bool{ng, ng, ng}, FailureVerdict{Warn: true}},
		{"成功の後の 3 回連続", []bool{ng, ng, ng, ok, ng}, FailureVerdict{Warn: true}},
		{"4 回連続では警告しない", []bool{ng, ng, ng, ng, ok}, FailureVerdict{}},
		{"5 回連続でロック", []bool{ng, ng, ng, ng, ng}, FailureVerdict{Lock: true}},
		{"失敗と成功の繰り返し", []bool{ng, ok, ng, ok, ng}, FailureVerdict{}},
	}
	for _, c := range cases {
		if got := JudgeFailures(c.recent); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestVerificationCode(t *testing.T) {
	now := time.Now()
	c, err := NewVerificationCode(1, "123456", now)
	if err != nil {
		t.Fatal(err)
	}
	wrong, right := "000000", "123456"

	if c.Check(&wrong, now) != CodeMismatch || c.Check(nil, now) != CodeMismatch {
		t.Fatal("1・2 回目の間違い")
	}
	if c.Check(&wrong, now) != CodeReissue {
		t.Fatal("3 回目の間違いで作り直しにならない")
	}
	c.Reissue("654321", now)
	if c.FailedCount() != 0 || c.Check(&right, now) != CodeMismatch {
		t.Error("作り直した後は、新しいコードだけが一致する")
	}
	right = "654321"
	if c.Check(&right, now.Add(VerificationCodeLifetime+time.Second)) == CodeVerified {
		t.Error("期限切れのコードで検証できました")
	}
}

func TestPasswordTokenLifetime(t *testing.T) {
	now := time.Now()
	newUser, _ := NewPasswordToken(1, PurposeNewUser, now)
	reset, _ := NewPasswordToken(1, PurposeResetPassword, now)
	if got := newUser.ExpiresAt().Sub(now); got != 7*24*time.Hour {
		t.Errorf("新規ユーザー: %v", got)
	}
	if got := reset.ExpiresAt().Sub(now); got != 10*time.Minute {
		t.Errorf("再設定: %v", got)
	}
}
