package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ListGroupsOfMemberUsecase: another context asks which groups an account is a member of, managers
// included (the vault context, to decide whose secret items they may use, ADR-016 §1). Unlike
// ListGroupsUsecase, which is what the screen shows, its answer decides permissions: an administrator
// gets only their own groups too. It checks no permission: the caller does.
type ListGroupsOfMemberUsecase struct{ deps ListGroupsOfMemberDeps }

type ListGroupsOfMemberDeps struct {
	GroupRepository domain.GroupRepository
}

type ListGroupsOfMemberInput struct {
	AccountID int64
}

type ListGroupsOfMemberOutput struct {
	Groups []*domain.Group // oldest first
}

func NewListGroupsOfMemberUsecase(deps ListGroupsOfMemberDeps) *ListGroupsOfMemberUsecase {
	return &ListGroupsOfMemberUsecase{deps: deps}
}

func (u *ListGroupsOfMemberUsecase) Run(ctx context.Context, in ListGroupsOfMemberInput) (_ ListGroupsOfMemberOutput, err error) {
	defer derrors.Wrap(&err, "group.ListGroupsOfMemberUsecase.Run")
	account, err := domain.NewAccountID(in.AccountID)
	if err != nil {
		return ListGroupsOfMemberOutput{}, err
	}
	groups, err := u.deps.GroupRepository.ListOf(ctx, account)
	return ListGroupsOfMemberOutput{Groups: groups}, err
}
