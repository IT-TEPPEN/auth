package model

import "github.com/IT-TEPPEN/auth/internal/site/domain/internal/value"

// Event is a change to a site.
type Event interface{ siteEvent() }

type SiteCreated struct {
	By   value.AccountID
	Site value.ID
	URL  value.URL
}

type SiteDeleted struct {
	By   value.AccountID
	Site value.ID
	URL  value.URL
}

func (SiteCreated) siteEvent() {}
func (SiteDeleted) siteEvent() {}
