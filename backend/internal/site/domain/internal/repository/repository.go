// Package repository defines the site repository (implemented in site/infra). It may import only value and model.
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/site/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/site/domain/internal/value"
)

type SiteRepository interface {
	NextID(ctx context.Context) (value.ID, error)
	// List returns the sites ordered by ID.
	List(ctx context.Context) ([]*model.Site, error)
	// FindByURL returns the first site with the URL, or nil.
	FindByURL(ctx context.Context, url value.URL) (*model.Site, error)
	// Create and Delete store the site's events with the change, in the audit log.
	Create(ctx context.Context, site *model.Site) error
	// Delete removes the site after change, or nothing if change returns an error (Delete returns it).
	// It returns model.ErrNotFound without calling change if the site does not exist.
	Delete(ctx context.Context, id value.ID, change func(context.Context, *model.Site) error) error
}
