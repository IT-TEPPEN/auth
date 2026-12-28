package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// FindGroupOfSystemUserUsecase: another context asks which group a system user is in (the vault
// context, to decide which secret items it may take out, ADR-016 §7). It checks no permission: the
// caller does.
type FindGroupOfSystemUserUsecase struct{ deps FindGroupOfSystemUserDeps }

type FindGroupOfSystemUserDeps struct {
	GroupRepository domain.GroupRepository
}

type FindGroupOfSystemUserInput struct {
	SystemUserID string
}

type FindGroupOfSystemUserOutput struct {
	Group *domain.Group // nil if the system user is in no group
}

func NewFindGroupOfSystemUserUsecase(deps FindGroupOfSystemUserDeps) *FindGroupOfSystemUserUsecase {
	return &FindGroupOfSystemUserUsecase{deps: deps}
}

func (u *FindGroupOfSystemUserUsecase) Run(ctx context.Context, in FindGroupOfSystemUserInput) (_ FindGroupOfSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "group.FindGroupOfSystemUserUsecase.Run")
	systemUser, err := domain.NewSystemUserID(in.SystemUserID)
	if err != nil {
		return FindGroupOfSystemUserOutput{}, err
	}
	group, err := u.deps.GroupRepository.FindOfSystemUser(ctx, systemUser)
	return FindGroupOfSystemUserOutput{Group: group}, err
}
