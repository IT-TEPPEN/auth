package value

import (
	"errors"
	"time"
)

var ErrInvalidPasswordTokenPurpose = errors.New("パスワード設定用のトークンの用途が正しくありません")

// Only the Purpose... values are valid.
type PasswordTokenPurpose struct{ value string }

// Stored values match the Python version.
var (
	// PurposeNewUser: first password of a user created by an admin (link in the email).
	PurposeNewUser = PasswordTokenPurpose{value: "new_user"}
	// PurposeResetPassword: password reset (link in the email).
	PurposeResetPassword = PasswordTokenPurpose{value: "reset_password"}
	// PurposeSetNewPassword: issued after the link code is checked, to set the new password.
	PurposeSetNewPassword = PasswordTokenPurpose{value: "reset_password_update_new_password"}
)

func ParsePasswordTokenPurpose(s string) (PasswordTokenPurpose, error) {
	for _, p := range []PasswordTokenPurpose{PurposeNewUser, PurposeResetPassword, PurposeSetNewPassword} {
		if p.value == s {
			return p, nil
		}
	}
	return PasswordTokenPurpose{}, ErrInvalidPasswordTokenPurpose
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestorePasswordTokenPurpose(s string) PasswordTokenPurpose {
	return PasswordTokenPurpose{value: s}
}

// LinkPurposes are the purposes accepted as a link code from an email.
func LinkPurposes() []PasswordTokenPurpose {
	return []PasswordTokenPurpose{PurposeResetPassword, PurposeNewUser}
}

func (p PasswordTokenPurpose) String() string { return p.value }

func (p PasswordTokenPurpose) IsZero() bool { return p.value == "" }

func (p PasswordTokenPurpose) Lifetime() time.Duration {
	if p == PurposeNewUser {
		return 7 * 24 * time.Hour
	}
	return 10 * time.Minute
}

// LifetimeText is the lifetime written in the email body.
func (p PasswordTokenPurpose) LifetimeText() string {
	if p == PurposeNewUser {
		return "7日間"
	}
	return "10分"
}

// Only the Failure... values are valid. A successful attempt has the zero value.
type FailureReason struct{ value string }

// Recorded values match the Python version.
var (
	FailureEmailNotFound     = FailureReason{value: "email not found"}
	FailurePasswordIncorrect = FailureReason{value: "incorrect password"}
	FailureLocked            = FailureReason{value: "account locked"}
	// FailureDeactivated is not in the Python version, which cannot deactivate accounts (ADR-013).
	FailureDeactivated = FailureReason{value: "account deactivated"}
)

func (r FailureReason) String() string { return r.value }

func (r FailureReason) IsZero() bool { return r.value == "" }
