// Package model holds the API and app aggregates. It may import only value.
package model

import (
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

var (
	ErrAPINotFound = errors.New("API が見つかりません")
	// ErrDuplicateAPIID: another API has the ID (two servers registered the auth app's own API at once).
	ErrDuplicateAPIID      = errors.New("同じ ID の API があります")
	ErrDuplicateIdentifier = errors.New("同じ識別子の API があります")
	ErrNotSelfAPI          = errors.New("認証アプリ自身の API ではありません")
	ErrMissingIdentifier   = errors.New("API の識別子がありません")
	// ErrAppHasAPI: an app has at most one API (ADR-026 §1).
	ErrAppHasAPI = errors.New("このアプリには、もう API があります")
	// ErrVersionConflict: the API changed after the version the change was based on.
	ErrVersionConflict     = errors.New("API がほかの操作で先に変わりました")
	ErrIdentifierImmutable = errors.New("API の識別子は変えられません")
	// ErrSelfAPIImmutable: the server keeps the auth app's own API (ADR-025 §4).
	ErrSelfAPIImmutable = errors.New("認証アプリ自身の API は変えられません")
)

// API is a receiver of tokens (ADR-010 §1.3): tokens for it carry its identifier as aud and some
// of its scopes. It is a facet of an app, whose owners change it (ADR-026 §1); the auth app's own
// API belongs to no app. Each API is its own aggregate; that an app has one API at most, and the
// unique identifier, span APIs and are checked by the repository.
//
//   - The identifier is issued from ISSUER_URL (ADR-026 §6). People do not change it.
//   - The version goes up with every change.
type API struct {
	id          value.APIID
	app         value.AppID // zero for the auth app's own API
	identifier  value.Identifier
	name        value.APIName
	description value.Description
	scopes      []value.Scope
	version     int64
	createdAt   time.Time
	updatedAt   time.Time
	events      []Event
}

// selfAPI is what the auth app's own API offers (ADR-010 §3); only its identifier depends on the
// deployment.
var selfAPI = struct {
	name        value.APIName
	description value.Description
	scopes      []value.Scope
}{
	name:        value.RestoreAPIName("認証アプリ"),
	description: value.RestoreDescription("ユーザー・組織・サイトの情報"),
	scopes: []value.Scope{
		value.NewScope(value.RestoreScopeName("users:read"), value.RestoreDescription("ユーザーの一覧と詳細を読む")),
		value.NewScope(value.RestoreScopeName("organizations:read"), value.RestoreDescription("組織とメンバーを読む")),
		value.NewScope(value.RestoreScopeName("sites:read"), value.RestoreDescription("サイトを読む")),
	},
}

// NewAPI is the API of an app, with its issued identifier.
func NewAPI(id value.APIID, app value.AppID, identifier value.Identifier, values value.APIValues, by value.AccountID, now time.Time) (*API, error) {
	switch {
	case id.IsZero():
		return nil, value.ErrInvalidAPIID
	case id == value.SelfAPIID:
		return nil, ErrDuplicateAPIID
	case app.IsZero():
		return nil, value.ErrInvalidAppID
	case identifier.IsZero():
		return nil, ErrMissingIdentifier
	case by.IsZero():
		return nil, value.ErrInvalidAccountID
	}
	a := &API{
		id: id, app: app, identifier: identifier, name: values.Name, description: values.Description,
		scopes: slices.Clone(values.Scopes), version: 1, createdAt: now, updatedAt: now,
	}
	a.events = []Event{APIRegistered{By: by, API: id, App: app, Identifier: identifier, Scopes: slices.Clone(values.Scopes)}}
	return a, nil
}

// NewSelfAPI registers the auth app's own API.
func NewSelfAPI(identifier value.Identifier, now time.Time) (*API, error) {
	if identifier.IsZero() {
		return nil, ErrMissingIdentifier
	}
	a := &API{
		id: value.SelfAPIID, identifier: identifier, name: selfAPI.name, description: selfAPI.description,
		scopes: slices.Clone(selfAPI.scopes), version: 1, createdAt: now, updatedAt: now,
	}
	a.events = []Event{SelfAPICreated{API: a.id, Identifier: identifier, Scopes: slices.Clone(a.scopes)}}
	return a, nil
}

// Change applies what an owner of the app changed, based on the version they read. identifier is the
// one they sent, if any: it must be the current one, so that a whole API read before can be sent back.
func (a *API) Change(by value.AccountID, version int64, identifier *string, change value.APIChange, now time.Time) error {
	switch {
	case by.IsZero():
		return value.ErrInvalidAccountID
	case a.IsSelf():
		return ErrSelfAPIImmutable
	case version != a.version:
		return ErrVersionConflict
	case identifier != nil && *identifier != a.identifier.String():
		return ErrIdentifierImmutable
	}
	changed := APIChanged{
		By: by, API: a.id,
		NameBefore: a.name, NameAfter: a.name,
		DescriptionBefore: a.description, DescriptionAfter: a.description,
		ScopesBefore: slices.Clone(a.scopes), ScopesAfter: slices.Clone(a.scopes),
	}
	if change.Name != nil {
		changed.NameAfter = *change.Name
	}
	if change.Description != nil {
		changed.DescriptionAfter = *change.Description
	}
	if change.Scopes != nil {
		changed.ScopesAfter = slices.Clone(*change.Scopes)
	}
	if changed.NameAfter == a.name && changed.DescriptionAfter == a.description && slices.Equal(changed.ScopesAfter, a.scopes) {
		return nil
	}
	a.name, a.description, a.scopes = changed.NameAfter, changed.DescriptionAfter, slices.Clone(changed.ScopesAfter)
	a.version++
	a.updatedAt = now
	a.events = append(a.events, changed)
	return nil
}

// KeepSelf brings the auth app's own API in line with the deployment (identifier) and the code
// (everything else).
func (a *API) KeepSelf(identifier value.Identifier, now time.Time) error {
	if !a.IsSelf() {
		return ErrNotSelfAPI
	}
	if identifier.IsZero() {
		return ErrMissingIdentifier
	}
	if identifier == a.identifier && a.name == selfAPI.name && a.description == selfAPI.description &&
		slices.Equal(a.scopes, selfAPI.scopes) {
		return nil
	}
	a.events = append(a.events, SelfAPIChanged{
		API:              a.id,
		IdentifierBefore: a.identifier, IdentifierAfter: identifier,
		ScopesBefore: slices.Clone(a.scopes), ScopesAfter: slices.Clone(selfAPI.scopes),
	})
	a.identifier, a.name, a.description = identifier, selfAPI.name, selfAPI.description
	a.scopes = slices.Clone(selfAPI.scopes)
	a.version++
	a.updatedAt = now
	return nil
}

// Reissue gives an app's API the identifier issued from the current ISSUER_URL (ADR-026 §6).
func (a *API) Reissue(identifier value.Identifier, now time.Time) error {
	switch {
	case a.IsSelf():
		return ErrSelfAPIImmutable
	case identifier.IsZero():
		return ErrMissingIdentifier
	case identifier == a.identifier:
		return nil
	}
	a.events = append(a.events, APIIdentifierReissued{API: a.id, IdentifierBefore: a.identifier, IdentifierAfter: identifier})
	a.identifier = identifier
	a.version++
	a.updatedAt = now
	return nil
}

type APISnapshot struct {
	ID          value.APIID
	App         value.AppID // zero for the auth app's own API
	Identifier  value.Identifier
	Name        value.APIName
	Description value.Description
	Scopes      []value.Scope
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAPI(s APISnapshot) *API {
	return &API{
		id: s.ID, app: s.App, identifier: s.Identifier, name: s.Name, description: s.Description,
		scopes: slices.Clone(s.Scopes), version: s.Version, createdAt: s.CreatedAt, updatedAt: s.UpdatedAt,
	}
}

func (a *API) ID() value.APIID { return a.id }

// App is zero for the auth app's own API.
func (a *API) App() value.AppID { return a.app }

func (a *API) Identifier() value.Identifier { return a.identifier }

func (a *API) Name() value.APIName { return a.name }

func (a *API) Description() value.Description { return a.description }

// Scopes are in the order they were registered.
func (a *API) Scopes() []value.Scope { return slices.Clone(a.scopes) }

func (a *API) Version() int64 { return a.version }

func (a *API) CreatedAt() time.Time { return a.createdAt }

func (a *API) UpdatedAt() time.Time { return a.updatedAt }

// IsSelf reports whether this is the auth app's own API, which no one changes by hand.
func (a *API) IsSelf() bool { return a.id == value.SelfAPIID }

// Events are the changes made since the API was created or restored.
func (a *API) Events() []Event { return slices.Clone(a.events) }
