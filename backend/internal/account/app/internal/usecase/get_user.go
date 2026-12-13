package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// GetUserUsecase reads an account that has a profile (GET /api/users/:id), whatever its status.
type GetUserUsecase struct{ deps GetUserDeps }

type GetUserDeps struct {
	AccountRepository         domain.AccountRepository
	OrganizationDirectoryPort port.OrganizationDirectoryPort
}

type GetUserInput struct {
	UserID int64
}

type GetUserOutput struct {
	User User
}

func NewGetUserUsecase(deps GetUserDeps) *GetUserUsecase {
	return &GetUserUsecase{deps: deps}
}

func (u *GetUserUsecase) Run(ctx context.Context, input GetUserInput) (_ GetUserOutput, err error) {
	defer derrors.Wrap(&err, "account.GetUserUsecase.Run")
	id, err := userID(input.UserID)
	if err != nil {
		return GetUserOutput{}, err
	}
	a, err := u.deps.AccountRepository.FindByID(ctx, id)
	if err != nil {
		return GetUserOutput{}, err
	}
	if a == nil {
		return GetUserOutput{}, ErrUserNotFound
	}
	if err := checkUser(a); err != nil {
		return GetUserOutput{}, err
	}
	user, err := userOf(ctx, u.deps.OrganizationDirectoryPort, a)
	if err != nil {
		return GetUserOutput{}, err
	}
	return GetUserOutput{User: user}, nil
}
