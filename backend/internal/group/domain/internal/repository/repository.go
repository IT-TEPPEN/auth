// Package repository defines the group context's repositories (implemented in group/infra).
// It may import only value and model.
package repository

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/group/domain/internal/model"
	"github.com/IT-TEPPEN/auth/internal/group/domain/internal/value"
)

type GroupRepository interface {
	// NextID makes an ID for a new group.
	NextID(ctx context.Context) (value.GroupID, error)
	// List returns every group, oldest first.
	List(ctx context.Context) ([]*model.Group, error)
	// ListOf returns the groups the account belongs to, oldest first.
	ListOf(ctx context.Context, account value.AccountID) ([]*model.Group, error)
	// Find returns nil if the group does not exist.
	Find(ctx context.Context, id value.GroupID) (*model.Group, error)
	// FindOfSystemUser returns the group the system user is in (one at most, ADR-022 §4), or nil.
	FindOfSystemUser(ctx context.Context, systemUser value.SystemUserID) (*model.Group, error)
	// Create and Update store the group's events with it, in the audit log. Create returns
	// model.ErrDuplicateGroupID if another group has the ID.
	Create(ctx context.Context, group *model.Group) error
	// Update saves what change did (deleting the group if change deleted it), or nothing if change
	// returns an error (Update returns it). It returns model.ErrGroupNotFound without calling change
	// if the group does not exist. Updates of one group run one after another.
	Update(ctx context.Context, id value.GroupID, change func(context.Context, *model.Group) error) error
}
