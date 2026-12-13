package model

import (
	"errors"
	"reflect"
	"slices"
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

func secret(s string) value.TokenSecret {
	v, _ := value.NewTokenSecret(s)
	return v
}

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
	if _, err := NewPasswordToken(secret("s"), value.ID{}, value.PurposeNewUser, time.Now()); !errors.Is(err, value.ErrInvalidID) {
		t.Errorf("NewPasswordToken: err = %v", err)
	}
}

func TestEntitiesRejectZeroValues(t *testing.T) {
	email := mustEmail(t, "a@example.com")
	if _, err := SignUp(id(1), email, value.PasswordHash{}); !errors.Is(err, value.ErrInvalidPasswordHash) {
		t.Errorf("SignUp: err = %v", err)
	}
	if _, err := CreateByAdmin(id(1), email, value.PasswordHash{}, value.AdminProfile()); !errors.Is(err, value.ErrInvalidPasswordHash) {
		t.Errorf("CreateByAdmin: err = %v", err)
	}
	if _, err := NewVerificationCode(id(1), value.SixDigitCode{}, time.Now()); !errors.Is(err, value.ErrInvalidSixDigitCode) {
		t.Errorf("NewVerificationCode: err = %v", err)
	}
	if _, err := NewPasswordToken(value.TokenSecret{}, id(1), value.PurposeNewUser, time.Now()); !errors.Is(err, value.ErrInvalidTokenSecret) {
		t.Errorf("NewPasswordToken: err = %v", err)
	}
	if _, err := NewPasswordToken(secret("s"), id(1), value.PasswordTokenPurpose{}, time.Now()); err == nil {
		t.Error("NewPasswordToken: 用途がゼロ値でも作れました")
	}
	a, _ := SignUp(id(1), email, hash("old"))
	if err := a.ChangePassword(id(1), value.PasswordHash{}); !errors.Is(err, value.ErrInvalidPasswordHash) {
		t.Errorf("ChangePassword: err = %v", err)
	}
	if err := a.Rehash(value.PasswordHash{}); !errors.Is(err, value.ErrInvalidPasswordHash) {
		t.Errorf("Rehash: err = %v", err)
	}
	if a.PasswordHash() != hash("old") {
		t.Errorf("ゼロ値で上書きされました: %v", a.PasswordHash())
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
	p, err := value.NewProfile(value.ProfileInput{EmployeeNum: &num, LastName: &last, FirstName: &first, PhsNumber: &phs})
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

	if err := a.ChangePassword(id(1), hash("new")); err != nil {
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

	// A missing code is not an attempt (as in the Python version).
	if c.Check(nil, now) != CodeMissing || c.FailedCount() != 0 {
		t.Fatal("a missing code must not count")
	}
	if c.Check(&wrong, now) != CodeMismatch || c.Check(&wrong, now) != CodeMismatch {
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
	newUser, _ := NewPasswordToken(secret("a"), id(1), value.PurposeNewUser, now)
	reset, _ := NewPasswordToken(secret("b"), id(1), value.PurposeResetPassword, now)
	if got := newUser.ExpiresAt().Sub(now); got != 7*24*time.Hour {
		t.Errorf("新規ユーザー: %v", got)
	}
	if got := reset.ExpiresAt().Sub(now); got != 10*time.Minute {
		t.Errorf("再設定: %v", got)
	}
}

func TestProfileOperations(t *testing.T) {
	num, last, first := "A001", "山田", "太郎"
	p, err := value.NewProfile(value.ProfileInput{EmployeeNum: &num, LastName: &last, FirstName: &first})
	if err != nil {
		t.Fatal(err)
	}
	a, _ := SignUp(id(1), mustEmail(t, "a@example.com"), hash("h"))
	org := value.RestoreOrganizationID(5)

	for name, op := range map[string]func() error{
		"UpdateProfile":        func() error { return a.UpdateProfile(id(9), p) },
		"SetAdmin":             func() error { return a.SetAdmin(id(9), true) },
		"AssignOrganization":   func() error { return a.AssignOrganization(id(9), org) },
		"UnassignOrganization": func() error { return a.UnassignOrganization(id(9)) },
	} {
		if err := op(); !errors.Is(err, ErrNoProfile) {
			t.Errorf("%s without a profile: %v", name, err)
		}
	}

	if err := a.RegisterProfile(id(1), p); err != nil {
		t.Fatal(err)
	}
	if err := a.RegisterProfile(id(1), p); !errors.Is(err, ErrProfileExists) {
		t.Errorf("second RegisterProfile: %v", err)
	}
	if err := a.AssignOrganization(id(9), org); err != nil || *a.Profile().OrganizationID() != org {
		t.Errorf("AssignOrganization: %v", err)
	}
	newLast := "佐藤"
	p2, _ := value.NewProfile(value.ProfileInput{EmployeeNum: &num, LastName: &newLast, FirstName: &first})
	if err := a.UpdateProfile(id(1), p2); err != nil || a.Profile().LastName().String() != "佐藤" || *a.Profile().OrganizationID() != org {
		t.Errorf("UpdateProfile must keep the organization: %v", err)
	}
	if err := a.UnassignOrganization(id(9)); err != nil || a.Profile().OrganizationID() != nil {
		t.Errorf("UnassignOrganization: %v", err)
	}
	if err := a.SetAdmin(id(9), true); err != nil || !a.IsAdmin() {
		t.Errorf("SetAdmin: %v", err)
	}
}

func TestDeactivateAndReactivate(t *testing.T) {
	a, err := SignUp(id(1), mustEmail(t, "a@example.com"), hash("h"))
	if err != nil {
		t.Fatal(err)
	}
	if !a.IsActive() || a.Status() != value.StatusActive || a.DeactivatedAt() != nil {
		t.Fatalf("新しいアカウントが有効ではありません: %+v", a.Snapshot())
	}

	now := time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)
	if !a.Deactivate(now) {
		t.Fatal("Deactivate が変化を返しません")
	}
	if a.IsActive() || a.Status() != value.StatusDeactivated || !a.DeactivatedAt().Equal(now) {
		t.Fatalf("無効になっていません: %+v", a.Snapshot())
	}
	if a.Deactivate(now.Add(time.Hour)) || !a.DeactivatedAt().Equal(now) {
		t.Error("無効なアカウントをもう一度無効にすると、時刻が変わります")
	}
	// The lock is separate: a deactivated account is not locked.
	if !a.CanSignIn() {
		t.Error("無効にするとロックもかかります")
	}

	restored := RestoreAccount(a.Snapshot())
	if restored.IsActive() || !restored.DeactivatedAt().Equal(now) {
		t.Errorf("復元で無効の状態が失われます: %+v", restored.Snapshot())
	}

	if !a.Reactivate() || !a.IsActive() || a.DeactivatedAt() != nil {
		t.Fatalf("有効に戻りません: %+v", a.Snapshot())
	}
	if a.Reactivate() {
		t.Error("有効なアカウントを有効に戻すと、変化を返します")
	}
}

func TestDeactivateKeepsAdminAndProfile(t *testing.T) {
	a, err := NewAdmin(id(1), mustEmail(t, "a@example.com"), hash("h"))
	if err != nil {
		t.Fatal(err)
	}
	a.Deactivate(time.Now())
	a.Reactivate()
	if !a.IsAdmin() || a.Profile() == nil {
		t.Errorf("無効にして戻すと、管理者の権限かユーザー情報が失われます: %+v", a.Snapshot())
	}
}

func TestDelete(t *testing.T) {
	a, err := NewAdmin(id(1), mustEmail(t, "a@example.com"), hash("h"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)
	if _, err := a.Delete(now, value.PasswordHash{}); !errors.Is(err, value.ErrInvalidPasswordHash) {
		t.Errorf("使えないパスワードがありません: %v", err)
	}
	if changed, err := a.Delete(now, hash("unusable")); !changed || err != nil {
		t.Fatalf("Delete: %v %v", changed, err)
	}
	if a.IsActive() || !a.IsDeleted() || a.Status() != value.StatusDeleted || !a.DeletedAt().Equal(now) {
		t.Errorf("削除されていません: %+v", a.Snapshot())
	}
	if a.IsAdmin() || a.PasswordHash() != hash("unusable") || a.Profile() == nil || a.Email().String() != "a@example.com" {
		t.Errorf("削除で変わるのは、パスワードと管理者の権限だけです: %+v", a.Snapshot())
	}
	if changed, _ := a.Delete(now.Add(time.Hour), hash("other")); changed || !a.DeletedAt().Equal(now) {
		t.Error("二度目の削除で変わりました")
	}
	if a.Reactivate() || a.Deactivate(now) || a.Status() != value.StatusDeleted {
		t.Error("削除したアカウントの状態が変わりました")
	}
	if restored := RestoreAccount(a.Snapshot()); !restored.IsDeleted() || !restored.DeletedAt().Equal(now) {
		t.Error("削除が保存されません")
	}
}

func TestChangesRecordEvents(t *testing.T) {
	num, last, first := "A001", "山田", "太郎"
	p, err := value.NewProfile(value.ProfileInput{EmployeeNum: &num, LastName: &last, FirstName: &first})
	if err != nil {
		t.Fatal(err)
	}
	a, _ := SignUp(id(1), mustEmail(t, "a@example.com"), hash("h"))
	org := value.RestoreOrganizationID(5)
	admin := id(9)
	verified, reissue := "123456", value.RestoreSixDigitCode("654321")
	setLink, _ := NewPasswordToken(secret("set"), id(1), value.PurposeSetNewPassword, time.Now())

	steps := []struct {
		change func() error
		want   func(Change) Event
	}{
		{func() error { return a.RegisterProfile(id(1), p) }, func(c Change) Event { return ProfileRegistered{By: id(1), Change: c} }},
		{func() error { return a.UpdateProfile(id(1), p) }, func(c Change) Event { return ProfileUpdated{By: id(1), Change: c} }},
		{func() error { return a.SetAdmin(admin, true) }, func(c Change) Event { return AdminSet{By: admin, Change: c} }},
		{func() error { return a.AssignOrganization(admin, org) }, func(c Change) Event { return OrganizationAssigned{By: admin, Change: c} }},
		{func() error { return a.UnassignOrganization(admin) }, func(c Change) Event { return OrganizationUnassigned{By: admin, Change: c} }},
		{func() error { return a.IssueVerificationCode(id(1), code(verified), time.Unix(0, 0)) }, func(Change) Event { return VerificationCodeReplaced{By: id(1), Code: a.verificationCode} }},
		{func() error { _, err := a.VerifyEmail(id(1), &verified, time.Unix(0, 0), reissue); return err }, func(c Change) Event { return EmailVerified{By: id(1), Change: c} }},
		{func() error { a.Lock(time.Unix(100, 0)); return nil }, func(c Change) Event { return LockedByFailures{Change: c} }},
		{func() error { return a.ResetPassword(setLink, hash("reset")) }, func(c Change) Event { return PasswordReset{Change: c, Link: setLink} }},
		{func() error { return a.ChangePassword(id(1), hash("new")) }, func(c Change) Event { return PasswordChanged{By: id(1), Change: c} }},
	}
	for i, step := range steps {
		before := a.copy()
		if err := step.change(); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		events := a.Events()
		if len(events) != i+1 {
			t.Fatalf("step %d: %d events", i, len(events))
		}
		if want := step.want(Change{Before: before, After: a.copy()}); !reflect.DeepEqual(events[i], want) {
			t.Errorf("step %d: event = %+v, want %+v", i, events[i], want)
		}
	}
}

func TestStartupChangesRecordNoEvent(t *testing.T) {
	a, _ := SignUp(id(1), mustEmail(t, "admin@example.com"), hash("h"))
	if err := a.AddAdminProfile(); err != nil {
		t.Fatal(err)
	}
	if err := a.Rehash(hash("new")); err != nil {
		t.Fatal(err)
	}
	if len(a.Events()) != 0 {
		t.Errorf("events = %+v", a.Events())
	}
}

func TestPasswordLinks(t *testing.T) {
	a, _ := SignUp(id(1), mustEmail(t, "a@example.com"), hash("h"))
	now := time.Unix(0, 0)
	link := func(account int64, purpose value.PasswordTokenPurpose) PasswordToken {
		t.Helper()
		l, err := NewPasswordToken(secret("s"), id(account), purpose, now)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	if _, err := a.OpenPasswordLink(link(1, value.PurposeSetNewPassword), secret("n"), now); !errors.Is(err, ErrWrongLinkPurpose) {
		t.Errorf("OpenPasswordLink of a set-password link: %v", err)
	}
	if _, err := a.OpenPasswordLink(link(2, value.PurposeResetPassword), secret("n"), now); !errors.Is(err, ErrNotThisAccount) {
		t.Errorf("OpenPasswordLink of another account's link: %v", err)
	}
	if err := a.ResetPassword(link(1, value.PurposeResetPassword), hash("new")); !errors.Is(err, ErrWrongLinkPurpose) {
		t.Errorf("ResetPassword with the emailed link: %v", err)
	}
	if err := a.ResetPassword(link(2, value.PurposeSetNewPassword), hash("new")); !errors.Is(err, ErrNotThisAccount) {
		t.Errorf("ResetPassword with another account's link: %v", err)
	}
	if len(a.Events()) != 0 {
		t.Fatalf("refused changes made events: %+v", a.Events())
	}

	if err := a.RequestPasswordReset(secret("r"), now); err != nil {
		t.Fatal(err)
	}
	reset := a.Events()[0].(PasswordResetLinkIssued).Link
	if reset.AccountID() != id(1) || reset.Purpose() != value.PurposeResetPassword || reset.ID() != secret("r") {
		t.Errorf("reset link = %+v", reset)
	}
	next, err := a.OpenPasswordLink(reset, secret("n"), now)
	if err != nil {
		t.Fatal(err)
	}
	if next.AccountID() != id(1) || next.Purpose() != value.PurposeSetNewPassword || next.ID() != secret("n") {
		t.Errorf("next link = %+v", next)
	}
	if got, want := a.Events()[1], (PasswordLinkOpened{Account: id(1), Used: reset, Next: next}); !reflect.DeepEqual(got, want) {
		t.Errorf("event = %+v, want %+v", got, want)
	}
}

func TestVerifyEmailMistakes(t *testing.T) {
	a, _ := SignUp(id(1), mustEmail(t, "a@example.com"), hash("h"))
	now := time.Unix(0, 0)
	reissue := value.RestoreSixDigitCode("654321")
	wrong := "000000"

	if _, err := a.VerifyEmail(id(1), &wrong, now, reissue); !errors.Is(err, ErrNoVerificationCode) {
		t.Errorf("without a code: %v", err)
	}
	if err := a.IssueVerificationCode(id(1), code("123456"), now); err != nil {
		t.Fatal(err)
	}
	var results []CheckResult
	for _, input := range []*string{nil, &wrong, &wrong, &wrong} {
		r, err := a.VerifyEmail(id(1), input, now, reissue)
		if err != nil {
			t.Fatal(err)
		}
		results = append(results, r)
	}
	if want := []CheckResult{CodeMissing, CodeMismatch, CodeMismatch, CodeReissue}; !slices.Equal(results, want) {
		t.Errorf("results = %v, want %v", results, want)
	}
	events := a.Events()[1:]
	if missing := events[0].(EmailVerificationFailed); missing.Code != nil || missing.Result != CodeMissing {
		t.Errorf("missing code: %+v", missing)
	}
	if last := events[3].(EmailVerificationFailed); last.Code.Code() != reissue || last.Code.FailedCount() != 0 {
		t.Errorf("reissue keeps %+v", last.Code)
	}
	if a.EmailVerified() {
		t.Error("verified after mistakes")
	}
}
