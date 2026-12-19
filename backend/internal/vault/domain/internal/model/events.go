package model

import "github.com/IT-TEPPEN/auth/internal/vault/domain/internal/value"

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

func (ItemCreated) itemEvent()    {}
func (SecretReplaced) itemEvent() {}
func (ItemChanged) itemEvent()    {}
func (ItemSuspended) itemEvent()  {}
func (ItemResumed) itemEvent()    {}
func (ItemDeleted) itemEvent()    {}
