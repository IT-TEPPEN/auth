package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// FindGroupUsecase: another context reads a group and who is in it (the vault context, to decide who
// may use the group's secret items, ADR-016 §1). It checks no permission: the caller does.
type FindGroupUsecase struct{ deps FindGroupDeps }

type FindGroupDeps struct {
	GroupRepository domain.GroupRepository
}

type FindGroupInput struct {
	GroupID string
}

type FindGroupOutput struct {
	Group *domain.Group // nil if there is no such group
}

func NewFindGroupUsecase(deps FindGroupDeps) *FindGroupUsecase { return &FindGroupUsecase{deps: deps} }

func (u *FindGroupUsecase) Run(ctx context.Context, in FindGroupInput) (_ FindGroupOutput, err error) {
	defer derrors.Wrap(&err, "group.FindGroupUsecase.Run")
	id, err := domain.NewGroupID(in.GroupID)
	if err != nil {
		return FindGroupOutput{}, nil
	}
	group, err := u.deps.GroupRepository.Find(ctx, id)
	return FindGroupOutput{Group: group}, err
}
