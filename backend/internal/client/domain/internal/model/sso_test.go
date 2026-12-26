package model

import (
	"errors"
	"slices"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

func ssoValues(t *testing.T, clientType string, redirectURIs ...string) value.SSOValues {
	t.Helper()
	values, err := value.ValidateSSO(value.SSOInput{ClientType: clientType, RedirectURIs: redirectURIs, PostLogoutRedirectURIs: []string{"https://app.example/"}})
	if err != nil {
		t.Fatal(err)
	}
	return values
}

func TestNewSSOSettings(t *testing.T) {
	app, by := value.RestoreAppID("app-orders01"), mustAccount(t, 7)
	s, err := NewSSOSettings(app, ssoValues(t, "confidential", "http://app.example/cb"), by, value.HTTPSOnly, t0)
	if err != nil {
		t.Fatal(err)
	}
	if s.ID() != app || s.ClientType() != value.Confidential || !slices.Equal(value.RedirectURIStrings(s.RedirectURIs()), []string{"http://app.example/cb"}) ||
		!slices.Equal(value.RedirectURIStrings(s.PostLogoutRedirectURIs()), []string{"https://app.example/"}) ||
		s.Version() != 1 || s.CreatedAt() != t0 || s.UpdatedAt() != t0 {
		t.Errorf("settings = %+v", s)
	}
	created, ok := s.Events()[0].(SSOSettingsCreated)
	if len(s.Events()) != 1 || !ok || created.By != by || created.App != app || created.ClientType != value.Confidential ||
		!slices.Equal(created.RedirectURIs, s.RedirectURIs()) || !slices.Equal(created.PostLogoutRedirectURIs, s.PostLogoutRedirectURIs()) {
		t.Errorf("events = %+v", s.Events())
	}

	for name, tc := range map[string]struct {
		app      value.AppID
		by       value.AccountID
		values   value.SSOValues
		settings value.Schemes
		want     error
	}{
		"no app":                 {value.AppID{}, by, ssoValues(t, "public", "https://app.example/cb"), value.HTTPSOnly, value.ErrInvalidAppID},
		"no account":             {app, value.AccountID{}, ssoValues(t, "public", "https://app.example/cb"), value.HTTPSOnly, value.ErrInvalidAccountID},
		"public with http":       {app, by, ssoValues(t, "public", "https://app.example/cb", "http://app.example/cb"), value.HTTPSOnly, ErrHTTPRedirectForPublic},
		"public, http allowed":   {app, by, ssoValues(t, "public", "http://app.example/cb"), value.HTTPOrHTTPS, nil},
		"public, https":          {app, by, ssoValues(t, "public", "https://app.example/cb"), value.HTTPSOnly, nil},
		"confidential with http": {app, by, ssoValues(t, "confidential", "http://app.example/cb"), value.HTTPSOnly, nil},
	} {
		if _, err := NewSSOSettings(tc.app, tc.values, tc.by, tc.settings, t0); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// A public app's post-logout redirect URIs follow the same rule.
	values := ssoValues(t, "public", "https://app.example/cb")
	values.PostLogoutRedirectURIs = []value.RedirectURI{value.RestoreRedirectURI("http://app.example/")}
	if _, err := NewSSOSettings(app, values, by, value.HTTPSOnly, t0); !errors.Is(err, ErrHTTPRedirectForPublic) {
		t.Errorf("post-logout http: %v", err)
	}
}

func ssoChange(t *testing.T, in value.SSOChangeInput) value.SSOChange {
	t.Helper()
	change, err := value.ValidateSSOChange(in)
	if err != nil {
		t.Fatal(err)
	}
	return change
}

func TestChangeSSOSettings(t *testing.T) {
	app, by := value.RestoreAppID("app-orders01"), mustAccount(t, 8)
	restore := func() *SSOSettings {
		return RestoreSSOSettings(SSOSettingsSnapshot{
			App: app, ClientType: value.Confidential,
			RedirectURIs:           []value.RedirectURI{value.RestoreRedirectURI("http://app.example/cb")},
			PostLogoutRedirectURIs: []value.RedirectURI{value.RestoreRedirectURI("https://app.example/")},
			Version:                3, CreatedAt: t0, UpdatedAt: t0,
		})
	}
	public, confidential := "public", "confidential"
	https := []string{"https://app.example/cb"}

	s := restore()
	if err := s.Change(by, 3, ssoChange(t, value.SSOChangeInput{ClientType: &public, RedirectURIs: &https}), value.HTTPSOnly, t1); err != nil {
		t.Fatal(err)
	}
	if s.ClientType() != value.Public || !slices.Equal(value.RedirectURIStrings(s.RedirectURIs()), https) ||
		!slices.Equal(value.RedirectURIStrings(s.PostLogoutRedirectURIs()), []string{"https://app.example/"}) ||
		s.Version() != 4 || s.UpdatedAt() != t1 || s.CreatedAt() != t0 {
		t.Errorf("settings = %+v", s)
	}
	changed, ok := s.Events()[0].(SSOSettingsChanged)
	if len(s.Events()) != 1 || !ok || changed.By != by || changed.App != app ||
		changed.ClientTypeBefore != value.Confidential || changed.ClientTypeAfter != value.Public ||
		!slices.Equal(value.RedirectURIStrings(changed.RedirectURIsBefore), []string{"http://app.example/cb"}) ||
		!slices.Equal(value.RedirectURIStrings(changed.RedirectURIsAfter), https) ||
		!slices.Equal(changed.PostLogoutRedirectURIsBefore, changed.PostLogoutRedirectURIsAfter) {
		t.Errorf("events = %+v", s.Events())
	}

	// Nothing changes: no new version, no event.
	s = restore()
	same := []string{"http://app.example/cb"}
	if err := s.Change(by, 3, ssoChange(t, value.SSOChangeInput{ClientType: &confidential, RedirectURIs: &same}), value.HTTPSOnly, t1); err != nil ||
		s.Version() != 3 || len(s.Events()) != 0 || s.UpdatedAt() != t0 {
		t.Errorf("no change: %v, %+v", err, s)
	}

	for name, tc := range map[string]struct {
		by       value.AccountID
		version  int64
		change   value.SSOChangeInput
		settings value.Schemes
		want     error
	}{
		"old version":                 {by, 2, value.SSOChangeInput{RedirectURIs: &https}, value.HTTPSOnly, ErrSSOVersionConflict},
		"no account":                  {value.AccountID{}, 3, value.SSOChangeInput{RedirectURIs: &https}, value.HTTPSOnly, value.ErrInvalidAccountID},
		"public, http left":           {by, 3, value.SSOChangeInput{ClientType: &public}, value.HTTPSOnly, ErrHTTPRedirectForPublic},
		"public, http allowed":        {by, 3, value.SSOChangeInput{ClientType: &public}, value.HTTPOrHTTPS, nil},
		"confidential, http redirect": {by, 3, value.SSOChangeInput{RedirectURIs: &[]string{"http://app.example/other"}}, value.HTTPSOnly, nil},
	} {
		s := restore()
		err := s.Change(tc.by, tc.version, ssoChange(t, tc.change), tc.settings, t1)
		if !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", name, err)
		}
		if err != nil && (s.Version() != 3 || len(s.Events()) != 0 || s.ClientType() != value.Confidential) {
			t.Errorf("%s: refused, but changed: %+v", name, s)
		}
	}
}
