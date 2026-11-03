// Package model holds the site entity. It may import only value.
package model

import "github.com/IT-TEPPEN/auth/internal/site/domain/internal/value"

// Site is an external site registered by an admin. The server fetches pages only from
// registered sites, so that a user cannot make it request an arbitrary URL; the port that
// fetches pages takes a *Site, never a plain URL.
//
// Sites share no rule (the Python version even allows the same URL twice), so each site is its own aggregate.
type Site struct {
	id  value.ID
	url value.URL
}

func NewSite(id value.ID, url value.URL) (*Site, error) {
	if id.IsZero() {
		return nil, value.ErrInvalidID
	}
	if url.IsZero() {
		return nil, value.ErrInvalidURL
	}
	return &Site{id: id, url: url}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreSite(id value.ID, url value.URL) *Site { return &Site{id: id, url: url} }

func (s *Site) ID() value.ID { return s.id }

func (s *Site) URL() value.URL { return s.url }
