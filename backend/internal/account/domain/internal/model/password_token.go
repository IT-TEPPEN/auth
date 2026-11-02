package model

import (
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

// PasswordToken does not hold its secret; the repository looks it up by the secret.
type PasswordToken struct {
	accountID value.ID
	purpose   value.PasswordTokenPurpose
	expiresAt time.Time
}

func NewPasswordToken(id value.ID, purpose value.PasswordTokenPurpose, now time.Time) (PasswordToken, error) {
	if id.IsZero() {
		return PasswordToken{}, value.ErrInvalidID
	}
	if purpose.IsZero() {
		return PasswordToken{}, errors.New("パスワード設定用のトークンの用途がありません")
	}
	return PasswordToken{accountID: id, purpose: purpose, expiresAt: now.Add(purpose.Lifetime())}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestorePasswordToken(id value.ID, purpose value.PasswordTokenPurpose, expiresAt time.Time) PasswordToken {
	return PasswordToken{accountID: id, purpose: purpose, expiresAt: expiresAt}
}

func (t PasswordToken) AccountID() value.ID { return t.accountID }

func (t PasswordToken) Purpose() value.PasswordTokenPurpose { return t.purpose }

func (t PasswordToken) ExpiresAt() time.Time { return t.expiresAt }
