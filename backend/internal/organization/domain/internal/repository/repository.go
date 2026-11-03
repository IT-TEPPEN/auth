// Package repository defines the organization repository (implemented in organization/infra).
// It may import only value and model. Deleted organizations are never returned.
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/value"
)

type Repository interface {
	NextID(ctx context.Context) (value.ID, error)
	List(ctx context.Context) ([]*model.Organization, error)
	// Find returns nil if the organization does not exist.
	Find(ctx context.Context, id value.ID) (*model.Organization, error)
	// Ancestors returns the organizations from the top level down to id, or nothing if id does not exist.
	Ancestors(ctx context.Context, id value.ID) ([]*model.Organization, error)
	// Descendants returns id and every organization below it, or nothing if id does not exist.
	Descendants(ctx context.Context, id value.ID) ([]*model.Organization, error)
	Create(ctx context.Context, o *model.Organization) error
	Delete(ctx context.Context, id value.ID) error
}
