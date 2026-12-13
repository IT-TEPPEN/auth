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
}

func TestEntitiesRejectZeroValues(t *testing.T) {
	email := mustEmail(t, "a@example.com")
	if _, err := SignUp(id(1), email, value.PasswordHash{}); !errors.Is(err, value.ErrInvalidPasswordHash) {
		t.Errorf("SignUp: err = %v", err)
	}
	if _, err := CreateByAdmin(id(1), id(9), email, value.PasswordHash{}, value.AdminProfile(), secret("s"), time.Now()); !errors.Is(err, value.ErrInvalidPasswordHash) {
		t.Errorf("CreateByAdmin: err = %v", err)
	}
	if _, err := NewPasswordToken(value.TokenSecret{}, value.PurposeNewUser, time.Now()); !errors.Is(err, value.ErrInvalidTokenSecret) {
		t.Errorf("NewPasswordToken: err = %v", err)
	}
	if _, err := NewPasswordToken(secret("s"), value.PasswordTokenPurpose{}, time.Now()); err == nil {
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
	a, _ := CreateByAdmin(id(7), id(9), mustEmail(t, "a@example.com"), hash("h"), p, secret("first"), time.Unix(0, 0))
	a.Lock(time.Unix(100, 0))

	if got := RestoreAccount(a.Snapshot()).Snapshot(); !reflect.DeepEqual(got, a.Snapshot()) {
		t.Errorf("got %+v, want %+v", got, a.Snapshot())
	}
}

func TestChangePasswordUnlocks(t *testing.T) {
	a, _ := SignUp(id(1), mustEmail(t, "a@example.com"), hash("old"))
	a.Lock(time.Now())
	if !a.Locked() {
		t.Fatal("ロックしたのにサインインできます")
	}

	if err := a.ChangePassword(id(1), hash("new")); err != nil {
		t.Fatal(err)
	}

	if a.Locked() || a.PasswordHash() != hash("new") {
		t.Errorf("account = %+v", a.Snapshot())
	}
}

func TestRehashKeepsLock(t *testing.T) {
	a, _ := SignUp(id(1), mustEmail(t, "a@example.com"), hash("old"))
	a.Lock(time.Now())
	if err := a.Rehash(hash("new")); err != nil {
		t.Fatal(err)
	}
	if !a.Locked() {
		t.Error("保存し直しでロックが解除されました")
	}
}

func TestPasswordTokenLifetime(t *testing.T) {
	now := time.Now()
	newUser, _ := NewPasswordToken(secret("a"), value.PurposeNewUser, now)
	reset, _ := NewPasswordToken(secret("b"), value.PurposeResetPassword, now)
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
	a.events = nil // the sign-up
	if !a.IsActive() || a.Status() != value.StatusActive || a.DeactivatedAt() != nil {
		t.Fatalf("新しいアカウントが有効ではありません: %+v", a.Snapshot())
	}

	now := time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)
	before := a.copy()
	a.Deactivate(id(9), now, 2, []string{"s1"})
	if a.IsActive() || a.Status() != value.StatusDeactivated || !a.DeactivatedAt().Equal(now) {
		t.Fatalf("無効になっていません: %+v", a.Snapshot())
	}
	want := []Event{Deactivated{By: id(9), Change: Change{Before: before, After: a.copy()}, RevokedSessions: 2, StoppedSystemUsers: []string{"s1"}}}
	if !reflect.DeepEqual(a.Events(), want) {
		t.Errorf("events = %+v", a.Events())
	}
	a.Deactivate(id(9), now.Add(time.Hour), 0, nil)
	if !a.DeactivatedAt().Equal(now) || len(a.Events()) != 1 {
		t.Error("無効なアカウントをもう一度無効にすると、変わります")
	}
	// The lock is separate: a deactivated account is not locked.
	if a.Locked() {
		t.Error("無効にするとロックもかかります")
	}

	restored := RestoreAccount(a.Snapshot())
	if restored.IsActive() || !restored.DeactivatedAt().Equal(now) {
		t.Errorf("復元で無効の状態が失われます: %+v", restored.Snapshot())
	}

	before = a.copy()
	a.Reactivate(id(9))
	if !a.IsActive() || a.DeactivatedAt() != nil {
		t.Fatalf("有効に戻りません: %+v", a.Snapshot())
	}
	if got, want := a.Events()[1], (Reactivated{By: id(9), Change: Change{Before: before, After: a.copy()}}); !reflect.DeepEqual(got, want) {
		t.Errorf("event = %+v", got)
	}
	a.Reactivate(id(9))
	if len(a.Events()) != 2 {
		t.Error("有効なアカウントを有効に戻すと、記録が残ります")
	}
}

func TestDeactivateKeepsAdminAndProfile(t *testing.T) {
	a, err := NewAdmin(id(1), mustEmail(t, "a@example.com"), hash("h"))
	if err != nil {
		t.Fatal(err)
	}
	a.Deactivate(id(9), time.Now(), 0, nil)
	a.Reactivate(id(9))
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
	if err := a.IssueVerificationCode(id(1), code("123456"), now); err != nil {
		t.Fatal(err)
	}
	if err := a.RequestPasswordReset(secret("reset"), now); err != nil {
		t.Fatal(err)
	}
	a.events = nil
	if err := a.Delete(id(9), now, value.PasswordHash{}, 0, nil); !errors.Is(err, value.ErrInvalidPasswordHash) {
		t.Errorf("使えないパスワードがありません: %v", err)
	}
	before := a.copy()
	if err := a.Delete(id(9), now, hash("unusable"), 3, []string{"s1"}); err != nil {
		t.Fatal(err)
	}
	if a.IsActive() || !a.IsDeleted() || a.Status() != value.StatusDeleted || !a.DeletedAt().Equal(now) {
		t.Errorf("削除されていません: %+v", a.Snapshot())
	}
	if a.IsAdmin() || a.PasswordHash() != hash("unusable") || a.Profile() == nil || a.Email().String() != "a@example.com" {
		t.Errorf("削除で変わるのは、パスワードと管理者の権限だけです: %+v", a.Snapshot())
	}
	if a.verificationCode != nil || len(a.passwordLinks) != 0 {
		t.Errorf("削除してもコードかリンクが残ります: %+v", a.Snapshot())
	}
	want := []Event{Deleted{By: id(9), Change: Change{Before: before, After: a.copy()}, RevokedSessions: 3, DeletedSystemUsers: []string{"s1"}}}
	if !reflect.DeepEqual(a.Events(), want) {
		t.Errorf("events = %+v", a.Events())
	}
	if err := a.Delete(id(9), now.Add(time.Hour), hash("other"), 0, nil); err != nil || !a.DeletedAt().Equal(now) || len(a.Events()) != 1 {
		t.Error("二度目の削除で変わりました")
	}
	a.Reactivate(id(9))
	a.Deactivate(id(9), now, 0, nil)
	if a.Status() != value.StatusDeleted || len(a.Events()) != 1 {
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
	a.events = nil // the sign-up
	org := value.RestoreOrganizationID(5)
	admin := id(9)
	verified, reissue := "123456", value.RestoreSixDigitCode("654321")
	now := time.Unix(0, 0)
	if err := a.RequestPasswordReset(secret("reset"), now); err != nil {
		t.Fatal(err)
	}
	if err := a.OpenPasswordLink(secret("reset"), secret("set"), now); err != nil {
		t.Fatal(err)
	}
	setLink, _ := a.PasswordLink(secret("set"), now, value.PurposeSetNewPassword)
	a.events = nil

	steps := []struct {
		change func() error
		want   func(Change) Event
	}{
		{func() error { return a.RegisterProfile(id(1), p) }, func(c Change) Event { return ProfileRegistered{By: id(1), Change: c} }},
		{func() error { return a.UpdateProfile(id(1), p) }, func(c Change) Event { return ProfileUpdated{By: id(1), Change: c} }},
		{func() error { return a.SetAdmin(admin, true) }, func(c Change) Event { return AdminSet{By: admin, Change: c} }},
		{func() error { return a.AssignOrganization(admin, org) }, func(c Change) Event { return OrganizationAssigned{By: admin, Change: c} }},
		{func() error { return a.UnassignOrganization(admin) }, func(c Change) Event { return OrganizationUnassigned{By: admin, Change: c} }},
		{func() error { return a.IssueVerificationCode(id(1), code(verified), time.Unix(0, 0)) }, func(Change) Event {
			return VerificationCodeReplaced{By: id(1), Account: id(1), Code: *a.verificationCode}
		}},
		{func() error { _, err := a.VerifyEmail(id(1), &verified, time.Unix(0, 0), reissue); return err }, func(c Change) Event { return EmailVerified{By: id(1), Change: c} }},
		{func() error { a.Lock(time.Unix(100, 0)); return nil }, func(c Change) Event { return LockedByFailures{Change: c} }},
		{func() error { return a.ResetPassword(secret("set"), hash("reset"), now) }, func(c Change) Event { return PasswordReset{Change: c, Link: setLink} }},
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
	a.events = nil // the sign-up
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
	a.events = nil // the sign-up
	now := time.Unix(0, 0)
	if err := a.RequestPasswordReset(secret("reset"), now); err != nil {
		t.Fatal(err)
	}
	reset, ok := a.PasswordLink(secret("reset"), now, value.LinkPurposes()...)
	if !ok || reset.Purpose() != value.PurposeResetPassword || reset.ID() != secret("reset").Digest() {
		t.Fatalf("reset link = %+v, %v", reset, ok)
	}
	if err := a.ResetPassword(secret("reset"), hash("new"), now); !errors.Is(err, ErrPasswordTokenNotFound) {
		t.Errorf("ResetPassword with the emailed link: %v", err)
	}
	if err := a.OpenPasswordLink(secret("unknown"), secret("set"), now); !errors.Is(err, ErrPasswordTokenNotFound) {
		t.Errorf("OpenPasswordLink with an unknown secret: %v", err)
	}
	if err := a.OpenPasswordLink(secret("reset"), secret("set"), reset.ExpiresAt()); !errors.Is(err, ErrPasswordTokenNotFound) {
		t.Errorf("OpenPasswordLink of an expired link: %v", err)
	}

	if err := a.OpenPasswordLink(secret("reset"), secret("set"), now); err != nil {
		t.Fatal(err)
	}
	next, ok := a.PasswordLink(secret("set"), now, value.PurposeSetNewPassword)
	if !ok {
		t.Fatal("no set-password link")
	}
	if err := a.OpenPasswordLink(secret("reset"), secret("again"), now); !errors.Is(err, ErrPasswordTokenNotFound) {
		t.Errorf("the emailed link works twice: %v", err)
	}
	if err := a.OpenPasswordLink(secret("set"), secret("again"), now); !errors.Is(err, ErrPasswordTokenNotFound) {
		t.Errorf("OpenPasswordLink of a set-password link: %v", err)
	}
	if err := a.ResetPassword(secret("set"), hash("new"), now); err != nil {
		t.Fatal(err)
	}
	if err := a.ResetPassword(secret("set"), hash("newer"), now); !errors.Is(err, ErrPasswordTokenNotFound) {
		t.Errorf("the set-password link works twice: %v", err)
	}
	want := []Event{
		PasswordResetLinkIssued{Account: id(1), Link: reset},
		PasswordLinkOpened{Account: id(1), Used: reset, Next: next},
	}
	if got := a.Events()[:2]; !reflect.DeepEqual(got, want) {
		t.Errorf("events = %+v, want %+v", got, want)
	}
	if e, ok := a.Events()[2].(PasswordReset); !ok || e.Link != next || len(e.Before.passwordLinks) != 1 || len(e.After.passwordLinks) != 0 {
		t.Errorf("reset event = %+v", a.Events()[2])
	}
}

func TestLinksOfDeactivatedAccounts(t *testing.T) {
	a, _ := SignUp(id(1), mustEmail(t, "a@example.com"), hash("h"))
	now := time.Unix(0, 0)
	if err := a.RequestPasswordReset(secret("reset"), now); err != nil {
		t.Fatal(err)
	}
	a.Deactivate(id(9), now, 0, nil)
	if err := a.RequestPasswordReset(secret("again"), now); !errors.Is(err, ErrDeactivated) {
		t.Errorf("RequestPasswordReset: %v", err)
	}
	if err := a.OpenPasswordLink(secret("reset"), secret("set"), now); !errors.Is(err, ErrPasswordTokenNotFound) {
		t.Errorf("OpenPasswordLink: %v", err)
	}
}

func TestVerifyEmailMistakes(t *testing.T) {
	a, _ := SignUp(id(1), mustEmail(t, "a@example.com"), hash("h"))
	a.events = nil // the sign-up
	now := time.Unix(0, 0)
	reissue := value.RestoreSixDigitCode("654321")
	wrong := "000000"

	if _, err := a.VerifyEmail(id(1), &wrong, now, reissue); !errors.Is(err, ErrNoVerificationCode) {
		t.Errorf("without a code: %v", err)
	}
	if err := a.IssueVerificationCode(id(1), code("123456"), now); err != nil {
		t.Fatal(err)
	}
	var results []value.CheckResult
	for _, input := range []*string{nil, &wrong, &wrong, &wrong} {
		r, err := a.VerifyEmail(id(1), input, now, reissue)
		if err != nil {
			t.Fatal(err)
		}
		results = append(results, r)
	}
	if want := []value.CheckResult{value.CodeMissing, value.CodeMismatch, value.CodeMismatch, value.CodeReissue}; !slices.Equal(results, want) {
		t.Errorf("results = %v, want %v", results, want)
	}
	events := a.Events()[1:]
	if missing := events[0].(EmailVerificationFailed); missing.Code != nil || missing.Result != value.CodeMissing {
		t.Errorf("missing code: %+v", missing)
	}
	if last := events[3].(EmailVerificationFailed); last.Code.Code() != reissue || last.Code.FailedCount() != 0 {
		t.Errorf("reissue keeps %+v", last.Code)
	}
	if a.EmailVerified() {
		t.Error("verified after mistakes")
	}
}

func TestCreationRecordsEvents(t *testing.T) {
	a, err := SignUp(id(1), mustEmail(t, "a@example.com"), hash("h"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []Event{SignedUp{After: a.copy()}}; !reflect.DeepEqual(a.Events(), want) {
		t.Errorf("sign-up events = %+v", a.Events())
	}

	now := time.Unix(0, 0)
	b, err := CreateByAdmin(id(2), id(9), mustEmail(t, "b@example.com"), hash("h"), value.AdminProfile(), secret("first"), now)
	if err != nil {
		t.Fatal(err)
	}
	link, ok := b.PasswordLink(secret("first"), now, value.LinkPurposes()...)
	if !ok || link.Purpose() != value.PurposeNewUser {
		t.Fatalf("first link = %+v, %v", link, ok)
	}
	if want := []Event{CreatedByAdmin{By: id(9), After: b.copy(), Link: link}}; !reflect.DeepEqual(b.Events(), want) {
		t.Errorf("events = %+v", b.Events())
	}
	if !b.EmailVerified() {
		t.Error("an account an admin created needs no email verification")
	}

	admin, err := NewAdmin(id(3), mustEmail(t, "admin@example.com"), hash("h"))
	if err != nil {
		t.Fatal(err)
	}
	if len(admin.Events()) != 0 || len(admin.passwordLinks) != 0 {
		t.Errorf("the startup admin: events %+v, links %+v", admin.Events(), admin.passwordLinks)
	}
}

func TestSignIn(t *testing.T) {
	refusal := func(err error) value.FailureReason {
		var r SignInRefused
		if !errors.As(err, &r) {
			t.Fatalf("err = %v", err)
		}
		return r.Reason
	}
	a, _ := SignUp(id(1), mustEmail(t, "a@example.com"), hash("h"))
	a.events = nil
	if got := refusal(a.SignIn(false)); got != value.FailurePasswordIncorrect {
		t.Errorf("wrong password: %v", got)
	}
	a.Lock(time.Unix(0, 0))
	if got := refusal(a.SignIn(true)); got != value.FailureLocked {
		t.Errorf("locked: %v", got)
	}
	a.Deactivate(id(9), time.Unix(0, 0), 0, nil)
	if got := refusal(a.SignIn(true)); got != value.FailureDeactivated {
		t.Errorf("deactivated and locked: %v", got)
	}

	b, _ := SignUp(id(2), mustEmail(t, "b@example.com"), hash("h"))
	b.events = nil
	if err := b.SignIn(true); err != nil {
		t.Fatal(err)
	}
	if want := []Event{SignedIn{Account: id(2)}}; !reflect.DeepEqual(b.Events(), want) {
		t.Errorf("events = %+v", b.Events())
	}
}
