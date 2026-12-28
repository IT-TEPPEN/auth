package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// DeleteGroupUsecase: a manager or an administrator deletes a group for good (DELETE
// /api/v3/groups/{id}, ADR-022 §2). A group that still owns secret items is kept, so that no item is
// left without its group.
type DeleteGroupUsecase struct{ deps DeleteGroupDeps }

type DeleteGroupDeps struct {
	GroupRepository domain.GroupRepository
	SecretItemsPort port.SecretItemsPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type DeleteGroupInput struct {
	Actor   principal.Principal
	GroupID string // from the path
}

func NewDeleteGroupUsecase(deps DeleteGroupDeps) *DeleteGroupUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &DeleteGroupUsecase{deps: deps}
}

func (u *DeleteGroupUsecase) Run(ctx context.Context, in DeleteGroupInput) (err error) {
	defer derrors.Wrap(&err, "group.DeleteGroupUsecase.Run")
	id, err := domain.NewGroupID(in.GroupID)
	if err != nil {
		return domain.ErrGroupNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return err
	}
	return u.deps.GroupRepository.Update(ctx, id, func(ctx context.Context, group *domain.Group) error {
		if !canManage(in.Actor, group) {
			return audit.Deny(ErrNotAllowedDeleteGroup, actionDeleteGroup, groupTarget(id))
		}
		hasItems, err := u.deps.SecretItemsPort.HasItems(ctx, id.String())
		if err != nil {
			return err
		}
		if hasItems {
			return ErrGroupHasItems
		}
		return group.Delete(by, u.deps.Now())
	})
}
