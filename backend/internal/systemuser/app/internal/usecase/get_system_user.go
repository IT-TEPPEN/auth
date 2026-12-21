package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// GetSystemUserUsecase: anyone signed in reads a system user (GET /api/v3/system-users/{id}); the
// group context reads its managers. Deleted system users are returned too.
type GetSystemUserUsecase struct{ deps GetSystemUserDeps }

type GetSystemUserDeps struct {
	SystemUserRepository domain.SystemUserRepository
}

type GetSystemUserInput struct {
	SystemUserID string
}

type GetSystemUserOutput struct {
	SystemUser *domain.SystemUser
}

func NewGetSystemUserUsecase(deps GetSystemUserDeps) *GetSystemUserUsecase {
	return &GetSystemUserUsecase{deps: deps}
}

func (u *GetSystemUserUsecase) Run(ctx context.Context, input GetSystemUserInput) (_ GetSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.GetSystemUserUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return GetSystemUserOutput{}, ErrNotFound
	}
	systemUser, err := u.deps.SystemUserRepository.Find(ctx, id)
	if err != nil {
		return GetSystemUserOutput{}, err
	}
	if systemUser == nil {
		return GetSystemUserOutput{}, ErrNotFound
	}
	return GetSystemUserOutput{SystemUser: systemUser}, nil
}
