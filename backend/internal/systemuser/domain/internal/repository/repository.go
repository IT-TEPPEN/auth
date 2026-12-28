// Package repository defines the system user repository (implemented in systemuser/infra).
// It may import only value and model.
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/systemuser/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain/internal/value"
)

// SystemUserRepository loads and saves whole aggregates.
type SystemUserRepository interface {
	NextID(ctx context.Context) (value.ID, error)
	// Find returns nil if the system user does not exist.
	Find(ctx context.Context, id value.ID) (*model.SystemUser, error)
	// List returns the matching system users, oldest first.
	List(ctx context.Context, filter value.Filter) ([]*model.SystemUser, error)
	// Create and Update store the system user's events with it, in the audit log. They return
	// model.ErrDuplicateName if another system user of the app that is not deleted has the name.
	Create(ctx context.Context, systemUser *model.SystemUser) error
	// Update saves what change did, or nothing if change returns an error (Update returns it). It returns
	// model.ErrNotFound without calling change if the system user does not exist. Updates of one system
	// user run one after another.
	Update(ctx context.Context, id value.ID, change func(context.Context, *model.SystemUser) error) error
}
