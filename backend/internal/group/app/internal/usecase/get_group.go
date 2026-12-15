package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// GetGroupUsecase: a person in the group, or an administrator, reads it (GET /api/v3/groups/{id}).
type GetGroupUsecase struct{ deps GetGroupDeps }

type GetGroupDeps struct {
	GroupRepository domain.GroupRepository
}

type GetGroupInput struct {
	Actor   principal.Principal
	GroupID string // from the path
}

type GetGroupOutput struct {
	Group *domain.Group
}

func NewGetGroupUsecase(deps GetGroupDeps) *GetGroupUsecase { return &GetGroupUsecase{deps: deps} }

func (u *GetGroupUsecase) Run(ctx context.Context, in GetGroupInput) (_ GetGroupOutput, err error) {
	defer derrors.Wrap(&err, "group.GetGroupUsecase.Run")
	id, err := domain.NewGroupID(in.GroupID)
	if err != nil {
		return GetGroupOutput{}, domain.ErrGroupNotFound
	}
	group, err := u.deps.GroupRepository.Find(ctx, id)
	if err != nil {
		return GetGroupOutput{}, err
	}
	if group == nil {
		return GetGroupOutput{}, domain.ErrGroupNotFound
	}
	if !canRead(in.Actor, group) {
		return GetGroupOutput{}, audit.Deny(ErrNotAllowedReadGroup, actionReadGroup, groupTarget(id))
	}
	return GetGroupOutput{Group: group}, nil
}
