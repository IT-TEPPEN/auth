package model

import (
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

var (
	ErrSSONotFound = errors.New("アプリの SSO の設定はありません")
	// ErrAppHasSSO: an app has one set of SSO settings at most.
	ErrAppHasSSO = errors.New("このアプリには、もう SSO の設定があります")
	// ErrSSOVersionConflict: the settings changed after the version the change was based on.
	ErrSSOVersionConflict = errors.New("SSO の設定がほかの操作で先に変わりました")
	// ErrHTTPRedirectForPublic: a public app's redirect URI is http where the server does not allow it.
	ErrHTTPRedirectForPublic = errors.New("public のアプリの戻り先は https にしてください")
)

// SSOSettings are an app's facet for signing people in with OIDC (ADR-010 §1.1, ADR-026 §1): its
// owners change them. The app's ID is the client_id. They are their own aggregate, beside the app,
// as the API is.
//
//   - The redirect URIs' schemes fit the type (value.ClientType.RedirectSchemes), whatever changes.
//   - The version goes up with every change.
type SSOSettings struct {
	app                    value.AppID
	clientType             value.ClientType
	redirectURIs           []value.RedirectURI
	postLogoutRedirectURIs []value.RedirectURI
	version                int64
	createdAt              time.Time
	updatedAt              time.Time
	events                 []Event
}

// NewSSOSettings: settings is the schemes the server allows (HTTPOrHTTPS in development or with
// ALLOW_HTTP_URLS); public apps' redirect URIs follow them.
func NewSSOSettings(app value.AppID, values value.SSOValues, by value.AccountID, settings value.Schemes, now time.Time) (*SSOSettings, error) {
	switch {
	case app.IsZero():
		return nil, value.ErrInvalidAppID
	case by.IsZero():
		return nil, value.ErrInvalidAccountID
	}
	if err := checkSchemes(values.ClientType, settings, values.RedirectURIs, values.PostLogoutRedirectURIs); err != nil {
		return nil, err
	}
	s := &SSOSettings{
		app: app, clientType: values.ClientType,
		redirectURIs: slices.Clone(values.RedirectURIs), postLogoutRedirectURIs: slices.Clone(values.PostLogoutRedirectURIs),
		version: 1, createdAt: now, updatedAt: now,
	}
	s.events = []Event{SSOSettingsCreated{
		By: by, App: app, ClientType: s.clientType,
		RedirectURIs: slices.Clone(s.redirectURIs), PostLogoutRedirectURIs: slices.Clone(s.postLogoutRedirectURIs),
	}}
	return s, nil
}

// Change applies what an owner of the app changed, based on the version they read; settings as in
// NewSSOSettings.
func (s *SSOSettings) Change(by value.AccountID, version int64, change value.SSOChange, settings value.Schemes, now time.Time) error {
	switch {
	case by.IsZero():
		return value.ErrInvalidAccountID
	case version != s.version:
		return ErrSSOVersionConflict
	}
	changed := SSOSettingsChanged{
		By: by, App: s.app,
		ClientTypeBefore: s.clientType, ClientTypeAfter: s.clientType,
		RedirectURIsBefore: slices.Clone(s.redirectURIs), RedirectURIsAfter: slices.Clone(s.redirectURIs),
		PostLogoutRedirectURIsBefore: slices.Clone(s.postLogoutRedirectURIs), PostLogoutRedirectURIsAfter: slices.Clone(s.postLogoutRedirectURIs),
	}
	if change.ClientType != nil {
		changed.ClientTypeAfter = *change.ClientType
	}
	if change.RedirectURIs != nil {
		changed.RedirectURIsAfter = slices.Clone(*change.RedirectURIs)
	}
	if change.PostLogoutRedirectURIs != nil {
		changed.PostLogoutRedirectURIsAfter = slices.Clone(*change.PostLogoutRedirectURIs)
	}
	if changed.ClientTypeAfter == s.clientType && slices.Equal(changed.RedirectURIsAfter, s.redirectURIs) &&
		slices.Equal(changed.PostLogoutRedirectURIsAfter, s.postLogoutRedirectURIs) {
		return nil
	}
	if err := checkSchemes(changed.ClientTypeAfter, settings, changed.RedirectURIsAfter, changed.PostLogoutRedirectURIsAfter); err != nil {
		return err
	}
	s.clientType = changed.ClientTypeAfter
	s.redirectURIs = slices.Clone(changed.RedirectURIsAfter)
	s.postLogoutRedirectURIs = slices.Clone(changed.PostLogoutRedirectURIsAfter)
	s.version++
	s.updatedAt = now
	s.events = append(s.events, changed)
	return nil
}

func checkSchemes(t value.ClientType, settings value.Schemes, lists ...[]value.RedirectURI) error {
	schemes := t.RedirectSchemes(settings)
	for _, uris := range lists {
		for _, u := range uris {
			if !schemes.Allow(u) {
				return ErrHTTPRedirectForPublic
			}
		}
	}
	return nil
}

type SSOSettingsSnapshot struct {
	App                    value.AppID
	ClientType             value.ClientType
	RedirectURIs           []value.RedirectURI
	PostLogoutRedirectURIs []value.RedirectURI
	Version                int64
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreSSOSettings(s SSOSettingsSnapshot) *SSOSettings {
	return &SSOSettings{
		app: s.App, clientType: s.ClientType,
		redirectURIs: slices.Clone(s.RedirectURIs), postLogoutRedirectURIs: slices.Clone(s.PostLogoutRedirectURIs),
		version: s.Version, createdAt: s.CreatedAt, updatedAt: s.UpdatedAt,
	}
}

// ID is the ID of the app the settings belong to, which is also the client_id.
func (s *SSOSettings) ID() value.AppID { return s.app }

func (s *SSOSettings) ClientType() value.ClientType { return s.clientType }

// RedirectURIs are in the order they were entered.
func (s *SSOSettings) RedirectURIs() []value.RedirectURI { return slices.Clone(s.redirectURIs) }

func (s *SSOSettings) PostLogoutRedirectURIs() []value.RedirectURI {
	return slices.Clone(s.postLogoutRedirectURIs)
}

func (s *SSOSettings) Version() int64 { return s.version }

func (s *SSOSettings) CreatedAt() time.Time { return s.createdAt }

func (s *SSOSettings) UpdatedAt() time.Time { return s.updatedAt }

// Events are the changes made since the settings were created or restored.
func (s *SSOSettings) Events() []Event { return slices.Clone(s.events) }
