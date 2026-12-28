package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// FindGroupOfSystemUserInternalUsecase: another context asks which group a system user is in (the vault
// context, to decide which secret items it may take out, ADR-016 §7). It checks no permission: the
// caller does.
type FindGroupOfSystemUserInternalUsecase struct {
	deps FindGroupOfSystemUserInternalDeps
}

type FindGroupOfSystemUserInternalDeps struct {
	GroupRepository domain.GroupRepository
}

type FindGroupOfSystemUserInternalInput struct {
	SystemUserID string
}

type FindGroupOfSystemUserInternalOutput struct {
	Group *domain.Group // nil if the system user is in no group
}

func NewFindGroupOfSystemUserInternalUsecase(deps FindGroupOfSystemUserInternalDeps) *FindGroupOfSystemUserInternalUsecase {
	return &FindGroupOfSystemUserInternalUsecase{deps: deps}
}

func (u *FindGroupOfSystemUserInternalUsecase) Run(ctx context.Context, in FindGroupOfSystemUserInternalInput) (_ FindGroupOfSystemUserInternalOutput, err error) {
	defer derrors.Wrap(&err, "group.FindGroupOfSystemUserInternalUsecase.Run")
	systemUser, err := domain.NewSystemUserID(in.SystemUserID)
	if err != nil {
		return FindGroupOfSystemUserInternalOutput{}, err
	}
	group, err := u.deps.GroupRepository.FindOfSystemUser(ctx, systemUser)
	return FindGroupOfSystemUserInternalOutput{Group: group}, err
}
