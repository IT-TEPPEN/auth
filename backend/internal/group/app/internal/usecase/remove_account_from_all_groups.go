package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RemoveAccountFromAllGroupsUsecase: when an admin deletes a user, the account context takes the user
// out of every group (ADR-022 §3), recorded as groups:remove_manager and groups:remove_member. It
// does not keep an active manager: the account context has asked first
// (ListSolelyManagedGroupsUsecase), and a forced deletion leaves such groups to an admin.
type RemoveAccountFromAllGroupsUsecase struct {
	deps RemoveAccountFromAllGroupsDeps
}

type RemoveAccountFromAllGroupsDeps struct {
	GroupRepository domain.GroupRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RemoveAccountFromAllGroupsInput struct {
	Actor     principal.Principal
	AccountID int64 // of the user being deleted
}

type RemoveAccountFromAllGroupsOutput struct {
	GroupIDs []string // the groups it was taken out of
}

func NewRemoveAccountFromAllGroupsUsecase(deps RemoveAccountFromAllGroupsDeps) *RemoveAccountFromAllGroupsUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RemoveAccountFromAllGroupsUsecase{deps: deps}
}

func (u *RemoveAccountFromAllGroupsUsecase) Run(ctx context.Context, in RemoveAccountFromAllGroupsInput) (_ RemoveAccountFromAllGroupsOutput, err error) {
	defer derrors.Wrap(&err, "group.RemoveAccountFromAllGroupsUsecase.Run")
	groupIDs := []string{}
	account, err := domain.NewAccountID(in.AccountID)
	if err != nil {
		return RemoveAccountFromAllGroupsOutput{GroupIDs: groupIDs}, nil
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return RemoveAccountFromAllGroupsOutput{}, err
	}
	groups, err := u.deps.GroupRepository.ListOf(ctx, account)
	if err != nil {
		return RemoveAccountFromAllGroupsOutput{}, err
	}
	details := map[string]any{"account_id": in.AccountID}
	for _, listed := range groups {
		id := listed.ID()
		if err := u.deps.GroupRepository.Update(ctx, id, func(_ context.Context, group *domain.Group) error {
			if !canManage(in.Actor, group) {
				return audit.DenyWith(ErrNotAllowedChangeGroup, actionRemoveMember, groupTarget(id), details)
			}
			group.RemoveDeletedAccount(by, account, u.deps.Now())
			return nil
		}); err != nil {
			return RemoveAccountFromAllGroupsOutput{}, err
		}
		groupIDs = append(groupIDs, id.String())
	}
	return RemoveAccountFromAllGroupsOutput{GroupIDs: groupIDs}, nil
}
