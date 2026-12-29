package model

import (
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

// OfflineAccessLifetime: offline_access is allowed for a year from the consent screen; then the
// person sees it again (ADR-027 §6).
const OfflineAccessLifetime = 365 * 24 * time.Hour

var offlineAccess = value.RestoreAPIScope(value.SelfAPIID.String(), value.OfflineAccess.String())

// Consent is what a person allowed an app to receive on their behalf on the consent screen
// (ADR-026 §5): one per person and app. Allowing more scopes adds them; a scope of one API is not the
// scope of the same name of another. offline_access is kept apart,
// with when it was allowed, because it lasts OfflineAccessLifetime.
type Consent struct {
	id                   value.ConsentID
	scopes               []value.APIScope // sorted, without offline_access
	offlineAccessGivenAt time.Time
	updatedAt            time.Time
	events               []Event
}

// NoConsent is the consent of a person who has allowed the app nothing yet.
func NoConsent(id value.ConsentID) *Consent { return &Consent{id: id} }

type ConsentSnapshot struct {
	ID                   value.ConsentID
	Scopes               []value.APIScope
	OfflineAccessGivenAt time.Time
	UpdatedAt            time.Time
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreConsent(s ConsentSnapshot) *Consent {
	c := &Consent{id: s.ID, scopes: slices.Clone(s.Scopes), offlineAccessGivenAt: s.OfflineAccessGivenAt, updatedAt: s.UpdatedAt}
	slices.SortFunc(c.scopes, value.APIScope.Compare)
	return c
}

// Give adds the scopes the person allowed now; it changes nothing if they had allowed them all.
// offline_access, allowed again, lasts from now.
func (c *Consent) Give(scopes []value.APIScope, now time.Time) {
	var added []value.APIScope
	for _, s := range scopes {
		switch {
		case s.IsOfflineAccess():
			if !slices.Contains(added, s) {
				added = append(added, s)
			}
		case !slices.Contains(c.scopes, s) && !slices.Contains(added, s):
			added = append(added, s)
			c.scopes = append(c.scopes, s)
		}
	}
	if len(added) == 0 {
		return
	}
	if slices.Contains(added, offlineAccess) {
		c.offlineAccessGivenAt = now
	}
	slices.SortFunc(added, value.APIScope.Compare)
	slices.SortFunc(c.scopes, value.APIScope.Compare)
	c.updatedAt = now
	c.events = append(c.events, ConsentGiven{Account: c.id.Account(), App: c.id.App(), Added: added, Scopes: c.Scopes()})
}

// Revoke takes back everything the person allowed; it changes nothing if they had allowed nothing.
func (c *Consent) Revoke(now time.Time) {
	if c.IsEmpty() {
		return
	}
	revoked := c.Scopes()
	if !c.offlineAccessGivenAt.IsZero() {
		revoked = append(revoked, offlineAccess)
		slices.SortFunc(revoked, value.APIScope.Compare)
	}
	c.scopes, c.offlineAccessGivenAt, c.updatedAt = nil, time.Time{}, now
	c.events = append(c.events, ConsentRevoked{Account: c.id.Account(), App: c.id.App(), Scopes: revoked})
}

// IsEmpty: the person allows the app nothing.
func (c *Consent) IsEmpty() bool { return len(c.scopes) == 0 && c.offlineAccessGivenAt.IsZero() }

// ScopesAt are what the person allows the app at now, sorted; offline_access among them while it
// lasts.
func (c *Consent) ScopesAt(now time.Time) []value.APIScope {
	scopes := c.Scopes()
	if c.Covers([]value.APIScope{offlineAccess}, now) {
		scopes = append(scopes, offlineAccess)
		slices.SortFunc(scopes, value.APIScope.Compare)
	}
	return scopes
}

// Covers: the person has allowed the app every one of the scopes; offline_access within
// OfflineAccessLifetime.
func (c *Consent) Covers(scopes []value.APIScope, now time.Time) bool {
	for _, s := range scopes {
		if s.IsOfflineAccess() {
			if c.offlineAccessGivenAt.IsZero() || !now.Before(c.offlineAccessGivenAt.Add(OfflineAccessLifetime)) {
				return false
			}
		} else if !slices.Contains(c.scopes, s) {
			return false
		}
	}
	return true
}

func (c *Consent) ID() value.ConsentID { return c.id }

// Scopes are sorted by API, then by name, without offline_access.
func (c *Consent) Scopes() []value.APIScope { return slices.Clone(c.scopes) }

// OfflineAccessGivenAt is when the person last allowed offline_access; zero if never.
func (c *Consent) OfflineAccessGivenAt() time.Time { return c.offlineAccessGivenAt }

// UpdatedAt is when the person last allowed a scope; zero if they have allowed none.
func (c *Consent) UpdatedAt() time.Time { return c.updatedAt }

func (c *Consent) Events() []Event { return slices.Clone(c.events) }
