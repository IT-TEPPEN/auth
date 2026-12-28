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

// AddManagerUsecase: a manager or an administrator makes a person a manager of a group, and a
// member if they are not one (POST /api/v3/groups/{id}/managers). The account must exist and not be
// deactivated.
type AddManagerUsecase struct{ deps AddManagerDeps }

type AddManagerDeps struct {
	GroupRepository   domain.GroupRepository
	AccountStatusPort port.AccountStatusPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type AddManagerInput struct {
	Actor     principal.Principal
	GroupID   string // from the path
	AccountID int64  // of the person added or taken off
}

type AddManagerOutput struct {
	Group *domain.Group // after the change
}

func NewAddManagerUsecase(deps AddManagerDeps) *AddManagerUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &AddManagerUsecase{deps: deps}
}

func (u *AddManagerUsecase) Run(ctx context.Context, in AddManagerInput) (_ AddManagerOutput, err error) {
	defer derrors.Wrap(&err, "group.AddManagerUsecase.Run")
	id, by, err := changeTarget(in.Actor, in.GroupID)
	if err != nil {
		return AddManagerOutput{}, err
	}
	details := map[string]any{"account_id": in.AccountID}
	var changed *domain.Group
	err = u.deps.GroupRepository.Update(ctx, id, func(ctx context.Context, group *domain.Group) error {
		if !canManage(in.Actor, group) {
			return audit.DenyWith(ErrNotAllowedChangeGroup, actionAddManager, groupTarget(id), details)
		}
		changed = group
		account, err := mustBeActive(ctx, u.deps.AccountStatusPort, in.AccountID)
		if err != nil {
			return err
		}
		return group.AddManager(by, account, u.deps.Now())
	})
	if err != nil {
		return AddManagerOutput{}, err
	}
	return AddManagerOutput{Group: changed}, nil
}
