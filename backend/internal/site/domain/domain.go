// Package domain is the public entry point of the site context's domain layer.
package domain

import (
	"github.com/IT-TEPPEN/auth/internal/site/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/site/domain/internal/repository"
	"github.com/IT-TEPPEN/auth/internal/site/domain/internal/value"
)

// Value objects (internal/value)

type (
	ID        = value.ID
	URL       = value.URL
	OpenGraph = value.OpenGraph
	AccountID = value.AccountID
)

var (
	ErrInvalidID  = value.ErrInvalidID
	ErrInvalidURL = value.ErrInvalidURL

	ErrInvalidAccountID = value.ErrInvalidAccountID
)

func NewID(v int64) (ID, error) { return value.NewID(v) }

func NewURL(s string) (URL, error) { return value.NewURL(s) }

func NewAccountID(v int64) (AccountID, error) { return value.NewAccountID(v) }

// Entities (internal/model)

type (
	Site        = model.Site
	Event       = model.Event
	SiteCreated = model.SiteCreated
	SiteDeleted = model.SiteDeleted
)

var ErrNotFound = model.ErrNotFound

func NewSite(id ID, url URL, by AccountID) (*Site, error) { return model.NewSite(id, url, by) }

// Persistence. Restore... skips validation; only this context's domain and infra may call it (checked by archtest).

func RestoreID(v int64) ID { return value.RestoreID(v) }

func RestoreURL(s string) URL { return value.RestoreURL(s) }

func RestoreSite(id ID, url URL) *Site { return model.RestoreSite(id, url) }

// Repositories (internal/repository)

type SiteRepository = repository.SiteRepository
