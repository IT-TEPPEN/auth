package model

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/systemuser/domain/internal/value"
)

// AccessKey lets another system sign in as its system user. It belongs to the SystemUser aggregate
// and is changed only through it. Only the hash of its value is kept.
type AccessKey struct {
	id          value.AccessKeyID
	name        value.AccessKeyName
	description value.Description
	hash        value.AccessKeyHash
	active      bool
	createdBy   value.AccountID
	createdAt   time.Time
	expiresAt   *time.Time
}

type AccessKeySnapshot struct {
	ID          value.AccessKeyID
	Name        value.AccessKeyName
	Description value.Description
	Hash        value.AccessKeyHash
	Active      bool
	CreatedBy   value.AccountID
	CreatedAt   time.Time
	ExpiresAt   *time.Time // nil: never expires
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAccessKey(s AccessKeySnapshot) *AccessKey {
	return &AccessKey{
		id: s.ID, name: s.Name, description: s.Description, hash: s.Hash, active: s.Active,
		createdBy: s.CreatedBy, createdAt: s.CreatedAt, expiresAt: s.ExpiresAt,
	}
}

func (k *AccessKey) ID() value.AccessKeyID { return k.id }

func (k *AccessKey) Name() value.AccessKeyName { return k.name }

func (k *AccessKey) Description() value.Description { return k.description }

func (k *AccessKey) Hash() value.AccessKeyHash { return k.hash }

func (k *AccessKey) IsActive() bool { return k.active }

func (k *AccessKey) CreatedBy() value.AccountID { return k.createdBy }

func (k *AccessKey) CreatedAt() time.Time { return k.createdAt }

// ExpiresAt returns nil if the key never expires.
func (k *AccessKey) ExpiresAt() *time.Time {
	if k.expiresAt == nil {
		return nil
	}
	t := *k.expiresAt
	return &t
}

// IsExpired: an expired key is gone. It is not listed, cannot be changed and does not sign in.
func (k *AccessKey) IsExpired(now time.Time) bool {
	return k.expiresAt != nil && !now.Before(*k.expiresAt)
}

func (k *AccessKey) usable(now time.Time) bool { return k.active && !k.IsExpired(now) }
