// Package model holds the API, app and grant aggregates. It may import only value.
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
	ErrDuplicateAPIID = errors.New("同じ ID の API があります")
	ErrNotSelfAPI     = errors.New("認証アプリ自身の API ではありません")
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
// API belongs to no app. Each API is its own aggregate; that an app has one API at most spans APIs
// and is checked by the repository.
//
//   - The identifier is built from ISSUER_URL and the ID (ADR-026 §6). People do not change it.
//   - The version goes up with every change.
type API struct {
	id          value.APIID
	app         value.AppID // zero for the auth app's own API
	name        value.APIName
	description value.Description
	scopes      []value.Scope
	version     int64
	createdAt   time.Time
	updatedAt   time.Time
	events      []Event
}

// selfAPI is what the auth app's own API offers (ADR-010 §3, ADR-026 §3). An app gets the scopes of
// grantedOnRequest by asking: they read only the person's own range. An administrator approves the rest.
var selfAPI = struct {
	name             value.APIName
	description      value.Description
	scopes           []value.Scope
	grantedOnRequest []value.ScopeName
}{
	name:        value.RestoreAPIName("認証アプリ"),
	description: value.RestoreDescription("ユーザー・組織・サイトの情報"),
	scopes: []value.Scope{
		value.NewScope(value.RestoreScopeName("users:read"), value.RestoreDescription("ユーザーの一覧と詳細を読む")),
		value.NewScope(value.RestoreScopeName("organizations:read"), value.RestoreDescription("組織とメンバーを読む")),
		value.NewScope(value.RestoreScopeName("sites:read"), value.RestoreDescription("サイトを読む")),
		value.NewScope(value.RestoreScopeName("own-organization:read"), value.RestoreDescription("自分の所属組織と、そのメンバーを読む")),
	},
	grantedOnRequest: []value.ScopeName{value.RestoreScopeName("sites:read"), value.RestoreScopeName("own-organization:read")},
}

// NewAPI is the API of an app.
func NewAPI(id value.APIID, app value.AppID, values value.APIValues, by value.AccountID, now time.Time) (*API, error) {
	switch {
	case id.IsZero():
		return nil, value.ErrInvalidAPIID
	case id == value.SelfAPIID:
		return nil, ErrDuplicateAPIID
	case app.IsZero():
		return nil, value.ErrInvalidAppID
	case by.IsZero():
		return nil, value.ErrInvalidAccountID
	}
	a := &API{
		id: id, app: app, name: values.Name, description: values.Description,
		scopes: slices.Clone(values.Scopes), version: 1, createdAt: now, updatedAt: now,
	}
	a.events = []Event{APIRegistered{By: by, API: id, App: app, Scopes: slices.Clone(values.Scopes)}}
	return a, nil
}

// NewSelfAPI registers the auth app's own API.
func NewSelfAPI(now time.Time) *API {
	a := &API{
		id: value.SelfAPIID, name: selfAPI.name, description: selfAPI.description,
		scopes: slices.Clone(selfAPI.scopes), version: 1, createdAt: now, updatedAt: now,
	}
	a.events = []Event{SelfAPICreated{API: a.id, Scopes: slices.Clone(a.scopes)}}
	return a
}

// Change applies what an owner of the app changed, based on the version they read. identifier is the
// one they sent, if any: it must be the one built from issuer, so that a whole API read before can be
// sent back.
func (a *API) Change(by value.AccountID, version int64, identifier *string, issuer value.IssuerURL, change value.APIChange, now time.Time) error {
	switch {
	case by.IsZero():
		return value.ErrInvalidAccountID
	case a.IsSelf():
		return ErrSelfAPIImmutable
	case version != a.version:
		return ErrVersionConflict
	case identifier != nil && *identifier != a.Identifier(issuer).String():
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

// KeepSelf brings the auth app's own API in line with the code.
func (a *API) KeepSelf(now time.Time) error {
	if !a.IsSelf() {
		return ErrNotSelfAPI
	}
	if a.name == selfAPI.name && a.description == selfAPI.description && slices.Equal(a.scopes, selfAPI.scopes) {
		return nil
	}
	a.events = append(a.events, SelfAPIChanged{
		API: a.id, ScopesBefore: slices.Clone(a.scopes), ScopesAfter: slices.Clone(selfAPI.scopes),
	})
	a.name, a.description = selfAPI.name, selfAPI.description
	a.scopes = slices.Clone(selfAPI.scopes)
	a.version++
	a.updatedAt = now
	return nil
}

type APISnapshot struct {
	ID          value.APIID
	App         value.AppID // zero for the auth app's own API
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
		id: s.ID, app: s.App, name: s.Name, description: s.Description,
		scopes: slices.Clone(s.Scopes), version: s.Version, createdAt: s.CreatedAt, updatedAt: s.UpdatedAt,
	}
}

func (a *API) ID() value.APIID { return a.id }

// App is zero for the auth app's own API.
func (a *API) App() value.AppID { return a.app }

// Identifier is the aud of the tokens for the API: issuer is ISSUER_URL.
func (a *API) Identifier(issuer value.IssuerURL) value.Identifier { return issuer.APIIdentifier(a.id) }

func (a *API) Name() value.APIName { return a.name }

func (a *API) Description() value.Description { return a.description }

// Scopes are in the order they were registered.
func (a *API) Scopes() []value.Scope { return slices.Clone(a.scopes) }

func (a *API) Version() int64 { return a.version }

func (a *API) CreatedAt() time.Time { return a.createdAt }

func (a *API) UpdatedAt() time.Time { return a.updatedAt }

// IsSelf reports whether this is the auth app's own API, which no one changes by hand.
func (a *API) IsSelf() bool { return a.id == value.SelfAPIID }

// ApprovalRequired: someone approves a grant of the scope. The owners of the app do for its API; for
// the auth app's own API, administrators do, except for the scopes granted on request.
func (a *API) ApprovalRequired(scope value.ScopeName) bool {
	return !a.IsSelf() || !slices.Contains(selfAPI.grantedOnRequest, scope)
}

// Events are the changes made since the API was created or restored.
func (a *API) Events() []Event { return slices.Clone(a.events) }
