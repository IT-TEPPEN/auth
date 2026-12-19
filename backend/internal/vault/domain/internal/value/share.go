package value

import (
	"errors"
	"time"
)

// ErrShareAlreadyExpired: the share given has expired already.
var ErrShareAlreadyExpired = errors.New("期限の過ぎた共有はできません")

// Share lets another group use an item as one of its own, until its expiry if it has one
// (ADR-016 §7). An expired share stays until a manager removes it, so that both groups see it.
type Share struct {
	group     GroupID
	expiresAt *time.Time
	createdAt time.Time
}

// NewShare is a share made now.
func NewShare(group GroupID, expiresAt *time.Time, now time.Time) (Share, error) {
	if expiresAt != nil && !expiresAt.After(now) {
		return Share{}, ErrShareAlreadyExpired
	}
	return Share{group: group, expiresAt: cloneTime(expiresAt), createdAt: now}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreShare(group GroupID, expiresAt *time.Time, createdAt time.Time) Share {
	return Share{group: group, expiresAt: cloneTime(expiresAt), createdAt: createdAt}
}

// WithExpiresAt is the same share with another expiry; it was still made when it was first made.
func (s Share) WithExpiresAt(expiresAt *time.Time, now time.Time) (Share, error) {
	renewed, err := NewShare(s.group, expiresAt, now)
	renewed.createdAt = s.createdAt
	return renewed, err
}

func (s Share) Group() GroupID { return s.group }

// ExpiresAt is when the share stops working, or nil.
func (s Share) ExpiresAt() *time.Time { return cloneTime(s.expiresAt) }

func (s Share) CreatedAt() time.Time { return s.createdAt }

func (s Share) Equal(other Share) bool {
	return s.group == other.group && s.createdAt.Equal(other.createdAt) && sameTime(s.expiresAt, other.expiresAt)
}

func cloneTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	c := *t
	return &c
}

func sameTime(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}
