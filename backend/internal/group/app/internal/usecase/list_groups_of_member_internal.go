package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ListGroupsOfMemberInternalUsecase: another context asks which groups an account is a member of,
// managers included (the vault context, to decide whose secret items they may use, ADR-016 §1). Unlike
// ListGroupsUsecase, which is what the screen shows, its answer decides permissions: an administrator
// gets only their own groups too.
type ListGroupsOfMemberInternalUsecase struct {
	deps ListGroupsOfMemberInternalDeps
}

type ListGroupsOfMemberInternalDeps struct {
	GroupRepository domain.GroupRepository
}

type ListGroupsOfMemberInternalInput struct {
	AccountID int64
}

type ListGroupsOfMemberInternalOutput struct {
	Groups []*domain.Group // oldest first
}

func NewListGroupsOfMemberInternalUsecase(deps ListGroupsOfMemberInternalDeps) *ListGroupsOfMemberInternalUsecase {
	return &ListGroupsOfMemberInternalUsecase{deps: deps}
}

func (u *ListGroupsOfMemberInternalUsecase) Run(ctx context.Context, in ListGroupsOfMemberInternalInput) (_ ListGroupsOfMemberInternalOutput, err error) {
	defer derrors.Wrap(&err, "group.ListGroupsOfMemberInternalUsecase.Run")
	account, err := domain.NewAccountID(in.AccountID)
	if err != nil {
		return ListGroupsOfMemberInternalOutput{}, err
	}
	groups, err := u.deps.GroupRepository.ListOf(ctx, account)
	return ListGroupsOfMemberInternalOutput{Groups: groups}, err
}
