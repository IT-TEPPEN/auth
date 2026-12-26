package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// FindSystemUserUsecase: another context reads a system user (the group context its managers). It
// checks no permission: the caller does. Deleted system users are returned too.
type FindSystemUserUsecase struct{ deps FindSystemUserDeps }

type FindSystemUserDeps struct {
	SystemUserRepository domain.SystemUserRepository
}

type FindSystemUserInput struct {
	SystemUserID string
}

type FindSystemUserOutput struct {
	SystemUser *domain.SystemUser
}

func NewFindSystemUserUsecase(deps FindSystemUserDeps) *FindSystemUserUsecase {
	return &FindSystemUserUsecase{deps: deps}
}

func (u *FindSystemUserUsecase) Run(ctx context.Context, input FindSystemUserInput) (_ FindSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.FindSystemUserUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return FindSystemUserOutput{}, ErrNotFound
	}
	systemUser, err := u.deps.SystemUserRepository.Find(ctx, id)
	if err != nil {
		return FindSystemUserOutput{}, err
	}
	if systemUser == nil {
		return FindSystemUserOutput{}, ErrNotFound
	}
	return FindSystemUserOutput{SystemUser: systemUser}, nil
}
