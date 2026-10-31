package model

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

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
	accountID value.ID
	purpose   PasswordTokenPurpose
	expiresAt time.Time
}

// NewPasswordToken はトークンを作る。
func NewPasswordToken(id value.ID, purpose PasswordTokenPurpose, now time.Time) (PasswordToken, error) {
	if id.IsZero() {
		return PasswordToken{}, value.ErrInvalidID
	}
	return PasswordToken{accountID: id, purpose: purpose, expiresAt: now.Add(purpose.Lifetime())}, nil
}

// RestorePasswordToken は、保存済みの値から作り直す。呼んでよいのは、このコンテキストの domain と infra だけ。
func RestorePasswordToken(id value.ID, purpose PasswordTokenPurpose, expiresAt time.Time) PasswordToken {
	return PasswordToken{accountID: id, purpose: purpose, expiresAt: expiresAt}
}

// AccountID はアカウントの ID。
func (t PasswordToken) AccountID() value.ID { return t.accountID }

// Purpose は用途。
func (t PasswordToken) Purpose() PasswordTokenPurpose { return t.purpose }

// ExpiresAt は期限。
func (t PasswordToken) ExpiresAt() time.Time { return t.expiresAt }
