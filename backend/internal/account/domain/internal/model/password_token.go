package model

import (
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

// PasswordToken is identified by its secret, which is sent in the email link.
// The repository stores only a hash of the secret.
type PasswordToken struct {
	secret    value.TokenSecret
	accountID value.ID
	purpose   value.PasswordTokenPurpose
	expiresAt time.Time
}

func NewPasswordToken(secret value.TokenSecret, accountID value.ID, purpose value.PasswordTokenPurpose, now time.Time) (PasswordToken, error) {
	if secret.IsZero() {
		return PasswordToken{}, value.ErrInvalidTokenSecret
	}
	if accountID.IsZero() {
		return PasswordToken{}, value.ErrInvalidID
	}
	if purpose.IsZero() {
		return PasswordToken{}, errors.New("パスワード設定用のトークンの用途がありません")
	}
	return PasswordToken{secret: secret, accountID: accountID, purpose: purpose, expiresAt: now.Add(purpose.Lifetime())}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestorePasswordToken(secret value.TokenSecret, accountID value.ID, purpose value.PasswordTokenPurpose, expiresAt time.Time) PasswordToken {
	return PasswordToken{secret: secret, accountID: accountID, purpose: purpose, expiresAt: expiresAt}
}

func (t PasswordToken) ID() value.TokenSecret { return t.secret }

func (t PasswordToken) AccountID() value.ID { return t.accountID }

func (t PasswordToken) Purpose() value.PasswordTokenPurpose { return t.purpose }

func (t PasswordToken) ExpiresAt() time.Time { return t.expiresAt }
