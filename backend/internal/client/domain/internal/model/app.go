package model

import (
	"cmp"
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

var (
	ErrAppNotFound = errors.New("アプリが見つかりません")
	// ErrDuplicateAppID: another app has the ID (the random IDs of two apps met).
	ErrDuplicateAppID = errors.New("同じ ID のアプリがあります")
	// ErrAppVersionConflict: the app changed after the version the change was based on.
	ErrAppVersionConflict = errors.New("アプリがほかの操作で先に変わりました")
	ErrNotOwner           = errors.New("そのユーザーはアプリの持ち主ではありません")
	ErrLastOwner          = errors.New("最後の持ち主は外せません")
)

// App is one registration of an application (ADR-026 §1). Its owners manage it; the person who
// makes it is its first owner. An administrator approves it (ADR-026 §8). Each app is its own
// aggregate, with its request for the approval.
//
//   - The version goes up with every change of the name, the description or the URL.
//   - An app keeps at least one owner.
//   - An approved app has one key.
//   - Changing the URL cancels a request that waits: its key was taken from the old URL.
type App struct {
	id              value.AppID
	name            value.AppName
	description     value.Description
	url             value.AppURL
	owners          []value.AccountID // ordered by ID
	approval        *Approval         // nil if not approved
	approvalRequest *ApprovalRequest  // the last one, unless approved; nil if none
	stop            *Stop             // nil unless stopped
	version         int64
	createdAt       time.Time
	updatedAt       time.Time
	events          []Event
}

func NewApp(id value.AppID, values value.AppValues, by value.AccountID, now time.Time) (*App, error) {
	switch {
	case id.IsZero():
		return nil, value.ErrInvalidAppID
	case by.IsZero():
		return nil, value.ErrInvalidAccountID
	}
	a := &App{
		id: id, name: values.Name, description: values.Description, url: values.URL, owners: []value.AccountID{by},
		version: 1, createdAt: now, updatedAt: now,
	}
	a.events = []Event{AppCreated{By: by, App: id, Name: values.Name, URL: values.URL}}
	return a, nil
}

type AppSnapshot struct {
	ID              value.AppID
	Name            value.AppName
	Description     value.Description
	URL             value.AppURL
	Owners          []value.AccountID
	Approval        *Approval
	ApprovalRequest *ApprovalRequest
	Stop            *Stop
	Version         int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreApp(s AppSnapshot) *App {
	owners := slices.Clone(s.Owners)
	slices.SortFunc(owners, compareAccounts)
	a := &App{
		id: s.ID, name: s.Name, description: s.Description, url: s.URL, owners: owners,
		version: s.Version, createdAt: s.CreatedAt, updatedAt: s.UpdatedAt,
	}
	if s.Approval != nil {
		approval := *s.Approval
		a.approval = &approval
	}
	if s.ApprovalRequest != nil {
		request := *s.ApprovalRequest
		a.approvalRequest = &request
	}
	if s.Stop != nil {
		stop := *s.Stop
		a.stop = &stop
	}
	return a
}

func compareAccounts(a, b value.AccountID) int { return cmp.Compare(a.Int64(), b.Int64()) }

// Change changes the name, the description and the URL, based on the version the person read.
func (a *App) Change(by value.AccountID, version int64, change value.AppChange, now time.Time) error {
	switch {
	case by.IsZero():
		return value.ErrInvalidAccountID
	case version != a.version:
		return ErrAppVersionConflict
	}
	changed := AppChanged{
		By: by, App: a.id,
		NameBefore: a.name, NameAfter: a.name,
		DescriptionBefore: a.description, DescriptionAfter: a.description,
		URLBefore: a.url, URLAfter: a.url,
	}
	if change.Name != nil {
		changed.NameAfter = *change.Name
	}
	if change.Description != nil {
		changed.DescriptionAfter = *change.Description
	}
	if change.URL != nil {
		changed.URLAfter = *change.URL
	}
	if changed.NameAfter == a.name && changed.DescriptionAfter == a.description && changed.URLAfter == a.url {
		return nil
	}
	if changed.URLAfter != a.url && a.approvalRequest != nil && !a.approvalRequest.Rejected() {
		a.approvalRequest = nil
	}
	a.name, a.description, a.url = changed.NameAfter, changed.DescriptionAfter, changed.URLAfter
	a.version++
	a.updatedAt = now
	a.events = append(a.events, changed)
	return nil
}

// AddOwner makes the account an owner; an owner already stays as they are.
func (a *App) AddOwner(by, account value.AccountID, now time.Time) error {
	if account.IsZero() {
		return value.ErrInvalidAccountID
	}
	if a.IsOwner(account) {
		return nil
	}
	i, _ := slices.BinarySearchFunc(a.owners, account, compareAccounts)
	a.owners = slices.Insert(a.owners, i, account)
	a.updatedAt = now
	a.events = append(a.events, OwnerAdded{By: by, App: a.id, Account: account})
	return nil
}

func (a *App) RemoveOwner(by, account value.AccountID, now time.Time) error {
	if !a.IsOwner(account) {
		return ErrNotOwner
	}
	if len(a.owners) == 1 {
		return ErrLastOwner
	}
	a.owners = slices.DeleteFunc(a.owners, func(o value.AccountID) bool { return o == account })
	a.updatedAt = now
	a.events = append(a.events, OwnerRemoved{By: by, App: a.id, Account: account})
	return nil
}

// RemoveDeletedAccount takes a deleted account off the owners, even the last one (ADR-026 §1): an
// administrator gives such an app an owner again. It does nothing if the account is not an owner.
func (a *App) RemoveDeletedAccount(by, account value.AccountID, now time.Time) {
	if !a.IsOwner(account) {
		return
	}
	a.owners = slices.DeleteFunc(a.owners, func(o value.AccountID) bool { return o == account })
	a.updatedAt = now
	a.events = append(a.events, OwnerRemoved{By: by, App: a.id, Account: account})
}

func (a *App) ID() value.AppID { return a.id }

func (a *App) Name() value.AppName { return a.name }

func (a *App) Description() value.Description { return a.description }

func (a *App) URL() value.AppURL { return a.url }

// Owners are ordered by ID.
func (a *App) Owners() []value.AccountID { return slices.Clone(a.owners) }

// IsOwner reports whether the account owns the app. Whether the account is active is the account
// context's to tell.
func (a *App) IsOwner(account value.AccountID) bool { return slices.Contains(a.owners, account) }

func (a *App) Version() int64 { return a.version }

func (a *App) CreatedAt() time.Time { return a.createdAt }

func (a *App) UpdatedAt() time.Time { return a.updatedAt }

// Events are the changes made since the app was created or restored.
func (a *App) Events() []Event { return slices.Clone(a.events) }
