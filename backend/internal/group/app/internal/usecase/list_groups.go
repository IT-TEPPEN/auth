package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// ListGroupsUsecase: a person lists the groups they are in; an administrator lists every group, to
// restore those left without a manager (GET /api/v3/groups).
type ListGroupsUsecase struct{ deps ListGroupsDeps }

type ListGroupsDeps struct {
	GroupRepository domain.GroupRepository
}

type ListGroupsInput struct {
	Actor principal.Principal
}

type ListGroupsOutput struct {
	Groups []*domain.Group // oldest first
}

func NewListGroupsUsecase(deps ListGroupsDeps) *ListGroupsUsecase {
	return &ListGroupsUsecase{deps: deps}
}

func (u *ListGroupsUsecase) Run(ctx context.Context, in ListGroupsInput) (_ ListGroupsOutput, err error) {
	defer derrors.Wrap(&err, "group.ListGroupsUsecase.Run")
	var groups []*domain.Group
	if in.Actor.IsAdmin() {
		groups, err = u.deps.GroupRepository.List(ctx)
	} else {
		account, accountErr := domain.NewAccountID(in.Actor.AccountID())
		if accountErr != nil {
			return ListGroupsOutput{}, accountErr
		}
		groups, err = u.deps.GroupRepository.ListOf(ctx, account)
	}
	if err != nil {
		return ListGroupsOutput{}, err
	}
	return ListGroupsOutput{Groups: groups}, nil
}
