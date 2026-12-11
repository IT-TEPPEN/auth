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
	// Find returns nil if the site does not exist.
	Find(ctx context.Context, id value.ID) (*model.Site, error)
	// FindByURL returns the first site with the URL, or nil.
	FindByURL(ctx context.Context, url value.URL) (*model.Site, error)
	Create(ctx context.Context, s *model.Site) error
	Delete(ctx context.Context, id value.ID) error
}
