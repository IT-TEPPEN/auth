package model

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

func mustEmail(t *testing.T, s string) value.Email {
	t.Helper()
	e, err := value.NewEmail(s)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func id(n int64) value.ID { return value.RestoreID(n) }

func hash(s string) value.PasswordHash { return value.RestorePasswordHash("$test$" + s) }

func code(s string) value.SixDigitCode { return value.RestoreSixDigitCode(s) }

func TestEntitiesNeedIssuedID(t *testing.T) {
	email := mustEmail(t, "a@example.com")
	if _, err := SignUp(value.ID{}, email, hash("h")); !errors.Is(err, value.ErrInvalidID) {
		t.Errorf("SignUp: err = %v", err)
	}
	if _, err := NewAdmin(value.ID{}, email, hash("h")); !errors.Is(err, value.ErrInvalidID) {
		t.Errorf("NewAdmin: err = %v", err)
	}
	if _, err := NewVerificationCode(value.ID{}, code("123456"), time.Now()); !errors.Is(err, value.ErrInvalidID) {
		t.Errorf("NewVerificationCode: err = %v", err)
	}
	if _, err := NewPasswordToken(value.ID{}, value.PurposeNewUser, time.Now()); !errors.Is(err, value.ErrInvalidID) {
		t.Errorf("NewPasswordToken: err = %v", err)
	}
}

func TestEntitiesRejectZeroValues(t *testing.T) {
	email := mustEmail(t, "a@example.com")
	if _, err := SignUp(id(1), email, value.PasswordHash{}); !errors.Is(err, value.ErrInvalidPasswordHash) {
		t.Errorf("SignUp: err = %v", err)
	}
	if _, err := CreateByAdmin(id(1), email, value.PasswordHash{}, AdminProfile()); !errors.Is(err, value.ErrInvalidPasswordHash) {
		t.Errorf("CreateByAdmin: err = %v", err)
	}
	if _, err := NewVerificationCode(id(1), value.SixDigitCode{}, time.Now()); !errors.Is(err, value.ErrInvalidSixDigitCode) {
		t.Errorf("NewVerificationCode: err = %v", err)
	}
	if _, err := NewPasswordToken(id(1), value.PasswordTokenPurpose{}, time.Now()); err == nil {
		t.Error("NewPasswordToken: 用途がゼロ値でも作れました")
	}
	a, _ := SignUp(id(1), email, hash("old"))
	if err := a.ChangePassword(value.PasswordHash{}); !errors.Is(err, value.ErrInvalidPasswordHash) {
		t.Errorf("ChangePassword: err = %v", err)
	}
	if err := a.Rehash(value.PasswordHash{}); !errors.Is(err, value.ErrInvalidPasswordHash) {
		t.Errorf("Rehash: err = %v", err)
	}
	if a.PasswordHash() != hash("old") {
		t.Errorf("ゼロ値で上書きされました: %v", a.PasswordHash())
	}
}

func TestNewProfileCollectsAllViolations(t *testing.T) {
	long, empty, phs := "123456789012", "", "12"
	_, err := NewProfile(ProfileInput{EmployeeNum: &long, LastName: &empty, PhsNumber: &phs})

	var ve *value.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("err = %v", err)
	}
	want := []value.FieldViolation{
		{Field: "employee_num", Violation: value.Violation{Kind: value.KindTooLong, Max: 11}},
		{Field: "last_name", Violation: value.Violation{Kind: value.KindTooShort, Min: 1}},
		{Field: "first_name", Violation: value.Violation{Kind: value.KindMissing}},
		{Field: "phs_number", Violation: value.Violation{Kind: value.KindTooShort, Min: 4}},
	}
	if !reflect.DeepEqual(ve.Fields, want) {
		t.Errorf("got %+v", ve.Fields)
	}
}

func TestValidateNewUserChecksEmailFirst(t *testing.T) {
	bad, empty := "not-an-email", ""
	_, _, err := ValidateNewUser(NewUserInput{Email: &bad, ProfileInput: ProfileInput{LastName: &empty}})

	// As in the Python version, profile errors are not reported when the email is invalid.
	var ve *value.ValidationError
	if !errors.As(err, &ve) || len(ve.Fields) != 1 || ve.Fields[0].Field != "email" || ve.Fields[0].Kind != value.KindInvalid {
		t.Errorf("err = %v", err)
	}
	if _, _, err := ValidateNewUser(NewUserInput{}); !errors.As(err, &ve) || ve.Fields[0].Kind != value.KindMissing {
		t.Errorf("未入力: err = %v", err)
	}
}

func TestValidateSignUpCollectsBoth(t *testing.T) {
	_, _, err := ValidateSignUp("not-an-email", "short")
	var ve *value.ValidationError
	if !errors.As(err, &ve) || len(ve.Fields) != 2 || ve.Fields[0].Field != "email" || ve.Fields[1].Field != "password" {
		t.Errorf("err = %v", err)
	}
}

func TestValidateNewPasswordUsesPasswordField(t *testing.T) {
	short := "short"
	var ve *value.ValidationError
	if _, err := ValidateNewPassword(&short); !errors.As(err, &ve) || ve.Fields[0].Field != "password" || ve.Fields[0].Kind != value.KindTooShort {
		t.Errorf("短い: err = %v", err)
	}
	if _, err := ValidateNewPassword(nil); !errors.As(err, &ve) || ve.Fields[0].Kind != value.KindMissing {
		t.Errorf("未入力: err = %v", err)
	}
}

func TestNewAdmin(t *testing.T) {
	a, err := NewAdmin(id(1), mustEmail(t, "admin@example.com"), hash("h"))
	if err != nil {
		t.Fatal(err)
	}
	if !a.IsAdmin() || !a.EmailVerified() || !a.Initialized() || a.Profile().EmployeeNum().String() != "admin" {
		t.Errorf("admin = %+v", a.Snapshot())
	}
}

func TestAddAdminProfile(t *testing.T) {
	a, _ := SignUp(id(1), mustEmail(t, "admin@example.com"), hash("h"))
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
	a, _ := CreateByAdmin(id(7), mustEmail(t, "a@example.com"), hash("h"), p)
	a.Lock(time.Unix(100, 0))

	if got := RestoreAccount(a.Snapshot()).Snapshot(); !reflect.DeepEqual(got, a.Snapshot()) {
		t.Errorf("got %+v, want %+v", got, a.Snapshot())
	}
}

func TestChangePasswordUnlocks(t *testing.T) {
	a, _ := SignUp(id(1), mustEmail(t, "a@example.com"), hash("old"))
	a.Lock(time.Now())
	if a.CanSignIn() {
		t.Fatal("ロックしたのにサインインできます")
	}

	if err := a.ChangePassword(hash("new")); err != nil {
		t.Fatal(err)
	}

	if !a.CanSignIn() || a.PasswordHash() != hash("new") {
		t.Errorf("account = %+v", a.Snapshot())
	}
}

func TestRehashKeepsLock(t *testing.T) {
	a, _ := SignUp(id(1), mustEmail(t, "a@example.com"), hash("old"))
	a.Lock(time.Now())
	if err := a.Rehash(hash("new")); err != nil {
		t.Fatal(err)
	}
	if a.CanSignIn() {
		t.Error("保存し直しでロックが解除されました")
	}
}

func TestVerificationCode(t *testing.T) {
	now := time.Now()
	c, err := NewVerificationCode(id(1), code("123456"), now)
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
	c.Reissue(code("654321"), now)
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
	newUser, _ := NewPasswordToken(id(1), value.PurposeNewUser, now)
	reset, _ := NewPasswordToken(id(1), value.PurposeResetPassword, now)
	if got := newUser.ExpiresAt().Sub(now); got != 7*24*time.Hour {
		t.Errorf("新規ユーザー: %v", got)
	}
	if got := reset.ExpiresAt().Sub(now); got != 10*time.Minute {
		t.Errorf("再設定: %v", got)
	}
}
