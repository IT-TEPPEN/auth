package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// CreateGroupUsecase: anyone signed in makes a group and becomes its first manager (POST
// /api/v3/groups, ADR-022 §2).
type CreateGroupUsecase struct{ deps CreateGroupDeps }

type CreateGroupDeps struct {
	GroupRepository domain.GroupRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type CreateGroupInput struct {
	Actor       principal.Principal
	Name        string
	Description string
}

type CreateGroupOutput struct {
	Group *domain.Group
}

func NewCreateGroupUsecase(deps CreateGroupDeps) *CreateGroupUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &CreateGroupUsecase{deps: deps}
}

func (u *CreateGroupUsecase) Run(ctx context.Context, in CreateGroupInput) (_ CreateGroupOutput, err error) {
	defer derrors.Wrap(&err, "group.CreateGroupUsecase.Run")
	values, err := validateGroup(in.Name, in.Description)
	if err != nil {
		return CreateGroupOutput{}, err
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return CreateGroupOutput{}, err
	}
	id, err := u.deps.GroupRepository.NextID(ctx)
	if err != nil {
		return CreateGroupOutput{}, err
	}
	group, err := domain.NewGroup(id, values, by, u.deps.Now())
	if err != nil {
		return CreateGroupOutput{}, err
	}
	if err := u.deps.GroupRepository.Create(ctx, group); err != nil {
		return CreateGroupOutput{}, err
	}
	return CreateGroupOutput{Group: group}, nil
}
