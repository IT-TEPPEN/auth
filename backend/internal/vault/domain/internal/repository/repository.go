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
	// ListOwnedOrSharedWith returns the items the groups own or are shared with (expired shares too), oldest
	// first. It never opens the secrets.
	ListOwnedOrSharedWith(ctx context.Context, groups []value.GroupID) ([]*model.Item, error)
	// Update reads the item, applies change (before the transaction, unlike others) and stores the result with the audit records of its
	// events: a new version of the secret is sealed, and only the version before it is kept; a
	// deleted item goes with every version and its shares. It returns model.ErrItemNotFound, or
	// model.ErrItemChanged if another request changed the item meanwhile. Nothing is stored if change
	// fails or makes no event.
	Update(ctx context.Context, id value.ItemID, change func(context.Context, *model.Item) error) error
	// PrepareSecret stores the secret as the version after the item's current one, which stays current:
	// OpenSecret opens it, and the next new version takes its place. A secret prepared before is kept
	// instead of this one, as downstream may take it already. It returns model.ErrItemNotFound, or
	// model.ErrItemChanged if the item has another current version.
	PrepareSecret(ctx context.Context, item *model.Item, secret value.SecretFields) error
	// Find returns nil if the item does not exist. It never opens the secret.
	Find(ctx context.Context, id value.ItemID) (*model.Item, error)
	// OpenSecret opens a version of the item's secret, asking the master key each time (ADR-016 §3).
	// It returns model.ErrItemNotFound if the item or the version does not exist.
	OpenSecret(ctx context.Context, id value.ItemID, version int64) (value.SecretFields, error)
}
