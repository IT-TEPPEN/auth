package model

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

// TemporaryTokenLifetime matches the Python version.
const TemporaryTokenLifetime = 5 * time.Minute

// TemporaryToken is a short-lived token issued to a system user for its access key.
// Its ID is the hash of its value, which is all that is stored.
type TemporaryToken struct {
	hash       value.TemporaryTokenHash
	systemUser value.SystemUserID
	createdAt  time.Time
	expiresAt  time.Time
}

func NewTemporaryToken(secret value.TemporaryTokenSecret, systemUser value.SystemUserID, now time.Time) (TemporaryToken, error) {
	if secret.IsZero() {
		return TemporaryToken{}, value.ErrInvalidTemporaryTokenSecret
	}
	if systemUser.IsZero() {
		return TemporaryToken{}, value.ErrInvalidSystemUserID
	}
	return TemporaryToken{hash: secret.Hash(), systemUser: systemUser, createdAt: now, expiresAt: now.Add(TemporaryTokenLifetime)}, nil
}

func (t TemporaryToken) ID() value.TemporaryTokenHash { return t.hash }

func (t TemporaryToken) SystemUser() value.SystemUserID { return t.systemUser }

func (t TemporaryToken) CreatedAt() time.Time { return t.createdAt }

func (t TemporaryToken) ExpiresAt() time.Time { return t.expiresAt }
