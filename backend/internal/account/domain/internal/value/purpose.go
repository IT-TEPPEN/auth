package value

import (
	"errors"
	"time"
)

// ErrInvalidPasswordTokenPurpose は、決まっていない用途。
var ErrInvalidPasswordTokenPurpose = errors.New("パスワード設定用のトークンの用途が正しくありません")

// PasswordTokenPurpose は、パスワード設定用のトークンの用途。決まった値（Purpose...）だけを使う。
type PasswordTokenPurpose struct{ value string }

// パスワード設定用のトークンの用途（保存する値は Python 版と同じ）
var (
	// PurposeNewUser は、管理者が作ったユーザーの、最初のパスワード設定用（メールのリンク）。
	PurposeNewUser = PasswordTokenPurpose{value: "new_user"}
	// PurposeResetPassword は、パスワード再設定用（メールのリンク）。
	PurposeResetPassword = PasswordTokenPurpose{value: "reset_password"}
	// PurposeSetNewPassword は、リンクのコードを確かめた後に、新しいパスワードを設定するためのもの。
	PurposeSetNewPassword = PasswordTokenPurpose{value: "reset_password_update_new_password"}
)

// ParsePasswordTokenPurpose は、保存されている値から用途を読む。決まっていない値はエラー。
func ParsePasswordTokenPurpose(s string) (PasswordTokenPurpose, error) {
	for _, p := range []PasswordTokenPurpose{PurposeNewUser, PurposeResetPassword, PurposeSetNewPassword} {
		if p.value == s {
			return p, nil
		}
	}
	return PasswordTokenPurpose{}, ErrInvalidPasswordTokenPurpose
}

// LinkPurposes は、メールのリンクのコードとして受け付ける用途。
func LinkPurposes() []PasswordTokenPurpose {
	return []PasswordTokenPurpose{PurposeResetPassword, PurposeNewUser}
}

// String は保存する値を返す。
func (p PasswordTokenPurpose) String() string { return p.value }

// IsZero は、ゼロ値（用途が決まっていない）か。
func (p PasswordTokenPurpose) IsZero() bool { return p.value == "" }

// Lifetime は用途ごとの有効期間。
func (p PasswordTokenPurpose) Lifetime() time.Duration {
	if p == PurposeNewUser {
		return 7 * 24 * time.Hour
	}
	return 10 * time.Minute
}

// LifetimeText は、メール本文に書く有効期間。
func (p PasswordTokenPurpose) LifetimeText() string {
	if p == PurposeNewUser {
		return "7日間"
	}
	return "10分"
}

// FailureReason は、サインインに失敗した理由。決まった値（Failure...）だけを使う。成功した試行ではゼロ値。
type FailureReason struct{ value string }

// サインインの失敗の理由（記録する値は Python 版と同じ）
var (
	FailureEmailNotFound     = FailureReason{value: "email not found"}
	FailurePasswordIncorrect = FailureReason{value: "incorrect password"}
	FailureLocked            = FailureReason{value: "account locked"}
)

// String は記録する値を返す（ゼロ値なら空）。
func (r FailureReason) String() string { return r.value }

// IsZero は、ゼロ値（理由がない）か。
func (r FailureReason) IsZero() bool { return r.value == "" }
