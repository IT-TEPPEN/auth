package usecase

import (
	"context"
	"slices"

	"github.com/IT-TEPPEN/auth/internal/group/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ListSolelyManagedGroupsInternalUsecase: before deactivating or deleting a user, the account context asks
// which groups would be left without an active manager (ADR-022 §3): those the account manages and
// that have no other manager whose account is active.
type ListSolelyManagedGroupsInternalUsecase struct {
	deps ListSolelyManagedGroupsInternalDeps
}

type ListSolelyManagedGroupsInternalDeps struct {
	GroupRepository   domain.GroupRepository
	AccountStatusPort port.AccountStatusPort
}

type ListSolelyManagedGroupsInternalInput struct {
	AccountID int64 // of the user being deactivated or deleted
}

type ListSolelyManagedGroupsInternalOutput struct {
	Groups []*domain.Group // oldest first
}

func NewListSolelyManagedGroupsInternalUsecase(deps ListSolelyManagedGroupsInternalDeps) *ListSolelyManagedGroupsInternalUsecase {
	return &ListSolelyManagedGroupsInternalUsecase{deps: deps}
}

func (u *ListSolelyManagedGroupsInternalUsecase) Run(ctx context.Context, in ListSolelyManagedGroupsInternalInput) (_ ListSolelyManagedGroupsInternalOutput, err error) {
	defer derrors.Wrap(&err, "group.ListSolelyManagedGroupsInternalUsecase.Run")
	account, err := domain.NewAccountID(in.AccountID)
	if err != nil {
		return ListSolelyManagedGroupsInternalOutput{}, nil
	}
	groups, err := u.deps.GroupRepository.ListOf(ctx, account)
	if err != nil {
		return ListSolelyManagedGroupsInternalOutput{}, err
	}
	var solelyManaged []*domain.Group
	for _, group := range groups {
		if !group.IsManager(account) {
			continue
		}
		// The account itself is left out: its state is what the caller is about to change.
		others := slices.DeleteFunc(group.Managers(), func(m domain.AccountID) bool { return m == account })
		othersActive, err := anyActive(ctx, u.deps.AccountStatusPort, others)
		if err != nil {
			return ListSolelyManagedGroupsInternalOutput{}, err
		}
		if !othersActive {
			solelyManaged = append(solelyManaged, group)
		}
	}
	return ListSolelyManagedGroupsInternalOutput{Groups: solelyManaged}, nil
}
