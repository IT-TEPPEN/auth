package model

import (
	"slices"
	"strings"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

// Consent is what a person allowed an app to receive on their behalf on the consent screen
// (ADR-026 §5): one per person and app. Allowing more scopes adds them.
type Consent struct {
	id        value.ConsentID
	scopes    []value.ScopeName // sorted
	updatedAt time.Time
	events    []Event
}

// NoConsent is the consent of a person who has allowed the app nothing yet.
func NoConsent(id value.ConsentID) *Consent { return &Consent{id: id} }

type ConsentSnapshot struct {
	ID        value.ConsentID
	Scopes    []value.ScopeName
	UpdatedAt time.Time
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreConsent(s ConsentSnapshot) *Consent {
	c := &Consent{id: s.ID, scopes: slices.Clone(s.Scopes), updatedAt: s.UpdatedAt}
	slices.SortFunc(c.scopes, compareScopeNames)
	return c
}

// Give adds the scopes the person allowed now; it changes nothing if they had allowed them all.
func (c *Consent) Give(scopes []value.ScopeName, now time.Time) {
	var added []value.ScopeName
	for _, s := range scopes {
		if !slices.Contains(c.scopes, s) && !slices.Contains(added, s) {
			added = append(added, s)
		}
	}
	if len(added) == 0 {
		return
	}
	slices.SortFunc(added, compareScopeNames)
	c.scopes = append(c.scopes, added...)
	slices.SortFunc(c.scopes, compareScopeNames)
	c.updatedAt = now
	c.events = append(c.events, ConsentGiven{Account: c.id.Account(), App: c.id.App(), Added: added, Scopes: slices.Clone(c.scopes)})
}

// Covers: the person has allowed the app every one of the scopes.
func (c *Consent) Covers(scopes []value.ScopeName) bool {
	for _, s := range scopes {
		if !slices.Contains(c.scopes, s) {
			return false
		}
	}
	return true
}

func (c *Consent) ID() value.ConsentID { return c.id }

// Scopes are sorted by name.
func (c *Consent) Scopes() []value.ScopeName { return slices.Clone(c.scopes) }

// UpdatedAt is when the person last allowed a scope; zero if they have allowed none.
func (c *Consent) UpdatedAt() time.Time { return c.updatedAt }

func (c *Consent) Events() []Event { return slices.Clone(c.events) }

func compareScopeNames(a, b value.ScopeName) int { return strings.Compare(a.String(), b.String()) }
