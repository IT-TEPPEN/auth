// Package model holds the system user aggregate. It may import only value.
package model

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/IT-TEPPEN/auth/internal/systemuser/domain/internal/value"
)

var (
	ErrDeleted           = errors.New("削除されたシステムユーザーは変更できません")
	ErrDuplicateName     = errors.New("同じ名前のシステムユーザーがあります")
	ErrConflict          = errors.New("ほかの変更と重なりました")
	ErrHasAccessKeys     = errors.New("アクセスキーを持つシステムユーザーは削除できません")
	ErrAccessKeyNotFound = errors.New("アクセスキーが見つかりません")
	// ErrInvalidAccessKey: no usable key has the presented value (unknown, inactive or expired).
	ErrInvalidAccessKey = errors.New("アクセスキーが無効です")
	ErrNotManager       = errors.New("そのユーザーはシステムユーザーの管理者ではありません")
	ErrLastManager      = errors.New("最後の管理者は外せません")
)

// SystemUser is a user for another system that calls the API with access keys instead of a password.
// It is the root of an aggregate that holds its access keys; the rules below hold inside one system user,
// so each system user is its own aggregate. The unique name spans system users and is checked by the repository.
//
//   - A deleted system user cannot be changed, and it is inactive.
//   - A system user with access keys (expired ones aside) cannot be deleted.
//   - Expired access keys are gone: they are not listed, cannot be changed and do not sign in.
//   - Only an active key that has not expired signs in.
//   - It has at least one manager (ADR-013): the last one cannot be removed. The owner (who created it)
//     is the first manager and stays the owner after being removed as a manager.
type SystemUser struct {
	id        value.ID
	name      value.Name
	owner     value.AccountID
	managers  []value.AccountID
	active    bool
	urls      []value.ApplicationURL
	createdAt time.Time
	updatedAt time.Time
	deletedAt *time.Time
	keys      []*AccessKey
	version   int64
}

func NewSystemUser(id value.ID, name value.Name, owner value.AccountID, urls []value.ApplicationURL, now time.Time) (*SystemUser, error) {
	if id.IsZero() {
		return nil, value.ErrInvalidID
	}
	if name.IsZero() {
		return nil, &value.ValidationError{Field: "username", Kind: value.KindTooShort, Limit: value.NameMinLength}
	}
	if owner.IsZero() {
		return nil, value.ErrInvalidAccountID
	}
	return &SystemUser{
		id: id, name: name, owner: owner, managers: []value.AccountID{owner}, active: true, urls: slices.Clone(urls),
		createdAt: now, updatedAt: now,
	}, nil
}

type SystemUserSnapshot struct {
	ID              value.ID
	Name            value.Name
	Owner           value.AccountID
	Managers        []value.AccountID
	Active          bool
	ApplicationURLs []value.ApplicationURL
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       *time.Time
	AccessKeys      []AccessKeySnapshot // expired keys included
	Version         int64
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreSystemUser(s SystemUserSnapshot) *SystemUser {
	u := &SystemUser{
		id: s.ID, name: s.Name, owner: s.Owner, managers: slices.Clone(s.Managers), active: s.Active,
		urls:      slices.Clone(s.ApplicationURLs),
		createdAt: s.CreatedAt, updatedAt: s.UpdatedAt, deletedAt: s.DeletedAt, version: s.Version,
	}
	for _, k := range s.AccessKeys {
		u.keys = append(u.keys, RestoreAccessKey(k))
	}
	return u
}

func (u *SystemUser) ID() value.ID { return u.id }

// Version is 0 until the system user is stored.
func (u *SystemUser) Version() int64 { return u.version }

func (u *SystemUser) Name() value.Name { return u.name }

func (u *SystemUser) Owner() value.AccountID { return u.owner }

func (u *SystemUser) IsActive() bool { return u.active }

func (u *SystemUser) ApplicationURLs() []value.ApplicationURL { return slices.Clone(u.urls) }

func (u *SystemUser) CreatedAt() time.Time { return u.createdAt }

func (u *SystemUser) UpdatedAt() time.Time { return u.updatedAt }

// DeletedAt returns nil if the system user is not deleted.
func (u *SystemUser) DeletedAt() *time.Time {
	if u.deletedAt == nil {
		return nil
	}
	t := *u.deletedAt
	return &t
}

func (u *SystemUser) IsDeleted() bool { return u.deletedAt != nil }

// Managers are ordered by account ID.
func (u *SystemUser) Managers() []value.AccountID {
	out := slices.Clone(u.managers)
	slices.SortFunc(out, func(a, b value.AccountID) int { return cmp.Compare(a.Int64(), b.Int64()) })
	return out
}

// IsManagedBy is for permission checks in the use cases.
func (u *SystemUser) IsManagedBy(account value.AccountID) bool {
	return slices.Contains(u.managers, account)
}

// AddManager reports whether the account was not a manager yet.
func (u *SystemUser) AddManager(account value.AccountID, now time.Time) (bool, error) {
	if u.IsDeleted() {
		return false, ErrDeleted
	}
	if account.IsZero() {
		return false, value.ErrInvalidAccountID
	}
	if u.IsManagedBy(account) {
		return false, nil
	}
	u.managers = append(u.managers, account)
	u.updatedAt = now
	return true, nil
}

func (u *SystemUser) RemoveManager(account value.AccountID, now time.Time) error {
	if u.IsDeleted() {
		return ErrDeleted
	}
	if !u.IsManagedBy(account) {
		return ErrNotManager
	}
	if len(u.managers) == 1 {
		return ErrLastManager
	}
	u.managers = slices.DeleteFunc(u.managers, func(m value.AccountID) bool { return m == account })
	u.updatedAt = now
	return nil
}

func (u *SystemUser) Rename(name value.Name, now time.Time) error {
	if u.IsDeleted() {
		return ErrDeleted
	}
	u.name = name
	u.updatedAt = now
	return nil
}

// AddApplicationURLs adds the URLs it does not have yet. Nothing changes (not even the update time)
// if it has them all.
func (u *SystemUser) AddApplicationURLs(urls []value.ApplicationURL, now time.Time) error {
	if u.IsDeleted() {
		return ErrDeleted
	}
	changed := false
	for _, url := range urls {
		if !slices.Contains(u.urls, url) {
			u.urls = append(u.urls, url)
			changed = true
		}
	}
	if changed {
		u.updatedAt = now
	}
	return nil
}

// RemoveApplicationURLs removes the URLs it has. Nothing changes if it has none of them.
func (u *SystemUser) RemoveApplicationURLs(urls []value.ApplicationURL, now time.Time) error {
	if u.IsDeleted() {
		return ErrDeleted
	}
	kept := slices.DeleteFunc(slices.Clone(u.urls), func(url value.ApplicationURL) bool { return slices.Contains(urls, url) })
	if len(kept) != len(u.urls) {
		u.urls = kept
		u.updatedAt = now
	}
	return nil
}

// SetActive stops the system user (its access keys no longer get tokens) or lets it run again.
// It reports whether the state changed.
func (u *SystemUser) SetActive(active bool, now time.Time) (bool, error) {
	if u.IsDeleted() {
		return false, ErrDeleted
	}
	if u.active == active {
		return false, nil
	}
	u.active = active
	u.updatedAt = now
	return true, nil
}

// Delete keeps the record (deleted system users can still be read) and makes it inactive.
func (u *SystemUser) Delete(now time.Time) error {
	if u.IsDeleted() {
		return ErrDeleted
	}
	if len(u.AccessKeys(now)) > 0 {
		return ErrHasAccessKeys
	}
	u.deletedAt = &now
	u.active = false
	return nil
}

// DeleteWithAccessKeys deletes the system user even if it has keys, removing them all. It is for
// deleting a user who alone managed it (ADR-013 6). It returns how many unexpired keys it removed.
func (u *SystemUser) DeleteWithAccessKeys(now time.Time) (int, error) {
	if u.IsDeleted() {
		return 0, ErrDeleted
	}
	removed := len(u.AccessKeys(now))
	u.keys = nil
	return removed, u.Delete(now)
}

// AccessKeys returns the keys that have not expired, ordered by ID (as the Python version lists them).
func (u *SystemUser) AccessKeys(now time.Time) []*AccessKey {
	var out []*AccessKey
	for _, k := range u.keys {
		if !k.IsExpired(now) {
			out = append(out, k)
		}
	}
	slices.SortFunc(out, func(a, b *AccessKey) int { return strings.Compare(a.id.String(), b.id.String()) })
	return out
}

// AllAccessKeys includes expired keys; it is for saving the aggregate.
func (u *SystemUser) AllAccessKeys() []*AccessKey { return slices.Clone(u.keys) }

func (u *SystemUser) AccessKey(id value.AccessKeyID, now time.Time) (*AccessKey, error) {
	for _, k := range u.keys {
		if k.id == id && !k.IsExpired(now) {
			return k, nil
		}
	}
	return nil, ErrAccessKeyNotFound
}

// IssueAccessKey adds an active key. The secret is made by the caller from random letters,
// because the domain does no I/O; it is returned to the caller once and only its hash is kept.
func (u *SystemUser) IssueAccessKey(id value.AccessKeyID, name value.AccessKeyName, description value.Description,
	secret value.AccessKeySecret, createdBy value.AccountID, lifetime value.KeyLifetime, now time.Time) (*AccessKey, error) {
	if u.IsDeleted() {
		return nil, ErrDeleted
	}
	if id.IsZero() {
		return nil, value.ErrInvalidAccessKeyID
	}
	if secret.Reveal() == "" {
		return nil, value.ErrInvalidAccessKeySecret
	}
	if createdBy.IsZero() {
		return nil, value.ErrInvalidAccountID
	}
	k := &AccessKey{
		id: id, name: name, description: description, hash: secret.Hash(), active: true,
		createdBy: createdBy, createdAt: now,
	}
	if at, ok := lifetime.ExpiresAt(now); ok {
		k.expiresAt = &at
	}
	u.keys = append(u.keys, k)
	return k, nil
}

// SetAccessKeyActive turns a key on or off. As in the Python version, this is allowed on a deleted
// system user (which has no usable keys anyway).
func (u *SystemUser) SetAccessKeyActive(id value.AccessKeyID, active bool, now time.Time) (*AccessKey, error) {
	k, err := u.AccessKey(id, now)
	if err != nil {
		return nil, err
	}
	k.active = active
	return k, nil
}

func (u *SystemUser) RemoveAccessKey(id value.AccessKeyID, now time.Time) error {
	k, err := u.AccessKey(id, now)
	if err != nil {
		return err
	}
	u.keys = slices.DeleteFunc(u.keys, func(x *AccessKey) bool { return x == k })
	return nil
}

// Authenticate finds the usable key with the presented value's hash.
func (u *SystemUser) Authenticate(hash value.AccessKeyHash, now time.Time) (*AccessKey, error) {
	for _, k := range u.keys {
		if k.hash == hash && k.usable(now) {
			return k, nil
		}
	}
	return nil, ErrInvalidAccessKey
}
