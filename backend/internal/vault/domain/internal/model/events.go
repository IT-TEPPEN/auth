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

func (ItemCreated) itemEvent() {}
