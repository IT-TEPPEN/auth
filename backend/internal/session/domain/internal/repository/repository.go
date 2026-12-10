// Package repository defines the session repository (implemented in session/infra). It may import only value and model.
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

type Repository interface {
	Save(ctx context.Context, s model.RefreshSession) error
	// Exists reports whether the session exists and has not expired.
	Exists(ctx context.Context, id value.RefreshSessionID) (bool, error)
	// Delete reports whether the session existed.
	Delete(ctx context.Context, id value.RefreshSessionID) (bool, error)
	// DeleteByKey deletes the account's sessions with the key, whatever their audience, and
	// returns how many it deleted.
	DeleteByKey(ctx context.Context, account value.AccountID, key value.SessionKey) (int64, error)
	// DeleteAll deletes every session of the account, whatever its audience, and returns how many it deleted.
	DeleteAll(ctx context.Context, account value.AccountID) (int64, error)
}

type TemporaryTokenRepository interface {
	Save(ctx context.Context, t model.TemporaryToken) error
}

// SigningKeyRepository stores the public halves and schedules of standard-format keys. Private
// halves are kept by infra alone (app's SigningKeyPairs).
type SigningKeyRepository interface {
	// LoadKeyRing returns every key of purpose; an empty ring if there is none.
	LoadKeyRing(ctx context.Context, purpose value.KeyPurpose) (model.KeyRing, error)
	// SaveKeyRing adds the ring's new keys and stores the schedules and revocations of the others.
	SaveKeyRing(ctx context.Context, ring model.KeyRing) error
}
