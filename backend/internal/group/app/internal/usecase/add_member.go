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

// AddMemberUsecase: a manager or an administrator adds a person to a group (POST
// /api/v3/groups/{id}/members). The account must exist and not be deactivated.
type AddMemberUsecase struct{ deps AddMemberDeps }

type AddMemberDeps struct {
	GroupRepository   domain.GroupRepository
	AccountStatusPort port.AccountStatusPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type AddMemberInput struct {
	Actor     principal.Principal
	GroupID   string // from the path
	AccountID int64  // of the person added or taken off
}

type AddMemberOutput struct {
	Group *domain.Group // after the change
}

func NewAddMemberUsecase(deps AddMemberDeps) *AddMemberUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &AddMemberUsecase{deps: deps}
}

func (u *AddMemberUsecase) Run(ctx context.Context, in AddMemberInput) (_ AddMemberOutput, err error) {
	defer derrors.Wrap(&err, "group.AddMemberUsecase.Run")
	id, by, err := changeTarget(in.Actor, in.GroupID)
	if err != nil {
		return AddMemberOutput{}, err
	}
	details := map[string]any{"account_id": in.AccountID}
	var changed *domain.Group
	err = u.deps.GroupRepository.Update(ctx, id, func(ctx context.Context, group *domain.Group) error {
		if !canManage(in.Actor, group) {
			return audit.DenyWith(ErrNotAllowedChangeGroup, actionAddMember, groupTarget(id), details)
		}
		changed = group
		account, err := mustBeActive(ctx, u.deps.AccountStatusPort, in.AccountID)
		if err != nil {
			return err
		}
		return group.AddMember(by, account, u.deps.Now())
	})
	if err != nil {
		return AddMemberOutput{}, err
	}
	return AddMemberOutput{Group: changed}, nil
}
