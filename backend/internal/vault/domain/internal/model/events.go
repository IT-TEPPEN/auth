package model

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/value"
)

// Event is a change to an item. It never carries the secret.
type Event interface{ itemEvent() }

// ItemCreated: a person registered an item in a group.
type ItemCreated struct {
	By    value.AccountID
	Item  value.ItemID
	Group value.GroupID
	Kind  value.ItemKind
	Name  value.ItemName
	Usage value.Usage
}

// SecretReplaced: a person put a new version of the secret in the item. Only the previous version is
// kept.
type SecretReplaced struct {
	By      value.AccountID
	Item    value.ItemID
	Version int64
}

// SecretRotated: a person had the secret replaced downstream (its address) and in the item.
type SecretRotated struct {
	By         value.AccountID
	Item       value.ItemID
	Version    int64
	Downstream string
}

// ItemChanged: a person changed how the item is used.
type ItemChanged struct {
	By                      value.AccountID
	Item                    value.ItemID
	UsageBefore, UsageAfter value.Usage
}

// ItemSuspended and ItemResumed: a person stopped every use of the item, or allowed it again.
type ItemSuspended struct {
	By   value.AccountID
	Item value.ItemID
}

type ItemResumed struct {
	By   value.AccountID
	Item value.ItemID
}

// ItemDeleted: a person deleted the item and every version of its secret.
type ItemDeleted struct {
	By    value.AccountID
	Item  value.ItemID
	Group value.GroupID
	Name  value.ItemName
}

// ItemShared: a manager let another group use the item, until ExpiresAt if not nil.
type ItemShared struct {
	By        value.AccountID
	Item      value.ItemID
	Group     value.GroupID
	ExpiresAt *time.Time
}

// ItemUnshared: a manager of either group removed the share.
type ItemUnshared struct {
	By    value.AccountID
	Item  value.ItemID
	Group value.GroupID
}

func (ItemCreated) itemEvent()    {}
func (SecretReplaced) itemEvent() {}
func (SecretRotated) itemEvent()  {}
func (ItemChanged) itemEvent()    {}
func (ItemSuspended) itemEvent()  {}
func (ItemResumed) itemEvent()    {}
func (ItemDeleted) itemEvent()    {}
func (ItemShared) itemEvent()     {}
func (ItemUnshared) itemEvent()   {}
