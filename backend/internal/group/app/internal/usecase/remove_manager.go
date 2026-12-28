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

// RemoveManagerUsecase: a manager or an administrator leaves a manager a member who does not
// manage the group (DELETE /api/v3/groups/{id}/managers/{account_id}), as long as an active manager
// is left.
type RemoveManagerUsecase struct{ deps RemoveManagerDeps }

type RemoveManagerDeps struct {
	GroupRepository   domain.GroupRepository
	AccountStatusPort port.AccountStatusPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RemoveManagerInput struct {
	Actor     principal.Principal
	GroupID   string // from the path
	AccountID int64  // of the person added or taken off
}

type RemoveManagerOutput struct {
	Group *domain.Group // after the change
}

func NewRemoveManagerUsecase(deps RemoveManagerDeps) *RemoveManagerUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RemoveManagerUsecase{deps: deps}
}

func (u *RemoveManagerUsecase) Run(ctx context.Context, in RemoveManagerInput) (_ RemoveManagerOutput, err error) {
	defer derrors.Wrap(&err, "group.RemoveManagerUsecase.Run")
	id, by, err := changeTarget(in.Actor, in.GroupID)
	if err != nil {
		return RemoveManagerOutput{}, err
	}
	details := map[string]any{"account_id": in.AccountID}
	var changed *domain.Group
	err = u.deps.GroupRepository.Update(ctx, id, func(ctx context.Context, group *domain.Group) error {
		if !canManage(in.Actor, group) {
			return audit.DenyWith(ErrNotAllowedChangeGroup, actionRemoveManager, groupTarget(id), details)
		}
		changed = group
		account, err := domain.NewAccountID(in.AccountID)
		if err != nil {
			return domain.ErrNotManager
		}
		if err := group.RemoveManager(by, account, u.deps.Now()); err != nil {
			return err
		}
		return mustKeepActiveManager(ctx, u.deps.AccountStatusPort, group)
	})
	if err != nil {
		return RemoveManagerOutput{}, err
	}
	return RemoveManagerOutput{Group: changed}, nil
}
