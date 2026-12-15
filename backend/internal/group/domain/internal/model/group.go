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
)

// Group gathers people (and later system users) who use things together, such as secrets
// (ADR-022). Its managers change it; the person who makes it is its first manager.
//
//   - The version goes up with every change.
type Group struct {
	id          value.GroupID
	name        value.GroupName
	description value.Description
	managers    []value.AccountID // ordered by ID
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
		id: id, name: values.Name, description: values.Description, managers: []value.AccountID{by},
		version: 1, createdAt: now, updatedAt: now,
	}
	g.events = []Event{GroupCreated{By: by, Group: id, Name: values.Name}}
	return g, nil
}

type GroupSnapshot struct {
	ID          value.GroupID
	Name        value.GroupName
	Description value.Description
	Managers    []value.AccountID
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreGroup(s GroupSnapshot) *Group {
	managers := slices.Clone(s.Managers)
	slices.SortFunc(managers, compareAccounts)
	return &Group{
		id: s.ID, name: s.Name, description: s.Description, managers: managers,
		version: s.Version, createdAt: s.CreatedAt, updatedAt: s.UpdatedAt,
	}
}

func compareAccounts(a, b value.AccountID) int { return cmp.Compare(a.Int64(), b.Int64()) }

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

// HasMember: managers are members too (ADR-022 §3).
func (g *Group) HasMember(account value.AccountID) bool { return g.IsManager(account) }

func (g *Group) Version() int64 { return g.version }

func (g *Group) CreatedAt() time.Time { return g.createdAt }

func (g *Group) UpdatedAt() time.Time { return g.updatedAt }

func (g *Group) IsDeleted() bool { return !g.deletedAt.IsZero() }

func (g *Group) DeletedAt() time.Time { return g.deletedAt }

// Events are the changes made since the group was created or restored.
func (g *Group) Events() []Event { return slices.Clone(g.events) }
