package model

import (
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

// ownScopes are the auth app's.
func ownScopes(t *testing.T, names ...string) []value.APIScope {
	t.Helper()
	return apiScopes(t, value.SelfAPIID.String(), names...)
}

func apiScopes(t *testing.T, api string, names ...string) []value.APIScope {
	t.Helper()
	var scopes []value.APIScope
	for _, n := range names {
		s, err := value.NewAPIScope(api, n)
		if err != nil {
			t.Fatal(err)
		}
		scopes = append(scopes, s)
	}
	return scopes
}

// Allowing one API's scope does not allow another API's of the same name.
func TestConsentIsForTheScopesOfOneAPI(t *testing.T) {
	id, err := value.NewConsentID(value.RestoreAppID("app_1"), mustAccount(t, 7))
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	expenses, stock := apiScopes(t, "api-expenses", "items:read"), apiScopes(t, "api-stock", "items:read")
	c := NoConsent(id)
	c.Give(expenses, t0)
	if !c.Covers(expenses, t0) || c.Covers(stock, t0) {
		t.Errorf("scopes = %v", c.Scopes())
	}
	c.Give(append(stock, apiScopes(t, "api-stock", "offline_access")...), t0)
	if !c.Covers(append(expenses, stock...), t0) || !c.OfflineAccessGivenAt().IsZero() {
		t.Errorf("scopes = %v, offline_access at %v", c.Scopes(), c.OfflineAccessGivenAt())
	}
}

func TestConsentAddsWhatIsAllowedNow(t *testing.T) {
	app, account := value.RestoreAppID("app_1"), mustAccount(t, 7)
	id, err := value.NewConsentID(app, account)
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	c := NoConsent(id)
	if c.Covers(ownScopes(t, "openid"), t0) || !c.Covers(nil, t0) {
		t.Fatal("no consent covers only nothing")
	}
	c.Give(ownScopes(t, "profile", "openid", "openid"), t0)
	if !c.Covers(ownScopes(t, "openid", "profile"), t0) || c.Covers(ownScopes(t, "openid", "email"), t0) {
		t.Errorf("scopes = %v", c.Scopes())
	}
	t1 := t0.Add(time.Hour)
	c.Give(ownScopes(t, "email", "openid"), t1)
	events := c.Events()
	given, ok := events[1].(ConsentGiven)
	if len(events) != 2 || !ok || given.Account != account || given.App != app ||
		len(given.Added) != 1 || given.Added[0].Name().String() != "email" || len(given.Scopes) != 3 || given.Scopes[0].Name().String() != "email" {
		t.Errorf("events = %+v", events)
	}
	if c.UpdatedAt() != t1 {
		t.Errorf("updated = %v", c.UpdatedAt())
	}
	// Allowing again what is allowed changes nothing.
	c.Give(ownScopes(t, "openid"), t1.Add(time.Hour))
	if len(c.Events()) != 2 || c.UpdatedAt() != t1 {
		t.Errorf("events = %v, updated = %v", c.Events(), c.UpdatedAt())
	}
}

// offline_access lasts a year from the consent screen; allowing it again starts the year anew.
func TestOfflineAccessLastsAYear(t *testing.T) {
	id, err := value.NewConsentID(value.RestoreAppID("app_1"), mustAccount(t, 7))
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	offline := []value.APIScope{offlineAccess}
	c := NoConsent(id)
	if c.Covers(offline, t0) {
		t.Fatal("never allowed")
	}
	c.Give(ownScopes(t, "openid", "offline_access"), t0)
	if !c.Covers(ownScopes(t, "openid", "offline_access"), t0.Add(OfflineAccessLifetime-time.Second)) || c.Covers(offline, t0.Add(OfflineAccessLifetime)) {
		t.Error("a year")
	}
	if got := c.Scopes(); len(got) != 1 || got[0].Name().String() != "openid" {
		t.Errorf("scopes = %v", got)
	}
	later := t0.Add(OfflineAccessLifetime)
	c.Give(ownScopes(t, "openid", "offline_access"), later)
	if !c.Covers(offline, later.Add(time.Hour)) || !c.OfflineAccessGivenAt().Equal(later) {
		t.Error("allowed again")
	}
	events := c.Events()
	if len(events) != 2 {
		t.Fatalf("events = %+v", events)
	}
	if added := events[1].(ConsentGiven).Added; len(added) != 1 || added[0] != offlineAccess {
		t.Errorf("added again = %v", added)
	}
}

func TestRevokingTakesBackEverything(t *testing.T) {
	id, err := value.NewConsentID(value.RestoreAppID("app_1"), mustAccount(t, 7))
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	c := NoConsent(id)
	c.Revoke(t0)
	if len(c.Events()) != 0 {
		t.Fatal("nothing to take back")
	}
	c.Give(ownScopes(t, "openid", "offline_access"), t0)
	if got := c.ScopesAt(t0); len(got) != 2 || got[0] != offlineAccess {
		t.Errorf("scopes = %v", got)
	}
	if got := c.ScopesAt(t0.Add(OfflineAccessLifetime)); len(got) != 1 {
		t.Errorf("scopes after a year = %v", got)
	}
	c.Revoke(t0.Add(time.Hour))
	if !c.IsEmpty() || c.Covers(ownScopes(t, "openid"), t0) || c.Covers([]value.APIScope{offlineAccess}, t0) {
		t.Error("still allowed")
	}
	if revoked, ok := c.Events()[1].(ConsentRevoked); !ok || len(revoked.Scopes) != 2 {
		t.Errorf("events = %+v", c.Events())
	}
}
