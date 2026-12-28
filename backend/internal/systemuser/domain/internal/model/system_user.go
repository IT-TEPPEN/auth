// Package model holds the system user aggregate. It may import only value.
package model

import (
	"cmp"
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/validation"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain/internal/value"
)

var (
	ErrNotFound = errors.New("システムユーザーが見つかりません")
	ErrDeleted  = errors.New("削除されたシステムユーザーは変更できません")
	// ErrVersionConflict: the system user changed after the version the change was based on.
	ErrVersionConflict = errors.New("システムユーザーは、ほかの人が先に変えました")
	ErrDuplicateName   = errors.New("アプリに同じ名前のシステムユーザーがあります")
	ErrNotManager      = errors.New("そのユーザーはシステムユーザーの管理者ではありません")
	ErrLastManager     = errors.New("最後の管理者は外せません")
	// ErrScopeNotAssignable: the app may not use the scope for system users now (ADR-026 §8).
	ErrScopeNotAssignable = errors.New("アプリがシステムユーザーとして使えないスコープは、割り当てられません")
)

// SystemUser is a unit of permissions inside an app, which the app acts as when no person is there
// (ADR-026 §8). It belongs to one app for good. The unique name spans the app's system users and is
// checked by the repository; that the app is approved is checked when it is created.
//
//   - A deleted system user cannot be changed, and it is inactive.
//   - The version goes up with every change of the name, of whether it is active, or of its scopes.
//   - Its scopes are among those its app may use for system users when they are given (ADR-026 §8).
//     A scope given before stays when the app may no longer use it, and works again once it may.
//   - It has at least one manager (ADR-013): the last one cannot be removed. The owner (who created it)
//     is the first manager and stays the owner after being removed as a manager.
type SystemUser struct {
	id        value.ID
	app       value.AppID
	name      value.Name
	owner     value.AccountID
	managers  []value.AccountID
	active    bool
	scopes    []value.Scope // ordered by value.CompareScopes
	version   int64
	createdAt time.Time
	updatedAt time.Time
	deletedAt *time.Time
	events    []Event
}

func NewSystemUser(id value.ID, app value.AppID, name value.Name, owner value.AccountID, now time.Time) (*SystemUser, error) {
	if id.IsZero() {
		return nil, value.ErrInvalidID
	}
	if app.IsZero() {
		return nil, value.ErrInvalidAppID
	}
	if name.IsZero() {
		return nil, validation.NewError("username", validation.Violation{Kind: validation.KindTooShort, Min: value.NameMinLength})
	}
	if owner.IsZero() {
		return nil, value.ErrInvalidAccountID
	}
	return &SystemUser{
		id: id, app: app, name: name, owner: owner, managers: []value.AccountID{owner}, active: true,
		version: 1, createdAt: now, updatedAt: now,
		events: []Event{SystemUserCreated{By: owner, SystemUser: id, App: app, Name: name}},
	}, nil
}

type SystemUserSnapshot struct {
	ID        value.ID
	App       value.AppID
	Name      value.Name
	Owner     value.AccountID
	Managers  []value.AccountID
	Active    bool
	Scopes    []value.Scope
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreSystemUser(s SystemUserSnapshot) *SystemUser {
	return &SystemUser{
		id: s.ID, app: s.App, name: s.Name, owner: s.Owner, managers: slices.Clone(s.Managers), active: s.Active,
		scopes:  sortedScopes(s.Scopes),
		version: s.Version, createdAt: s.CreatedAt, updatedAt: s.UpdatedAt, deletedAt: s.DeletedAt,
	}
}

func (u *SystemUser) ID() value.ID { return u.id }

func (u *SystemUser) App() value.AppID { return u.app }

func (u *SystemUser) Name() value.Name { return u.name }

func (u *SystemUser) Owner() value.AccountID { return u.owner }

func (u *SystemUser) IsActive() bool { return u.active }

// Scopes are ordered by API, then by name.
func (u *SystemUser) Scopes() []value.Scope { return slices.Clone(u.scopes) }

func (u *SystemUser) Version() int64 { return u.version }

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

// Change renames the system user, stops or restarts it, and replaces its scopes, based on the version
// the person read. assignable are the scopes the app may use for system users now: a scope the change
// adds must be one of them.
func (u *SystemUser) Change(by value.AccountID, version int64, change value.Change, assignable []value.Scope, now time.Time) error {
	switch {
	case u.IsDeleted():
		return ErrDeleted
	case version != u.version:
		return ErrVersionConflict
	}
	var scopes []value.Scope
	if change.Scopes != nil {
		scopes = sortedScopes(*change.Scopes)
		for _, scope := range scopes {
			if !slices.Contains(u.scopes, scope) && !slices.Contains(assignable, scope) {
				return ErrScopeNotAssignable
			}
		}
	}
	changed := false
	if change.Name != nil && *change.Name != u.name {
		u.events = append(u.events, SystemUserRenamed{By: by, SystemUser: u.id, Before: u.name, After: *change.Name})
		u.name = *change.Name
		changed = true
	}
	if change.Active != nil && u.setActive(by, *change.Active) {
		changed = true
	}
	if change.Scopes != nil && !slices.Equal(scopes, u.scopes) {
		u.events = append(u.events, ScopesChanged{By: by, SystemUser: u.id, Before: u.scopes, After: scopes})
		u.scopes = scopes
		changed = true
	}
	if changed {
		u.changed(now)
	}
	return nil
}

// sortedScopes orders the scopes and drops those given twice.
func sortedScopes(scopes []value.Scope) []value.Scope {
	out := slices.Clone(scopes)
	slices.SortFunc(out, value.CompareScopes)
	return slices.Compact(out)
}

func (u *SystemUser) changed(now time.Time) {
	u.version++
	u.updatedAt = now
}

// SetActive stops the system user (it gets no tokens) or lets it run again, whatever the version:
// the account context stops the system users of a user it deactivates (ADR-013 6).
func (u *SystemUser) SetActive(by value.AccountID, active bool, now time.Time) error {
	if u.IsDeleted() {
		return ErrDeleted
	}
	if u.setActive(by, active) {
		u.changed(now)
	}
	return nil
}

func (u *SystemUser) setActive(by value.AccountID, active bool) (changed bool) {
	if u.active == active {
		return false
	}
	u.active = active
	u.events = append(u.events, SystemUserActiveChanged{By: by, SystemUser: u.id, Active: active})
	return true
}

// Delete keeps the record (deleted system users can still be read) and makes it inactive.
func (u *SystemUser) Delete(by value.AccountID, now time.Time) error {
	if u.IsDeleted() {
		return ErrDeleted
	}
	u.deletedAt = &now
	u.active = false
	u.events = append(u.events, SystemUserDeleted{By: by, SystemUser: u.id, Name: u.name})
	return nil
}
