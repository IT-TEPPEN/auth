package account

import "time"

// PasswordTokenPurpose は、パスワード設定用のトークンの用途。
type PasswordTokenPurpose string

const (
	// PurposeNewUser は、管理者が作ったユーザーの、最初のパスワード設定用（メールのリンク）。
	PurposeNewUser PasswordTokenPurpose = "new_user"
	// PurposeResetPassword は、パスワード再設定用（メールのリンク）。
	PurposeResetPassword PasswordTokenPurpose = "reset_password"
	// PurposeSetNewPassword は、リンクのコードを確かめた後に、新しいパスワードを設定するためのもの。
	PurposeSetNewPassword PasswordTokenPurpose = "reset_password_update_new_password"
)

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

// LinkPurposes は、メールのリンクのコードとして受け付ける用途。
var LinkPurposes = []PasswordTokenPurpose{PurposeResetPassword, PurposeNewUser}

// PasswordToken は、パスワード設定用のトークン。値（秘密）は持たず、リポジトリが値で探す。
type PasswordToken struct {
	AccountID ID
	Purpose   PasswordTokenPurpose
	ExpiresAt time.Time
}

// NewPasswordToken はトークンを作る。
func NewPasswordToken(id ID, purpose PasswordTokenPurpose, now time.Time) PasswordToken {
	return PasswordToken{AccountID: id, Purpose: purpose, ExpiresAt: now.Add(purpose.Lifetime())}
}
