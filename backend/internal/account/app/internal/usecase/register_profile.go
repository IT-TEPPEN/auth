package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RegisterProfileUsecase: the signed-in user adds the profile after sign-up (POST /api/users).
type RegisterProfileUsecase struct{ deps RegisterProfileDeps }

type RegisterProfileDeps struct {
	AccountRepository         domain.AccountRepository
	OrganizationDirectoryPort port.OrganizationDirectoryPort
}

type RegisterProfileInput struct {
	Actor   principal.Principal
	Profile ProfileInput
}

type RegisterProfileOutput struct {
	User User
}

func NewRegisterProfileUsecase(deps RegisterProfileDeps) *RegisterProfileUsecase {
	return &RegisterProfileUsecase{deps: deps}
}

func (u *RegisterProfileUsecase) Run(ctx context.Context, input RegisterProfileInput) (_ RegisterProfileOutput, err error) {
	defer derrors.Wrap(&err, "account.RegisterProfileUsecase.Run")
	profile, err := domain.NewProfile(input.Profile)
	if err != nil {
		return RegisterProfileOutput{}, err
	}
	id, err := domain.NewID(input.Actor.AccountID())
	if err != nil {
		return RegisterProfileOutput{}, ErrAccountNotFound
	}
	var account *domain.Account
	err = u.deps.AccountRepository.Update(ctx, id, func(ctx context.Context, a *domain.Account) error {
		account = a
		return a.RegisterProfile(id, profile)
	})
	if errors.Is(err, domain.ErrAccountNotFound) {
		return RegisterProfileOutput{}, ErrAccountNotFound
	}
	if err != nil {
		return RegisterProfileOutput{}, err
	}
	user, err := userOf(ctx, u.deps.OrganizationDirectoryPort, account)
	if err != nil {
		return RegisterProfileOutput{}, err
	}
	return RegisterProfileOutput{User: user}, nil
}
