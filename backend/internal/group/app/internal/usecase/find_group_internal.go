package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// FindGroupInternalUsecase: another context reads a group and who is in it (the vault context, to
// decide who may use the group's secret items, ADR-016 §1).
type FindGroupInternalUsecase struct{ deps FindGroupInternalDeps }

type FindGroupInternalDeps struct {
	GroupRepository domain.GroupRepository
}

type FindGroupInternalInput struct {
	GroupID string
}

type FindGroupInternalOutput struct {
	Group *domain.Group // nil if there is no such group
}

func NewFindGroupInternalUsecase(deps FindGroupInternalDeps) *FindGroupInternalUsecase {
	return &FindGroupInternalUsecase{deps: deps}
}

func (u *FindGroupInternalUsecase) Run(ctx context.Context, in FindGroupInternalInput) (_ FindGroupInternalOutput, err error) {
	defer derrors.Wrap(&err, "group.FindGroupInternalUsecase.Run")
	id, err := domain.NewGroupID(in.GroupID)
	if err != nil {
		return FindGroupInternalOutput{}, nil
	}
	group, err := u.deps.GroupRepository.Find(ctx, id)
	return FindGroupInternalOutput{Group: group}, err
}
