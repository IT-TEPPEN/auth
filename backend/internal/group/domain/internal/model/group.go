// Package model holds the group aggregate. It may import only value.
package model

import (
	"cmp"
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/domain/internal/value"
)

var (
	ErrGroupNotFound = errors.New("グループが見つかりません")
	// ErrDuplicateGroupID: another group has the ID (the random IDs of two groups met).
	ErrDuplicateGroupID = errors.New("同じ ID のグループがあります")
	// ErrVersionConflict: the group changed after the version the change was based on.
	ErrVersionConflict = errors.New("グループがほかの操作で先に変わりました")
	ErrNotMember       = errors.New("そのユーザーはグループのメンバーではありません")
	ErrNotManager      = errors.New("そのユーザーはグループの管理者ではありません")
	ErrLastManager     = errors.New("最後の管理者は外せません")
	// ErrSystemUserInAnotherGroup: a system user is in one group at most (ADR-022 §4).
	ErrSystemUserInAnotherGroup = errors.New("そのシステムユーザーは、ほかのグループに入っています")
	ErrSystemUserNotInGroup     = errors.New("そのシステムユーザーはグループに入っていません")
)

// Group gathers people (and later system users) who use things together, such as secrets
// (ADR-022). Its managers change it; the person who makes it is its first manager.
//
//   - The version goes up with every change of the name or the description.
//   - Managers are members too, and a group keeps at least one manager.
//   - System users are neither members nor managers (ADR-022 §4).
type Group struct {
	id          value.GroupID
	name        value.GroupName
	description value.Description
	members     []value.AccountID    // ordered by ID; managers included
	managers    []value.AccountID    // ordered by ID
	systemUsers []value.SystemUserID // ordered by ID
	version     int64
	createdAt   time.Time
	updatedAt   time.Time
	deletedAt   time.Time // zero while the group exists
	events      []Event
}

func NewGroup(id value.GroupID, values value.GroupValues, by value.AccountID, now time.Time) (*Group, error) {
	switch {
	case id.IsZero():
		return nil, value.ErrInvalidGroupID
	case by.IsZero():
		return nil, value.ErrInvalidAccountID
	}
	g := &Group{
		id: id, name: values.Name, description: values.Description,
		members: []value.AccountID{by}, managers: []value.AccountID{by},
		version: 1, createdAt: now, updatedAt: now,
	}
	g.events = []Event{GroupCreated{By: by, Group: id, Name: values.Name}}
	return g, nil
}

type GroupSnapshot struct {
	ID          value.GroupID
	Name        value.GroupName
	Description value.Description
	Members     []value.AccountID // managers included
	Managers    []value.AccountID
	SystemUsers []value.SystemUserID
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreGroup(s GroupSnapshot) *Group {
	members, managers := slices.Clone(s.Members), slices.Clone(s.Managers)
	slices.SortFunc(members, compareAccounts)
	slices.SortFunc(managers, compareAccounts)
	systemUsers := slices.Clone(s.SystemUsers)
	slices.SortFunc(systemUsers, compareSystemUsers)
	return &Group{
		id: s.ID, name: s.Name, description: s.Description, members: members, managers: managers, systemUsers: systemUsers,
		version: s.Version, createdAt: s.CreatedAt, updatedAt: s.UpdatedAt,
	}
}

func compareAccounts(a, b value.AccountID) int { return cmp.Compare(a.Int64(), b.Int64()) }

func compareSystemUsers(a, b value.SystemUserID) int { return cmp.Compare(a.String(), b.String()) }

// Change changes the name and the description, based on the version the person read.
func (g *Group) Change(by value.AccountID, version int64, change value.GroupChange, now time.Time) error {
	switch {
	case by.IsZero():
		return value.ErrInvalidAccountID
	case version != g.version:
		return ErrVersionConflict
	}
	changed := GroupChanged{
		By: by, Group: g.id,
		NameBefore: g.name, NameAfter: g.name,
		DescriptionBefore: g.description, DescriptionAfter: g.description,
	}
	if change.Name != nil {
		changed.NameAfter = *change.Name
	}
	if change.Description != nil {
		changed.DescriptionAfter = *change.Description
	}
	if changed.NameAfter == g.name && changed.DescriptionAfter == g.description {
		return nil
	}
	g.name, g.description = changed.NameAfter, changed.DescriptionAfter
	g.version++
	g.updatedAt = now
	g.events = append(g.events, changed)
	return nil
}

// Delete removes the group for good. The repository keeps its row, so that the ID is not used again.
func (g *Group) Delete(by value.AccountID, now time.Time) error {
	if by.IsZero() {
		return value.ErrInvalidAccountID
	}
	if g.IsDeleted() {
		return nil
	}
	g.deletedAt = now
	g.events = append(g.events, GroupDeleted{By: by, Group: g.id, Name: g.name})
	return nil
}

func (g *Group) ID() value.GroupID { return g.id }

func (g *Group) Name() value.GroupName { return g.name }

func (g *Group) Description() value.Description { return g.description }

// Managers are ordered by ID.
func (g *Group) Managers() []value.AccountID { return slices.Clone(g.managers) }

// IsManager reports whether the account manages the group. Whether the account is active is the
// account context's to tell.
func (g *Group) IsManager(account value.AccountID) bool { return slices.Contains(g.managers, account) }

// Members are ordered by ID; managers are members too (ADR-022 §3).
func (g *Group) Members() []value.AccountID { return slices.Clone(g.members) }

func (g *Group) HasMember(account value.AccountID) bool { return slices.Contains(g.members, account) }

// AddMember adds the account as a member; a member already stays as they are.
func (g *Group) AddMember(by, account value.AccountID, now time.Time) error {
	if account.IsZero() {
		return value.ErrInvalidAccountID
	}
	g.addMember(by, account, now)
	return nil
}

// RemoveMember takes the account out of the group, and off the managers if they are one.
func (g *Group) RemoveMember(by, account value.AccountID, now time.Time) error {
	if !g.HasMember(account) {
		return ErrNotMember
	}
	if g.IsManager(account) {
		if err := g.RemoveManager(by, account, now); err != nil {
			return err
		}
	}
	g.members = slices.DeleteFunc(g.members, func(m value.AccountID) bool { return m == account })
	g.updatedAt = now
	g.events = append(g.events, MemberRemoved{By: by, Group: g.id, Account: account})
	return nil
}

// RemoveDeletedAccount takes a deleted account out of the group, off its managers too, even the last
// one (ADR-022 §3): an administrator gives such a group a manager again. It does nothing if the
// account is not in the group.
func (g *Group) RemoveDeletedAccount(by, account value.AccountID, now time.Time) {
	if !g.HasMember(account) {
		return
	}
	if g.IsManager(account) {
		g.managers = slices.DeleteFunc(g.managers, func(m value.AccountID) bool { return m == account })
		g.events = append(g.events, ManagerRemoved{By: by, Group: g.id, Account: account})
	}
	g.members = slices.DeleteFunc(g.members, func(m value.AccountID) bool { return m == account })
	g.updatedAt = now
	g.events = append(g.events, MemberRemoved{By: by, Group: g.id, Account: account})
}

// AddManager makes the account a manager, adding them as a member first if they are not one.
func (g *Group) AddManager(by, account value.AccountID, now time.Time) error {
	if account.IsZero() {
		return value.ErrInvalidAccountID
	}
	if g.IsManager(account) {
		return nil
	}
	g.addMember(by, account, now)
	g.managers = insertSorted(g.managers, account)
	g.updatedAt = now
	g.events = append(g.events, ManagerAdded{By: by, Group: g.id, Account: account})
	return nil
}

// RemoveManager leaves the account a member who does not manage the group.
func (g *Group) RemoveManager(by, account value.AccountID, now time.Time) error {
	if !g.IsManager(account) {
		return ErrNotManager
	}
	if len(g.managers) == 1 {
		return ErrLastManager
	}
	g.managers = slices.DeleteFunc(g.managers, func(m value.AccountID) bool { return m == account })
	g.updatedAt = now
	g.events = append(g.events, ManagerRemoved{By: by, Group: g.id, Account: account})
	return nil
}

// SystemUsers are ordered by ID.
func (g *Group) SystemUsers() []value.SystemUserID { return slices.Clone(g.systemUsers) }

func (g *Group) HasSystemUser(id value.SystemUserID) bool { return slices.Contains(g.systemUsers, id) }

// AddSystemUser puts the system user in the group; one already in it stays as it is. The repository
// refuses a system user in another group (ErrSystemUserInAnotherGroup).
func (g *Group) AddSystemUser(by value.AccountID, id value.SystemUserID, now time.Time) error {
	if id == (value.SystemUserID{}) {
		return value.ErrInvalidSystemUserID
	}
	if g.HasSystemUser(id) {
		return nil
	}
	i, _ := slices.BinarySearchFunc(g.systemUsers, id, compareSystemUsers)
	g.systemUsers = slices.Insert(g.systemUsers, i, id)
	g.updatedAt = now
	g.events = append(g.events, SystemUserAdded{By: by, Group: g.id, SystemUser: id})
	return nil
}

func (g *Group) RemoveSystemUser(by value.AccountID, id value.SystemUserID, now time.Time) error {
	if !g.HasSystemUser(id) {
		return ErrSystemUserNotInGroup
	}
	g.systemUsers = slices.DeleteFunc(g.systemUsers, func(s value.SystemUserID) bool { return s == id })
	g.updatedAt = now
	g.events = append(g.events, SystemUserRemoved{By: by, Group: g.id, SystemUser: id})
	return nil
}

func (g *Group) addMember(by, account value.AccountID, now time.Time) {
	if g.HasMember(account) {
		return
	}
	g.members = insertSorted(g.members, account)
	g.updatedAt = now
	g.events = append(g.events, MemberAdded{By: by, Group: g.id, Account: account})
}

func insertSorted(accounts []value.AccountID, account value.AccountID) []value.AccountID {
	i, _ := slices.BinarySearchFunc(accounts, account, compareAccounts)
	return slices.Insert(accounts, i, account)
}

func (g *Group) Version() int64 { return g.version }

func (g *Group) CreatedAt() time.Time { return g.createdAt }

func (g *Group) UpdatedAt() time.Time { return g.updatedAt }

func (g *Group) IsDeleted() bool { return !g.deletedAt.IsZero() }

func (g *Group) DeletedAt() time.Time { return g.deletedAt }

// Events are the changes made since the group was created or restored.
func (g *Group) Events() []Event { return slices.Clone(g.events) }
