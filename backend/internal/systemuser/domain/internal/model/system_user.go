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
	ErrNotFound          = errors.New("システムユーザーが見つかりません")
	ErrDeleted           = errors.New("削除されたシステムユーザーは変更できません")
	ErrDuplicateName     = errors.New("同じ名前のシステムユーザーがあります")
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
	events    []Event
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
		events: []Event{SystemUserCreated{By: owner, SystemUser: id, Name: name, ApplicationURLs: slices.Clone(urls)}},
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
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreSystemUser(s SystemUserSnapshot) *SystemUser {
	u := &SystemUser{
		id: s.ID, name: s.Name, owner: s.Owner, managers: slices.Clone(s.Managers), active: s.Active,
		urls:      slices.Clone(s.ApplicationURLs),
		createdAt: s.CreatedAt, updatedAt: s.UpdatedAt, deletedAt: s.DeletedAt,
	}
	for _, k := range s.AccessKeys {
		u.keys = append(u.keys, RestoreAccessKey(k))
	}
	return u
}

func (u *SystemUser) ID() value.ID { return u.id }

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

// Events are the changes made since the system user was created or restored.
func (u *SystemUser) Events() []Event { return slices.Clone(u.events) }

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

func (u *SystemUser) AddManager(by, account value.AccountID, now time.Time) error {
	if u.IsDeleted() {
		return ErrDeleted
	}
	if account.IsZero() {
		return value.ErrInvalidAccountID
	}
	if u.IsManagedBy(account) {
		return nil
	}
	u.managers = append(u.managers, account)
	u.updatedAt = now
	u.events = append(u.events, ManagerAdded{By: by, SystemUser: u.id, Account: account})
	return nil
}

func (u *SystemUser) RemoveManager(by, account value.AccountID, now time.Time) error {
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
	u.events = append(u.events, ManagerRemoved{By: by, SystemUser: u.id, Account: account})
	return nil
}

func (u *SystemUser) Rename(by value.AccountID, name value.Name, now time.Time) error {
	if u.IsDeleted() {
		return ErrDeleted
	}
	before := u.name
	u.name = name
	u.updatedAt = now
	if before != name {
		u.events = append(u.events, SystemUserRenamed{By: by, SystemUser: u.id, Before: before, After: name})
	}
	return nil
}

// AddApplicationURLs adds the URLs it does not have yet. Nothing changes (not even the update time)
// if it has them all.
func (u *SystemUser) AddApplicationURLs(by value.AccountID, urls []value.ApplicationURL, now time.Time) error {
	if u.IsDeleted() {
		return ErrDeleted
	}
	before := slices.Clone(u.urls)
	for _, url := range urls {
		if !slices.Contains(u.urls, url) {
			u.urls = append(u.urls, url)
		}
	}
	u.urlsChanged(by, before, now)
	return nil
}

// RemoveApplicationURLs removes the URLs it has. Nothing changes if it has none of them.
func (u *SystemUser) RemoveApplicationURLs(by value.AccountID, urls []value.ApplicationURL, now time.Time) error {
	if u.IsDeleted() {
		return ErrDeleted
	}
	before := slices.Clone(u.urls)
	u.urls = slices.DeleteFunc(u.urls, func(url value.ApplicationURL) bool { return slices.Contains(urls, url) })
	u.urlsChanged(by, before, now)
	return nil
}

func (u *SystemUser) urlsChanged(by value.AccountID, before []value.ApplicationURL, now time.Time) {
	if slices.Equal(before, u.urls) {
		return
	}
	u.updatedAt = now
	u.events = append(u.events, ApplicationURLsChanged{By: by, SystemUser: u.id, Before: before, After: slices.Clone(u.urls)})
}

// SetActive stops the system user (its access keys no longer get tokens) or lets it run again.
func (u *SystemUser) SetActive(by value.AccountID, active bool, now time.Time) error {
	if u.IsDeleted() {
		return ErrDeleted
	}
	if u.active == active {
		return nil
	}
	u.active = active
	u.updatedAt = now
	u.events = append(u.events, SystemUserActiveChanged{By: by, SystemUser: u.id, Active: active})
	return nil
}

// Delete keeps the record (deleted system users can still be read) and makes it inactive.
func (u *SystemUser) Delete(by value.AccountID, now time.Time) error {
	if u.IsDeleted() {
		return ErrDeleted
	}
	if len(u.AccessKeys(now)) > 0 {
		return ErrHasAccessKeys
	}
	u.deletedAt = &now
	u.active = false
	u.events = append(u.events, SystemUserDeleted{By: by, SystemUser: u.id, Name: u.name})
	return nil
}

// DeleteWithAccessKeys deletes the system user even if it has keys, removing them all. It is for
// deleting a user who alone managed it (ADR-013 6).
func (u *SystemUser) DeleteWithAccessKeys(by value.AccountID, now time.Time) error {
	if u.IsDeleted() {
		return ErrDeleted
	}
	removed := len(u.AccessKeys(now))
	u.keys = nil
	u.deletedAt = &now
	u.active = false
	u.events = append(u.events, SystemUserDeletedWithAccessKeys{By: by, SystemUser: u.id, Name: u.name, RemovedAccessKeys: removed})
	return nil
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
	u.events = append(u.events, AccessKeyIssued{By: createdBy, SystemUser: u.id, AccessKey: id, Name: name, ExpiresAt: k.ExpiresAt()})
	return k, nil
}

// SetAccessKeyActive is allowed on a deleted system user, which has no usable keys anyway.
func (u *SystemUser) SetAccessKeyActive(by value.AccountID, id value.AccessKeyID, active bool, now time.Time) (*AccessKey, error) {
	k, err := u.AccessKey(id, now)
	if err != nil {
		return nil, err
	}
	if k.active != active {
		k.active = active
		u.events = append(u.events, AccessKeyActiveChanged{By: by, SystemUser: u.id, AccessKey: id, Active: active})
	}
	return k, nil
}

func (u *SystemUser) RemoveAccessKey(by value.AccountID, id value.AccessKeyID, now time.Time) error {
	k, err := u.AccessKey(id, now)
	if err != nil {
		return err
	}
	u.keys = slices.DeleteFunc(u.keys, func(x *AccessKey) bool { return x == k })
	u.events = append(u.events, AccessKeyRemoved{By: by, SystemUser: u.id, AccessKey: id, Name: k.name})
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
