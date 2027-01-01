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
	// ErrItemChanged: another request changed the item after it was read.
	ErrItemChanged = errors.New("秘密の項目がほかの操作で先に変わりました")
	// ErrShareWithOwner: an item is not shared with the group that owns it.
	ErrShareWithOwner = errors.New("持ち主のグループには共有できません")
	ErrShareNotFound  = errors.New("このグループには共有されていません")
	// ErrNotRotatable: secrets of the item's kind are replaced only by hand.
	ErrNotRotatable = errors.New("この種類の秘密は、認証アプリからは入れ替えられません")
	// ErrItemSuspended: a suspended item is not used, not even to rotate it.
	ErrItemSuspended = errors.New("秘密の項目は停止中です")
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
	// secretSince is when the current version was put in.
	secretSince      time.Time
	rotationInterval value.RotationInterval
	rotationFailedAt *time.Time
	createdAt        time.Time
	updatedAt        time.Time
	deleted          bool
	shares           []value.Share

	events        []Event
	sharesChanged bool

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
		version: 1, expiresAt: cloneTime(values.ExpiresAt), secretSince: now, createdAt: now, updatedAt: now,
		toSeal: values.Secrets,
		events: []Event{ItemCreated{By: by, Item: id, Group: values.GroupID, Kind: values.Kind, Name: values.Name, Usage: values.Usage}},
	}, nil
}

type ItemSnapshot struct {
	ID               value.ItemID
	GroupID          value.GroupID
	Kind             value.ItemKind
	Name             value.ItemName
	Tags             []value.Tag
	Usage            value.Usage
	Attributes       value.Attributes
	Status           value.Status
	Version          int64
	ExpiresAt        *time.Time
	SecretSince      time.Time
	RotationInterval value.RotationInterval
	RotationFailedAt *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Shares           []value.Share
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreItem(s ItemSnapshot) *Item {
	return &Item{
		id: s.ID, group: s.GroupID, kind: s.Kind, name: s.Name, tags: slices.Clone(s.Tags), usage: s.Usage,
		attributes: s.Attributes, status: s.Status, version: s.Version, expiresAt: cloneTime(s.ExpiresAt),
		secretSince: s.SecretSince, rotationInterval: s.RotationInterval, rotationFailedAt: cloneTime(s.RotationFailedAt),
		createdAt: s.CreatedAt, updatedAt: s.UpdatedAt, shares: slices.Clone(s.Shares),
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

// RotationInterval is how often the auth app rotates the secret by itself.
func (i *Item) RotationInterval() value.RotationInterval { return i.rotationInterval }

// RotationFailedAt is when the last rotation failed, or nil once the secret was replaced since.
func (i *Item) RotationFailedAt() *time.Time { return cloneTime(i.rotationFailedAt) }

// NextRotationAt is the day the auth app rotates the secret by itself, or nil if it does not.
func (i *Item) NextRotationAt() *time.Time {
	if i.rotationInterval.IsZero() {
		return nil
	}
	at := i.rotationInterval.After(i.secretSince)
	return &at
}

// RotationDue: a suspended item waits until it is resumed.
func (i *Item) RotationDue(now time.Time) bool {
	next := i.NextRotationAt()
	return i.CheckRotatable() == nil && next != nil && !next.After(now)
}

func (i *Item) CreatedAt() time.Time { return i.createdAt }

func (i *Item) UpdatedAt() time.Time { return i.updatedAt }

// SecretToSeal is the secret of the current version if it is not stored yet: only the repository
// asks, to seal it.
func (i *Item) SecretToSeal() (value.SecretFields, bool) { return i.toSeal, !i.toSeal.IsZero() }

// Replace puts a new version of the secret in the item, to be sealed and stored. The secret has
// the fields of the item's kind.
func (i *Item) Replace(by value.AccountID, secret value.SecretFields, expiresAt *time.Time, now time.Time) error {
	switch {
	case secret.IsZero():
		return ErrMissingValues
	case expiresAt != nil && !expiresAt.After(now):
		return ErrAlreadyExpired
	}
	if err := i.kind.CheckSecrets(secret); err != nil {
		return err
	}
	i.putVersion(secret, expiresAt, now)
	i.events = append(i.events, SecretReplaced{By: by, Item: i.id, Version: i.version})
	return nil
}

func (i *Item) putVersion(secret value.SecretFields, expiresAt *time.Time, now time.Time) {
	i.version++
	i.toSeal = secret
	i.expiresAt = cloneTime(expiresAt)
	i.secretSince = now
	i.rotationFailedAt = nil
	i.updatedAt = now
}

// CheckRotatable is asked before anything changes downstream.
func (i *Item) CheckRotatable() error {
	switch {
	case !i.kind.Rotatable():
		return ErrNotRotatable
	case i.status != value.StatusActive:
		return ErrItemSuspended
	}
	return nil
}

// Rotate puts in the item the secret that downstream (its address) takes already: an item suspended
// meanwhile takes it too, or the secret would be lost.
func (i *Item) Rotate(by value.AccountID, secret value.SecretFields, expiresAt *time.Time, downstream string, now time.Time) error {
	if err := i.kind.CheckSecrets(secret); err != nil {
		return err
	}
	i.putVersion(secret, expiresAt, now)
	i.events = append(i.events, SecretRotated{By: by, Item: i.id, Version: i.version, Downstream: downstream})
	return nil
}

// FailRotation keeps that a rotation failed; the secret stays.
func (i *Item) FailRotation(by value.AccountID, downstream, reason string, now time.Time) {
	i.rotationFailedAt = &now
	i.events = append(i.events, RotationFailed{By: by, Item: i.id, Downstream: downstream, Reason: reason})
}

// ChangeRotationInterval changes how often the auth app rotates the secret by itself; the same interval
// changes nothing.
func (i *Item) ChangeRotationInterval(by value.AccountID, interval value.RotationInterval, now time.Time) error {
	if interval == i.rotationInterval {
		return nil
	}
	if !i.kind.Rotatable() {
		return ErrNotRotatable
	}
	i.events = append(i.events, RotationIntervalChanged{By: by, Item: i.id, Before: i.rotationInterval, After: interval})
	i.rotationInterval = interval
	i.updatedAt = now
	return nil
}

// ChangeUsage changes how the item is used (ADR-016 §5); the same usage changes nothing.
func (i *Item) ChangeUsage(by value.AccountID, usage value.Usage, now time.Time) {
	if usage == i.usage {
		return
	}
	i.events = append(i.events, ItemChanged{By: by, Item: i.id, UsageBefore: i.usage, UsageAfter: usage})
	i.usage = usage
	i.updatedAt = now
}

// SetActive suspends or resumes the item; the status it has already changes nothing.
func (i *Item) SetActive(by value.AccountID, active bool, now time.Time) {
	status := value.StatusSuspended
	if active {
		status = value.StatusActive
	}
	if status == i.status {
		return
	}
	i.status = status
	i.updatedAt = now
	if active {
		i.events = append(i.events, ItemResumed{By: by, Item: i.id})
	} else {
		i.events = append(i.events, ItemSuspended{By: by, Item: i.id})
	}
}

// Delete marks the item to be deleted with every version of its secret and its shares.
func (i *Item) Delete(by value.AccountID) {
	i.deleted = true
	i.events = append(i.events, ItemDeleted{By: by, Item: i.id, Group: i.group, Name: i.name})
}

func (i *Item) IsDeleted() bool { return i.deleted }

// Shares are the item's shares, oldest first.
func (i *Item) Shares() []value.Share { return slices.Clone(i.shares) }

// SharedWith tells whether the item is shared with the group, whether the share has expired or not.
func (i *Item) SharedWith(group value.GroupID) bool { return i.shareWith(group) >= 0 }

// Share shares the item with another group until expiresAt, if not nil; sharing again changes the
// expiry (ADR-016 §7).
func (i *Item) Share(by value.AccountID, group value.GroupID, expiresAt *time.Time, now time.Time) error {
	if group == i.group {
		return ErrShareWithOwner
	}
	k := i.shareWith(group)
	if k < 0 {
		share, err := value.NewShare(group, expiresAt, now)
		if err != nil {
			return err
		}
		i.shares = append(i.shares, share)
	} else {
		share, err := i.shares[k].WithExpiresAt(expiresAt, now)
		if err != nil || share.Equal(i.shares[k]) {
			return err
		}
		i.shares[k] = share
	}
	i.sharesChanged = true
	i.updatedAt = now
	i.events = append(i.events, ItemShared{By: by, Item: i.id, Group: group, ExpiresAt: cloneTime(expiresAt)})
	return nil
}

// Unshare removes the share with the group.
func (i *Item) Unshare(by value.AccountID, group value.GroupID, now time.Time) error {
	k := i.shareWith(group)
	if k < 0 {
		return ErrShareNotFound
	}
	i.shares = slices.Delete(i.shares, k, k+1)
	i.sharesChanged = true
	i.updatedAt = now
	i.events = append(i.events, ItemUnshared{By: by, Item: i.id, Group: group})
	return nil
}

// UsableIn tells whether the group may use the item now: the owning group, or one it is shared with
// until a time not yet past (ADR-016 §7).
func (i *Item) UsableIn(group value.GroupID, now time.Time) bool {
	if group == i.group {
		return true
	}
	k := i.shareWith(group)
	if k < 0 {
		return false
	}
	expiresAt := i.shares[k].ExpiresAt()
	return expiresAt == nil || expiresAt.After(now)
}

// SharesChanged tells the repository to store the shares again.
func (i *Item) SharesChanged() bool { return i.sharesChanged }

func (i *Item) shareWith(group value.GroupID) int {
	return slices.IndexFunc(i.shares, func(s value.Share) bool { return s.Group() == group })
}

// Events are the changes made since the item was created or restored.
func (i *Item) Events() []Event { return slices.Clone(i.events) }

func cloneTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	c := *t
	return &c
}
