package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// RemoveAccountFromAllGroupsInternalUsecase: when an admin deletes a user, the account context takes
// the user out of every group (ADR-022 §3), recorded as groups:remove_manager and groups:remove_member.
// It does not keep an active manager: the caller has asked first
// (ListSolelyManagedGroupsInternalUsecase), and a forced deletion leaves such groups to an admin.
type RemoveAccountFromAllGroupsInternalUsecase struct {
	deps RemoveAccountFromAllGroupsInternalDeps
}

type RemoveAccountFromAllGroupsInternalDeps struct {
	GroupRepository domain.GroupRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RemoveAccountFromAllGroupsInternalInput struct {
	ActorID   int64 // of the admin
	AccountID int64 // of the user being deleted
}

type RemoveAccountFromAllGroupsInternalOutput struct {
	GroupIDs []string // the groups it was taken out of
}

func NewRemoveAccountFromAllGroupsInternalUsecase(deps RemoveAccountFromAllGroupsInternalDeps) *RemoveAccountFromAllGroupsInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RemoveAccountFromAllGroupsInternalUsecase{deps: deps}
}

func (u *RemoveAccountFromAllGroupsInternalUsecase) Run(ctx context.Context, in RemoveAccountFromAllGroupsInternalInput) (_ RemoveAccountFromAllGroupsInternalOutput, err error) {
	defer derrors.Wrap(&err, "group.RemoveAccountFromAllGroupsInternalUsecase.Run")
	groupIDs := []string{}
	account, err := domain.NewAccountID(in.AccountID)
	if err != nil {
		return RemoveAccountFromAllGroupsInternalOutput{GroupIDs: groupIDs}, nil
	}
	by, err := domain.NewAccountID(in.ActorID)
	if err != nil {
		return RemoveAccountFromAllGroupsInternalOutput{}, err
	}
	groups, err := u.deps.GroupRepository.ListOf(ctx, account)
	if err != nil {
		return RemoveAccountFromAllGroupsInternalOutput{}, err
	}
	for _, listed := range groups {
		id := listed.ID()
		if err := u.deps.GroupRepository.Update(ctx, id, func(_ context.Context, group *domain.Group) error {
			group.RemoveDeletedAccount(by, account, u.deps.Now())
			return nil
		}); err != nil {
			return RemoveAccountFromAllGroupsInternalOutput{}, err
		}
		groupIDs = append(groupIDs, id.String())
	}
	return RemoveAccountFromAllGroupsInternalOutput{GroupIDs: groupIDs}, nil
}
