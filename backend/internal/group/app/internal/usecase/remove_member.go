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

// RemoveMemberUsecase: a manager or an administrator takes a person out of a group, and off its
// managers (DELETE /api/v3/groups/{id}/members/{account_id}). Anyone in the group may take
// themselves out, as long as an active manager is left when a manager leaves.
type RemoveMemberUsecase struct{ deps RemoveMemberDeps }

type RemoveMemberDeps struct {
	GroupRepository   domain.GroupRepository
	AccountStatusPort port.AccountStatusPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RemoveMemberInput struct {
	Actor     principal.Principal
	GroupID   string // from the path
	AccountID int64  // of the person added or taken off
}

type RemoveMemberOutput struct {
	Group *domain.Group // after the change
}

func NewRemoveMemberUsecase(deps RemoveMemberDeps) *RemoveMemberUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RemoveMemberUsecase{deps: deps}
}

func (u *RemoveMemberUsecase) Run(ctx context.Context, in RemoveMemberInput) (_ RemoveMemberOutput, err error) {
	defer derrors.Wrap(&err, "group.RemoveMemberUsecase.Run")
	id, by, err := changeTarget(in.Actor, in.GroupID)
	if err != nil {
		return RemoveMemberOutput{}, err
	}
	details := map[string]any{"account_id": in.AccountID}
	var changed *domain.Group
	err = u.deps.GroupRepository.Update(ctx, id, func(ctx context.Context, group *domain.Group) error {
		if !canManage(in.Actor, group) && !isSelf(in.Actor, in.AccountID) {
			return audit.DenyWith(ErrNotAllowedChangeGroup, actionRemoveMember, groupTarget(id), details)
		}
		changed = group
		account, err := domain.NewAccountID(in.AccountID)
		if err != nil {
			return domain.ErrNotMember
		}
		wasManager := group.IsManager(account)
		if err := group.RemoveMember(by, account, u.deps.Now()); err != nil {
			return err
		}
		// Someone who does not manage the group leaves it as it is, even one without an active manager.
		if !wasManager {
			return nil
		}
		return mustKeepActiveManager(ctx, u.deps.AccountStatusPort, group)
	})
	if err != nil {
		return RemoveMemberOutput{}, err
	}
	return RemoveMemberOutput{Group: changed}, nil
}
