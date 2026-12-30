// Package model holds the API, app, grant and SSO settings aggregates. It may import only value.
package model

import (
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

var (
	ErrAPINotFound = errors.New("API が見つかりません")
	// ErrDuplicateAPIID: another API has the ID (two servers registered one of the auth app's own APIs at once).
	ErrDuplicateAPIID = errors.New("同じ ID の API があります")
	ErrNotSelfAPI     = errors.New("認証アプリ自身の API ではありません")
	// ErrAppHasAPI: an app has at most one API (ADR-026 §1).
	ErrAppHasAPI = errors.New("このアプリには、もう API があります")
	// ErrVersionConflict: the API changed after the version the change was based on.
	ErrVersionConflict     = errors.New("API がほかの操作で先に変わりました")
	ErrIdentifierImmutable = errors.New("API の識別子は変えられません")
	// ErrSelfAPIImmutable: the server keeps the auth app's own APIs (ADR-025 §4).
	ErrSelfAPIImmutable = errors.New("認証アプリ自身の API は変えられません")
)

// API is a receiver of tokens (ADR-010 §1.3): tokens for it carry its identifier as aud and some
// of its scopes. It is a facet of an app, whose owners change it (ADR-026 §1); the auth app's own
// API belongs to no app. Each API is its own aggregate; that an app has one API at most spans APIs
// and is checked by the repository.
//
//   - The identifier is built from ISSUER_URL and the ID (ADR-026 §6). People do not change it.
//   - The version goes up with every change of the name, the description or the scopes.
type API struct {
	id          value.APIID
	app         value.AppID // zero for the auth app's own APIs
	name        value.APIName
	description value.Description
	scopes      []value.Scope
	version     int64
	createdAt   time.Time
	updatedAt   time.Time
	events      []Event

	tokenGrantReceiver *TokenGrantReceiver
}

type selfAPI struct {
	name        value.APIName
	description value.Description
	scopes      []value.Scope
}

// selfAPIs are what the auth app's own APIs offer; the code decides them and no one changes them.
var selfAPIs = map[value.APIID]selfAPI{
	// ADR-010 §3, ADR-026 §3: the scopes that read only the person's own range are granted on
	// request; an administrator approves the rest.
	value.SelfAPIID: {
		name:        value.RestoreAPIName("認証アプリ"),
		description: value.RestoreDescription("ユーザー・組織・サイトの情報"),
		scopes: []value.Scope{
			value.NewScope(value.RestoreScopeName("users:read"), value.RestoreDescription("ユーザーの一覧と詳細を読む"), value.AfterApproval),
			value.NewScope(value.RestoreScopeName("organizations:read"), value.RestoreDescription("組織とメンバーを読む"), value.AfterApproval),
			value.NewScope(value.RestoreScopeName("sites:read"), value.RestoreDescription("サイトを読む"), value.OnRequest),
			value.NewScope(value.RestoreScopeName("own-organization:read"), value.RestoreDescription("自分の所属組織と、そのメンバーを読む"), value.OnRequest),
		},
	},
	// ADR-016 §8: what a system user takes out is narrowed by its groups, so an approved app need
	// not wait for an administrator.
	value.SecretsAPIID: {
		name:        value.RestoreAPIName("秘密の保管"),
		description: value.RestoreDescription("グループの秘密の項目"),
		scopes: []value.Scope{
			value.NewScope(value.RestoreScopeName("secrets:read"), value.RestoreDescription("自分のグループの項目と、共有された項目を取り出す"), value.OnRequestByApprovedApp),
		},
	},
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

// NewSelfAPI registers one of the auth app's own APIs.
func NewSelfAPI(id value.APIID, now time.Time) (*API, error) {
	self, ok := selfAPIs[id]
	if !ok {
		return nil, ErrNotSelfAPI
	}
	a := &API{
		id: id, name: self.name, description: self.description,
		scopes: slices.Clone(self.scopes), version: 1, createdAt: now, updatedAt: now,
	}
	a.events = []Event{SelfAPICreated{API: a.id, Scopes: slices.Clone(a.scopes)}}
	return a, nil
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

// KeepSelf brings one of the auth app's own APIs in line with the code.
func (a *API) KeepSelf(now time.Time) error {
	self, ok := selfAPIs[a.id]
	if !ok {
		return ErrNotSelfAPI
	}
	if a.name == self.name && a.description == self.description && slices.Equal(a.scopes, self.scopes) {
		return nil
	}
	a.events = append(a.events, SelfAPIChanged{
		API: a.id, ScopesBefore: slices.Clone(a.scopes), ScopesAfter: slices.Clone(self.scopes),
	})
	a.name, a.description = self.name, self.description
	a.scopes = slices.Clone(self.scopes)
	a.version++
	a.updatedAt = now
	return nil
}

type APISnapshot struct {
	ID          value.APIID
	App         value.AppID // zero for the auth app's own APIs
	Name        value.APIName
	Description value.Description
	Scopes      []value.Scope
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	// TokenGrantReceiver is nil unless approved.
	TokenGrantReceiver *TokenGrantReceiver
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAPI(s APISnapshot) *API {
	return &API{
		id: s.ID, app: s.App, name: s.Name, description: s.Description,
		scopes: slices.Clone(s.Scopes), version: s.Version, createdAt: s.CreatedAt, updatedAt: s.UpdatedAt,
		tokenGrantReceiver: cloneReceiver(s.TokenGrantReceiver),
	}
}

func (a *API) ID() value.APIID { return a.id }

// App is zero for the auth app's own APIs.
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

// IsSelf reports whether this is one of the auth app's own APIs, which no one changes by hand.
func (a *API) IsSelf() bool {
	_, ok := selfAPIs[a.id]
	return ok
}

// Scope is the API's scope of the name, if it has one.
func (a *API) Scope(name value.ScopeName) (value.Scope, bool) {
	i := slices.IndexFunc(a.scopes, func(s value.Scope) bool { return s.Name() == name })
	if i < 0 {
		return value.Scope{}, false
	}
	return a.scopes[i], true
}

// Events are the changes made since the API was created or restored.
func (a *API) Events() []Event { return slices.Clone(a.events) }
