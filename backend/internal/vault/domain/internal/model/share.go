package model

import (
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/vault/domain/internal/value"
)

var (
	// ErrShareWithOwner: an item is not shared with the group that owns it.
	ErrShareWithOwner = errors.New("持ち主のグループには共有できません")
	// ErrShareAlreadyExpired: the share given has expired already.
	ErrShareAlreadyExpired = errors.New("期限の過ぎた共有はできません")
	ErrShareNotFound       = errors.New("このグループには共有されていません")
)

// Share lets another group use the item as one of its own (ADR-016 §7). An expired share stays
// until a manager removes it, so that both groups see it.
type Share struct {
	Group     value.GroupID
	ExpiresAt *time.Time
	CreatedAt time.Time
}

// Shares are the item's shares, oldest first.
func (i *Item) Shares() []Share {
	shares := slices.Clone(i.shares)
	for k := range shares {
		shares[k].ExpiresAt = cloneTime(shares[k].ExpiresAt)
	}
	return shares
}

// SharedWith tells whether the item is shared with the group, whether the share has expired or not.
func (i *Item) SharedWith(group value.GroupID) bool {
	return slices.ContainsFunc(i.shares, func(s Share) bool { return s.Group == group })
}

// Share shares the item with the group until expiresAt, if not nil; sharing again changes the
// expiry.
func (i *Item) Share(by value.AccountID, group value.GroupID, expiresAt *time.Time, now time.Time) error {
	switch {
	case group == i.group:
		return ErrShareWithOwner
	case expiresAt != nil && !expiresAt.After(now):
		return ErrShareAlreadyExpired
	}
	k := slices.IndexFunc(i.shares, func(s Share) bool { return s.Group == group })
	switch {
	case k < 0:
		i.shares = append(i.shares, Share{Group: group, ExpiresAt: cloneTime(expiresAt), CreatedAt: now})
	case sameTime(i.shares[k].ExpiresAt, expiresAt):
		return nil
	default:
		i.shares[k].ExpiresAt = cloneTime(expiresAt)
	}
	i.sharesChanged = true
	i.updatedAt = now
	i.events = append(i.events, ItemShared{By: by, Item: i.id, Group: group, ExpiresAt: cloneTime(expiresAt)})
	return nil
}

// Unshare removes the share with the group.
func (i *Item) Unshare(by value.AccountID, group value.GroupID, now time.Time) error {
	k := slices.IndexFunc(i.shares, func(s Share) bool { return s.Group == group })
	if k < 0 {
		return ErrShareNotFound
	}
	i.shares = slices.Delete(i.shares, k, k+1)
	i.sharesChanged = true
	i.updatedAt = now
	i.events = append(i.events, ItemUnshared{By: by, Item: i.id, Group: group})
	return nil
}

// SharesChanged tells the repository to store the shares again.
func (i *Item) SharesChanged() bool { return i.sharesChanged }

func sameTime(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}
