// Package model holds the site entity. It may import only value.
package model

import (
	"errors"
	"slices"

	"github.com/IT-TEPPEN/auth/internal/site/domain/internal/value"
)

var ErrNotFound = errors.New("サイトが見つかりません")

// Site is an external site registered by an admin. The server fetches pages only from
// registered sites, so that a user cannot make it request an arbitrary URL; the port that
// fetches pages takes a *Site, never a plain URL.
//
// Sites share no rule (the same URL may be registered twice), so each site is its own aggregate.
type Site struct {
	id     value.ID
	url    value.URL
	events []Event
}

func NewSite(id value.ID, url value.URL, by value.AccountID) (*Site, error) {
	if id.IsZero() {
		return nil, value.ErrInvalidID
	}
	if url.IsZero() {
		return nil, value.ErrInvalidURL
	}
	return &Site{id: id, url: url, events: []Event{SiteCreated{By: by, Site: id, URL: url}}}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreSite(id value.ID, url value.URL) *Site { return &Site{id: id, url: url} }

func (s *Site) ID() value.ID { return s.id }

func (s *Site) URL() value.URL { return s.url }

// Events are the changes made since the site was created or restored.
func (s *Site) Events() []Event { return slices.Clone(s.events) }

func (s *Site) Delete(by value.AccountID) {
	s.events = append(s.events, SiteDeleted{By: by, Site: s.id, URL: s.url})
}
