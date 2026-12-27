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
//   - Only a confidential app has client_secrets; making it public removes them.
//   - The version goes up with every change of the settings, not with the client_secrets, which
//     are issued and removed one by one without a version.
type SSOSettings struct {
	app                    value.AppID
	clientType             value.ClientType
	redirectURIs           []value.RedirectURI
	postLogoutRedirectURIs []value.RedirectURI
	clientSecrets          []*ClientSecret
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
	if changed.ClientTypeAfter == value.Public {
		for _, c := range s.clientSecrets {
			changed.ClientSecretsRemoved = append(changed.ClientSecretsRemoved, c.id)
		}
		s.clientSecrets = nil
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
	ClientSecrets          []ClientSecretSnapshot
	Version                int64
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreSSOSettings(s SSOSettingsSnapshot) *SSOSettings {
	settings := &SSOSettings{
		app: s.App, clientType: s.ClientType,
		redirectURIs: slices.Clone(s.RedirectURIs), postLogoutRedirectURIs: slices.Clone(s.PostLogoutRedirectURIs),
		version: s.Version, createdAt: s.CreatedAt, updatedAt: s.UpdatedAt,
	}
	for _, c := range s.ClientSecrets {
		settings.clientSecrets = append(settings.clientSecrets, restoreClientSecret(c))
	}
	return settings
}

// ID is the ID of the app the settings belong to, which is also the client_id.
func (s *SSOSettings) ID() value.AppID { return s.app }

func (s *SSOSettings) ClientType() value.ClientType { return s.clientType }

// RedirectURIs are in the order they were entered.
func (s *SSOSettings) RedirectURIs() []value.RedirectURI { return slices.Clone(s.redirectURIs) }

func (s *SSOSettings) PostLogoutRedirectURIs() []value.RedirectURI {
	return slices.Clone(s.postLogoutRedirectURIs)
}

// ClientSecrets are in the order they were issued, expired ones too.
func (s *SSOSettings) ClientSecrets() []*ClientSecret { return slices.Clone(s.clientSecrets) }

// ClientSecret is the client_secret of the ID, if the settings have one.
func (s *SSOSettings) ClientSecret(id value.ClientSecretID) (*ClientSecret, bool) {
	i := slices.IndexFunc(s.clientSecrets, func(c *ClientSecret) bool { return c.id == id })
	if i < 0 {
		return nil, false
	}
	return s.clientSecrets[i], true
}

// Authenticates: the app may use the token endpoint with a client_secret of this hash, or with none
// (a zero hash). A confidential app needs one that is active and has not expired; a public app sends
// none (ADR-026 §7).
func (s *SSOSettings) Authenticates(secret value.ClientSecretHash, now time.Time) bool {
	if s.clientType != value.Confidential {
		return secret.IsZero()
	}
	return slices.ContainsFunc(s.clientSecrets, func(c *ClientSecret) bool {
		return !secret.IsZero() && c.hash == secret && c.active && !c.IsExpired(now)
	})
}

// IssueClientSecret keeps the hash of a new client_secret; the caller made the value and shows it
// once. A public app has none, and an app has at most MaxClientSecrets that have not expired.
func (s *SSOSettings) IssueClientSecret(by value.AccountID, id value.ClientSecretID, name value.ClientSecretName, lifetime value.ClientSecretLifetime, hash value.ClientSecretHash, now time.Time) (*ClientSecret, error) {
	switch {
	case by.IsZero():
		return nil, value.ErrInvalidAccountID
	case id.IsZero():
		return nil, value.ErrInvalidClientSecretID
	case s.clientType != value.Confidential:
		return nil, ErrPublicClientSecret
	}
	working := 0
	for _, c := range s.clientSecrets {
		if !c.IsExpired(now) {
			working++
		}
	}
	if working >= MaxClientSecrets {
		return nil, ErrTooManyClientSecrets
	}
	c := &ClientSecret{
		id: id, name: name, hash: hash, active: true,
		createdBy: by, createdAt: now, expiresAt: lifetime.ExpiresAt(now),
	}
	s.clientSecrets = append(s.clientSecrets, c)
	s.events = append(s.events, ClientSecretIssued{By: by, App: s.app, ClientSecret: id, Name: c.name, ExpiresAt: c.expiresAt})
	return c, nil
}

// SetClientSecretActive turns a client_secret on or off; one already so is left as it is.
func (s *SSOSettings) SetClientSecretActive(by value.AccountID, id value.ClientSecretID, active bool) (*ClientSecret, error) {
	if by.IsZero() {
		return nil, value.ErrInvalidAccountID
	}
	c, ok := s.ClientSecret(id)
	if !ok {
		return nil, ErrClientSecretNotFound
	}
	if c.active == active {
		return c, nil
	}
	c.active = active
	s.events = append(s.events, ClientSecretActiveSet{By: by, App: s.app, ClientSecret: id, Name: c.name, Active: active})
	return c, nil
}

func (s *SSOSettings) RemoveClientSecret(by value.AccountID, id value.ClientSecretID) error {
	if by.IsZero() {
		return value.ErrInvalidAccountID
	}
	c, ok := s.ClientSecret(id)
	if !ok {
		return ErrClientSecretNotFound
	}
	s.clientSecrets = slices.DeleteFunc(s.clientSecrets, func(other *ClientSecret) bool { return other == c })
	s.events = append(s.events, ClientSecretRemoved{By: by, App: s.app, ClientSecret: id, Name: c.name})
	return nil
}

func (s *SSOSettings) Version() int64 { return s.version }

func (s *SSOSettings) CreatedAt() time.Time { return s.createdAt }

func (s *SSOSettings) UpdatedAt() time.Time { return s.updatedAt }

// Events are the changes made since the settings were created or restored.
func (s *SSOSettings) Events() []Event { return slices.Clone(s.events) }
