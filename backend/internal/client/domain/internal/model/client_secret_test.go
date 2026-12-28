package model

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

func confidentialSettings(t *testing.T) *SSOSettings {
	t.Helper()
	return RestoreSSOSettings(SSOSettingsSnapshot{
		App: value.RestoreAppID("app-orders01"), ClientType: value.Confidential,
		RedirectURIs: []value.RedirectURI{value.RestoreRedirectURI("https://app.example/cb")},
		Version:      2, CreatedAt: t0, UpdatedAt: t0,
	})
}

func lifetime(t *testing.T, days int64) value.ClientSecretLifetime {
	t.Helper()
	l, err := value.NewClientSecretLifetime(days)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

var production = value.RestoreClientSecretName("本番")

var aHash = value.RestoreClientSecretHash(strings.Repeat("ab", 32))

func TestIssueClientSecret(t *testing.T) {
	s, by := confidentialSettings(t), mustAccount(t, 7)
	id := value.RestoreClientSecretID("cs-first001")
	c, err := s.IssueClientSecret(by, id, production, lifetime(t, 365), aHash, t1)
	if err != nil {
		t.Fatal(err)
	}
	if c.ID() != id || c.Name().String() != "本番" || c.Hash() != aHash || !c.IsActive() || c.CreatedBy() != by ||
		c.CreatedAt() != t1 || !c.ExpiresAt().Equal(t1.AddDate(0, 0, 365)) || c.IsExpired(t1) || !c.IsExpired(c.ExpiresAt()) {
		t.Errorf("client secret = %+v", c)
	}
	if got, ok := s.ClientSecret(id); !ok || got != c || len(s.ClientSecrets()) != 1 {
		t.Errorf("settings hold %+v", s.ClientSecrets())
	}
	// The settings' version is for their own changes, not the client_secrets'.
	if s.Version() != 2 || s.UpdatedAt() != t0 {
		t.Errorf("version %d, updated %v", s.Version(), s.UpdatedAt())
	}
	issued, ok := s.Events()[0].(ClientSecretIssued)
	if len(s.Events()) != 1 || !ok || issued.By != by || issued.App != s.ID() || issued.ClientSecret != id ||
		issued.Name != c.Name() || !issued.ExpiresAt.Equal(c.ExpiresAt()) {
		t.Errorf("events = %+v", s.Events())
	}

	// At most MaxClientSecrets that have not expired.
	s = confidentialSettings(t)
	for i := range MaxClientSecrets {
		days := int64(10)
		if i == 0 {
			days = 1 // expires first
		}
		if _, err := s.IssueClientSecret(by, value.RestoreClientSecretID("cs-n"+string(rune('a'+i))), production, lifetime(t, days), aHash, t0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.IssueClientSecret(by, value.RestoreClientSecretID("cs-more"), production, lifetime(t, 10), aHash, t0); !errors.Is(err, ErrTooManyClientSecrets) {
		t.Errorf("one too many: %v", err)
	}
	if _, err := s.IssueClientSecret(by, value.RestoreClientSecretID("cs-more"), production, lifetime(t, 10), aHash, t0.Add(24*time.Hour)); err != nil {
		t.Errorf("after one expired: %v", err)
	}

	public := RestoreSSOSettings(SSOSettingsSnapshot{App: value.RestoreAppID("app-spa00001"), ClientType: value.Public, Version: 1})
	if _, err := public.IssueClientSecret(by, id, production, lifetime(t, 10), aHash, t0); !errors.Is(err, ErrPublicClientSecret) || len(public.Events()) != 0 {
		t.Errorf("public: %v", err)
	}
	if _, err := confidentialSettings(t).IssueClientSecret(value.AccountID{}, id, production, lifetime(t, 10), aHash, t0); !errors.Is(err, value.ErrInvalidAccountID) {
		t.Errorf("no account: %v", err)
	}
}

func TestSetActiveAndRemoveClientSecret(t *testing.T) {
	by := mustAccount(t, 8)
	id := value.RestoreClientSecretID("cs-first001")
	withSecret := func() *SSOSettings {
		s := confidentialSettings(t)
		if _, err := s.IssueClientSecret(by, id, production, lifetime(t, 10), aHash, t0); err != nil {
			t.Fatal(err)
		}
		return RestoreSSOSettings(SSOSettingsSnapshot{
			App: s.ID(), ClientType: value.Confidential, RedirectURIs: s.RedirectURIs(), Version: 2,
			ClientSecrets: []ClientSecretSnapshot{{ID: id, Name: value.RestoreClientSecretName("本番"), Hash: aHash, Active: true, CreatedBy: by, CreatedAt: t0, ExpiresAt: t1}},
		})
	}

	s := withSecret()
	c, err := s.SetClientSecretActive(by, id, false)
	if err != nil || c.IsActive() {
		t.Fatalf("turn off: %v, %+v", err, c)
	}
	set, ok := s.Events()[0].(ClientSecretActiveSet)
	if len(s.Events()) != 1 || !ok || set.Active || set.ClientSecret != id || set.By != by {
		t.Errorf("events = %+v", s.Events())
	}
	if _, err := s.SetClientSecretActive(by, id, false); err != nil || len(s.Events()) != 1 {
		t.Errorf("already off: %v, %+v", err, s.Events())
	}
	if _, err := s.SetClientSecretActive(by, value.RestoreClientSecretID("cs-unknown"), true); !errors.Is(err, ErrClientSecretNotFound) {
		t.Errorf("unknown: %v", err)
	}

	s = withSecret()
	if err := s.RemoveClientSecret(by, id); err != nil || len(s.ClientSecrets()) != 0 {
		t.Fatalf("remove: %v, %+v", err, s.ClientSecrets())
	}
	if removed, ok := s.Events()[0].(ClientSecretRemoved); !ok || removed.ClientSecret != id || removed.Name.String() != "本番" {
		t.Errorf("events = %+v", s.Events())
	}
	if err := s.RemoveClientSecret(by, id); !errors.Is(err, ErrClientSecretNotFound) {
		t.Errorf("twice: %v", err)
	}

	// Making the app public removes its client_secrets with the change.
	s = withSecret()
	public, https := "public", []string{"https://app.example/cb"}
	if err := s.Change(by, 2, ssoChange(t, ssoChangeSpec{ClientType: &public, RedirectURIs: &https}), value.HTTPSOnly, t1); err != nil {
		t.Fatal(err)
	}
	changed, ok := s.Events()[0].(SSOSettingsChanged)
	if len(s.ClientSecrets()) != 0 || !ok || !slices.Equal(changed.ClientSecretsRemoved, []value.ClientSecretID{id}) {
		t.Errorf("public: %+v, events %+v", s.ClientSecrets(), s.Events())
	}
}

func TestAuthenticatesWithAnActiveClientSecret(t *testing.T) {
	s, by := confidentialSettings(t), mustAccount(t, 7)
	other := value.RestoreClientSecretHash(strings.Repeat("cd", 32))
	if s.Authenticates(value.ClientSecretHash{}, t1) {
		t.Error("a confidential app sends a client_secret")
	}
	id := value.RestoreClientSecretID("cs-first001")
	if _, err := s.IssueClientSecret(by, id, production, lifetime(t, 1), aHash, t1); err != nil {
		t.Fatal(err)
	}
	if !s.Authenticates(aHash, t1) || s.Authenticates(other, t1) {
		t.Error("the client_secret's own hash, and no other, authenticates")
	}
	if s.Authenticates(aHash, t1.Add(24*time.Hour)) {
		t.Error("an expired client_secret authenticates")
	}
	if _, err := s.SetClientSecretActive(by, id, false); err != nil {
		t.Fatal(err)
	}
	if s.Authenticates(aHash, t1) {
		t.Error("a disabled client_secret authenticates")
	}

	public := RestoreSSOSettings(SSOSettingsSnapshot{App: value.RestoreAppID("app-orders01"), ClientType: value.Public})
	if !public.Authenticates(value.ClientSecretHash{}, t1) || public.Authenticates(aHash, t1) {
		t.Error("a public app sends no client_secret")
	}
}
