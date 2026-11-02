package model

import (
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

// PasswordToken は、パスワード設定用のトークン。値（秘密）は持たず、リポジトリが値で探す。
type PasswordToken struct {
	accountID value.ID
	purpose   value.PasswordTokenPurpose
	expiresAt time.Time
}

// NewPasswordToken はトークンを作る。
func NewPasswordToken(id value.ID, purpose value.PasswordTokenPurpose, now time.Time) (PasswordToken, error) {
	if id.IsZero() {
		return PasswordToken{}, value.ErrInvalidID
	}
	if purpose.IsZero() {
		return PasswordToken{}, errors.New("パスワード設定用のトークンの用途がありません")
	}
	return PasswordToken{accountID: id, purpose: purpose, expiresAt: now.Add(purpose.Lifetime())}, nil
}

// RestorePasswordToken は、保存済みの値から作り直す。呼んでよいのは、このコンテキストの domain と infra だけ。
func RestorePasswordToken(id value.ID, purpose value.PasswordTokenPurpose, expiresAt time.Time) PasswordToken {
	return PasswordToken{accountID: id, purpose: purpose, expiresAt: expiresAt}
}

// AccountID はアカウントの ID。
func (t PasswordToken) AccountID() value.ID { return t.accountID }

// Purpose は用途。
func (t PasswordToken) Purpose() value.PasswordTokenPurpose { return t.purpose }

// ExpiresAt は期限。
func (t PasswordToken) ExpiresAt() time.Time { return t.expiresAt }
