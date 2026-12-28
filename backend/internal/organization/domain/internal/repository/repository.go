// Package repository defines the organization repository (implemented in organization/infra).
// It may import only value and model.
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/organization/domain/internal/value"
)

// OrganizationRepository loads and changes the whole hierarchy (the aggregate, see ADR-009).
type OrganizationRepository interface {
	NextID(ctx context.Context) (value.ID, error)
	// Load returns every organization that is not deleted.
	Load(ctx context.Context) (*model.Hierarchy, error)
	// Update calls change with the latest hierarchy, letting no other change in between, and stores
	// the hierarchy's events with the change, in the audit log. If change fails, nothing is stored.
	// A sibling with the same name (caught by the database) is model.ErrDuplicateName.
	Update(ctx context.Context, change func(context.Context, *model.Hierarchy) error) error
}
