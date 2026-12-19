// Package repository defines the vault context's repositories (implemented in vault/infra).
// It may import only value and model.
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/value"
)

type ItemRepository interface {
	// NextID makes an ID for a new item.
	NextID(ctx context.Context) (value.ItemID, error)
	// Create stores the item, seals its secret as its first version and writes the audit records of
	// its events, in one transaction. It returns
	// model.ErrDuplicateItemID or model.ErrDuplicateItemName.
	Create(ctx context.Context, item *model.Item) error
	// List returns every item, oldest first. It never opens the secrets.
	List(ctx context.Context) ([]*model.Item, error)
	// ListOf returns the items the groups own, oldest first. It never opens the secrets.
	ListOf(ctx context.Context, groups []value.GroupID) ([]*model.Item, error)
	// Find returns nil if the item does not exist. It never opens the secret.
	Find(ctx context.Context, id value.ItemID) (*model.Item, error)
	// OpenSecret opens a version of the item's secret, asking the master key each time (ADR-016 §3).
	// It returns model.ErrItemNotFound if the item or the version does not exist.
	OpenSecret(ctx context.Context, id value.ItemID, version int64) (value.SecretFields, error)
}
