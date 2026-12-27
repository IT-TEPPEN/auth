package model

import (
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

func scopeNames(t *testing.T, names ...string) []value.ScopeName {
	t.Helper()
	var scopes []value.ScopeName
	for _, n := range names {
		s, err := value.NewScopeName(n)
		if err != nil {
			t.Fatal(err)
		}
		scopes = append(scopes, s)
	}
	return scopes
}

func TestConsentAddsWhatIsAllowedNow(t *testing.T) {
	app, account := value.RestoreAppID("app_1"), mustAccount(t, 7)
	id, err := value.NewConsentID(app, account)
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	c := NoConsent(id)
	if c.Covers(scopeNames(t, "openid")) || !c.Covers(nil) {
		t.Fatal("no consent covers only nothing")
	}
	c.Give(scopeNames(t, "profile", "openid", "openid"), t0)
	if !c.Covers(scopeNames(t, "openid", "profile")) || c.Covers(scopeNames(t, "openid", "email")) {
		t.Errorf("scopes = %v", c.Scopes())
	}
	t1 := t0.Add(time.Hour)
	c.Give(scopeNames(t, "email", "openid"), t1)
	events := c.Events()
	given, ok := events[1].(ConsentGiven)
	if len(events) != 2 || !ok || given.Account != account || given.App != app ||
		len(given.Added) != 1 || given.Added[0].String() != "email" || len(given.Scopes) != 3 || given.Scopes[0].String() != "email" {
		t.Errorf("events = %+v", events)
	}
	if c.UpdatedAt() != t1 {
		t.Errorf("updated = %v", c.UpdatedAt())
	}
	// Allowing again what is allowed changes nothing.
	c.Give(scopeNames(t, "openid"), t1.Add(time.Hour))
	if len(c.Events()) != 2 || c.UpdatedAt() != t1 {
		t.Errorf("events = %v, updated = %v", c.Events(), c.UpdatedAt())
	}
}
