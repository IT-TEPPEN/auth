// Package model holds the item aggregate. It may import only value.
package model

import (
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/value"
)

var (
	ErrItemNotFound = errors.New("秘密の項目が見つかりません")
	// ErrDuplicateItemID: another item has the ID (the random IDs of two items met).
	ErrDuplicateItemID = errors.New("同じ ID の秘密の項目があります")
	// ErrDuplicateItemName: the group has another item of the name.
	ErrDuplicateItemName = errors.New("グループに同じ名前の秘密の項目があります")
	// ErrAlreadyExpired: the secret given has expired already.
	ErrAlreadyExpired = errors.New("期限の過ぎた秘密は預けられません")
	ErrMissingValues  = errors.New("秘密の項目の値がありません")
)

// Item is a secret, with what is needed to connect with it (ADR-016 §2), owned by a group
// (ADR-022). Its secret has versions: each one is sealed under its own data key (ADR-016 §3). The
// item never holds an opened secret; it holds the secret of a new version only until it is stored.
type Item struct {
	id         value.ItemID
	group      value.GroupID
	kind       value.ItemKind
	name       value.ItemName
	tags       []value.Tag
	usage      value.Usage
	attributes value.Attributes
	status     value.Status
	version    int64
	expiresAt  *time.Time
	createdAt  time.Time
	updatedAt  time.Time

	events []Event

	// toSeal is the secret of the current version, until the repository seals and stores it.
	toSeal value.SecretFields
}

// NewItem is an active item with its first version, registered by a person.
func NewItem(id value.ItemID, values value.ItemValues, by value.AccountID, now time.Time) (*Item, error) {
	switch {
	case id.IsZero():
		return nil, value.ErrInvalidItemID
	case by.IsZero():
		return nil, value.ErrInvalidAccountID
	case values.GroupID.IsZero() || values.Secrets.IsZero():
		return nil, ErrMissingValues
	case values.ExpiresAt != nil && !values.ExpiresAt.After(now):
		return nil, ErrAlreadyExpired
	}
	return &Item{
		id: id, group: values.GroupID, kind: values.Kind, name: values.Name, tags: slices.Clone(values.Tags),
		usage: values.Usage, attributes: values.Attributes, status: value.StatusActive,
		version: 1, expiresAt: cloneTime(values.ExpiresAt), createdAt: now, updatedAt: now,
		toSeal: values.Secrets,
		events: []Event{ItemCreated{By: by, Item: id, Group: values.GroupID, Kind: values.Kind, Name: values.Name, Usage: values.Usage}},
	}, nil
}

type ItemSnapshot struct {
	ID         value.ItemID
	GroupID    value.GroupID
	Kind       value.ItemKind
	Name       value.ItemName
	Tags       []value.Tag
	Usage      value.Usage
	Attributes value.Attributes
	Status     value.Status
	Version    int64
	ExpiresAt  *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreItem(s ItemSnapshot) *Item {
	return &Item{
		id: s.ID, group: s.GroupID, kind: s.Kind, name: s.Name, tags: slices.Clone(s.Tags), usage: s.Usage,
		attributes: s.Attributes, status: s.Status, version: s.Version, expiresAt: cloneTime(s.ExpiresAt),
		createdAt: s.CreatedAt, updatedAt: s.UpdatedAt,
	}
}

func (i *Item) ID() value.ItemID { return i.id }

func (i *Item) GroupID() value.GroupID { return i.group }

func (i *Item) Kind() value.ItemKind { return i.kind }

func (i *Item) Name() value.ItemName { return i.name }

func (i *Item) Tags() []value.Tag { return slices.Clone(i.tags) }

func (i *Item) Usage() value.Usage { return i.usage }

func (i *Item) Attributes() value.Attributes { return i.attributes }

func (i *Item) Status() value.Status { return i.status }

// Version is the current version of the secret.
func (i *Item) Version() int64 { return i.version }

// ExpiresAt is when the current version stops working, or nil.
func (i *Item) ExpiresAt() *time.Time { return cloneTime(i.expiresAt) }

func (i *Item) CreatedAt() time.Time { return i.createdAt }

func (i *Item) UpdatedAt() time.Time { return i.updatedAt }

// SecretToSeal is the secret of the current version if it is not stored yet: only the repository
// asks, to seal it.
func (i *Item) SecretToSeal() (value.SecretFields, bool) { return i.toSeal, !i.toSeal.IsZero() }

// Events are the changes made since the item was created or restored.
func (i *Item) Events() []Event { return slices.Clone(i.events) }

func cloneTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	c := *t
	return &c
}
