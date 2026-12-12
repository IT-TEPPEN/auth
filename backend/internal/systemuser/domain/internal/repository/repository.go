// Package repository defines the system user repository (implemented in systemuser/infra).
// It may import only value and model.
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/systemuser/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain/internal/value"
)

// SystemUserRepository loads and saves whole aggregates (a system user with all its access keys, expired ones included).
type SystemUserRepository interface {
	NextID(ctx context.Context) (value.ID, error)
	NextAccessKeyID(ctx context.Context) (value.AccessKeyID, error)
	// Find returns nil if the system user does not exist.
	Find(ctx context.Context, id value.ID) (*model.SystemUser, error)
	// FindByAccessKey returns the system user that has a key with the hash (usable or not), or nil.
	FindByAccessKey(ctx context.Context, hash value.AccessKeyHash) (*model.SystemUser, error)
	// List returns the matching system users ordered by ID.
	List(ctx context.Context, filter value.Filter) ([]*model.SystemUser, error)
	// Save returns model.ErrDuplicateName if another system user (deleted ones included) has the name,
	// and model.ErrConflict if the system user changed after it was read.
	Save(ctx context.Context, systemUser *model.SystemUser) error
}
