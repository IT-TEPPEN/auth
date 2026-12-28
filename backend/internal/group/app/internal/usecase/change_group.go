package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// ChangeGroupUsecase: a manager or an administrator changes a group's name or description (PATCH
// /api/v3/groups/{id}), based on the version they read.
type ChangeGroupUsecase struct{ deps ChangeGroupDeps }

type ChangeGroupDeps struct {
	GroupRepository domain.GroupRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ChangeGroupInput struct {
	Actor   principal.Principal
	GroupID string // from the path
	Version int64  // the version the change is based on
	// nil keeps the field as it is.
	Name        *string
	Description *string
}

type ChangeGroupOutput struct {
	Group *domain.Group // after the change
}

func NewChangeGroupUsecase(deps ChangeGroupDeps) *ChangeGroupUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ChangeGroupUsecase{deps: deps}
}

func (u *ChangeGroupUsecase) Run(ctx context.Context, in ChangeGroupInput) (_ ChangeGroupOutput, err error) {
	defer derrors.Wrap(&err, "group.ChangeGroupUsecase.Run")
	change, err := validateGroupChange(in.Name, in.Description)
	if err != nil {
		return ChangeGroupOutput{}, err
	}
	id, err := domain.NewGroupID(in.GroupID)
	if err != nil {
		return ChangeGroupOutput{}, domain.ErrGroupNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return ChangeGroupOutput{}, err
	}
	var changed *domain.Group
	err = u.deps.GroupRepository.Update(ctx, id, func(_ context.Context, group *domain.Group) error {
		if !canManage(in.Actor, group) {
			return audit.Deny(ErrNotAllowedChangeGroup, actionUpdateGroup, groupTarget(id))
		}
		changed = group
		return group.Change(by, in.Version, change, u.deps.Now())
	})
	if err != nil {
		return ChangeGroupOutput{}, err
	}
	return ChangeGroupOutput{Group: changed}, nil
}
