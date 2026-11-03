// Package repository defines the organization repository (implemented in organization/infra).
// It may import only value and model.
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/value"
)

// Repository loads and saves the whole hierarchy (the aggregate, see ADR-009).
type Repository interface {
	NextID(ctx context.Context) (value.ID, error)
	// Load returns every organization that is not deleted.
	Load(ctx context.Context) (*model.Hierarchy, error)
	// Save stores the hierarchy's pending changes.
	// A sibling with the same name (caught by the database) is model.ErrDuplicateName.
	Save(ctx context.Context, h *model.Hierarchy) error
}
