package model

import (
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

// PasswordToken is a link of the account that holds it, identified by the digest of the secret
// sent in the email.
type PasswordToken struct {
	digest    value.TokenDigest
	purpose   value.PasswordTokenPurpose
	expiresAt time.Time
}

func NewPasswordToken(secret value.TokenSecret, purpose value.PasswordTokenPurpose, now time.Time) (PasswordToken, error) {
	if secret.IsZero() {
		return PasswordToken{}, value.ErrInvalidTokenSecret
	}
	if purpose.IsZero() {
		return PasswordToken{}, errors.New("パスワード設定用のトークンの用途がありません")
	}
	return PasswordToken{digest: secret.Digest(), purpose: purpose, expiresAt: now.Add(purpose.Lifetime())}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestorePasswordToken(digest value.TokenDigest, purpose value.PasswordTokenPurpose, expiresAt time.Time) PasswordToken {
	return PasswordToken{digest: digest, purpose: purpose, expiresAt: expiresAt}
}

func (t PasswordToken) ID() value.TokenDigest { return t.digest }

func (t PasswordToken) Purpose() value.PasswordTokenPurpose { return t.purpose }

func (t PasswordToken) ExpiresAt() time.Time { return t.expiresAt }

func (t PasswordToken) works(secret value.TokenSecret, now time.Time, purposes []value.PasswordTokenPurpose) bool {
	return t.digest == secret.Digest() && now.Before(t.expiresAt) && slices.Contains(purposes, t.purpose)
}
