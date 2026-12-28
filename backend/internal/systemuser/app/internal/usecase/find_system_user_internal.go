package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// FindSystemUserInternalUsecase: another context reads a system user (the group context its managers).
// Deleted system users are returned too.
type FindSystemUserInternalUsecase struct{ deps FindSystemUserInternalDeps }

type FindSystemUserInternalDeps struct {
	SystemUserRepository domain.SystemUserRepository
}

type FindSystemUserInternalInput struct {
	SystemUserID string
}

type FindSystemUserInternalOutput struct {
	SystemUser *domain.SystemUser
}

func NewFindSystemUserInternalUsecase(deps FindSystemUserInternalDeps) *FindSystemUserInternalUsecase {
	return &FindSystemUserInternalUsecase{deps: deps}
}

func (u *FindSystemUserInternalUsecase) Run(ctx context.Context, input FindSystemUserInternalInput) (_ FindSystemUserInternalOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.FindSystemUserInternalUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return FindSystemUserInternalOutput{}, ErrNotFound
	}
	systemUser, err := u.deps.SystemUserRepository.Find(ctx, id)
	if err != nil {
		return FindSystemUserInternalOutput{}, err
	}
	if systemUser == nil {
		return FindSystemUserInternalOutput{}, ErrNotFound
	}
	return FindSystemUserInternalOutput{SystemUser: systemUser}, nil
}
