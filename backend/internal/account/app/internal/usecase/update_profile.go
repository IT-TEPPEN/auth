package usecase

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// UpdateProfileUsecase: the signed-in user replaces the profile (PATCH /api/users). The
// organization stays.
type UpdateProfileUsecase struct{ deps UpdateProfileDeps }

type UpdateProfileDeps struct {
	AccountRepository         domain.AccountRepository
	OrganizationDirectoryPort port.OrganizationDirectoryPort
}

type UpdateProfileInput struct {
	Actor   principal.Principal
	Profile ProfileInput
}

type UpdateProfileOutput struct {
	User User
}

func NewUpdateProfileUsecase(deps UpdateProfileDeps) *UpdateProfileUsecase {
	return &UpdateProfileUsecase{deps: deps}
}

func (u *UpdateProfileUsecase) Run(ctx context.Context, input UpdateProfileInput) (_ UpdateProfileOutput, err error) {
	defer derrors.Wrap(&err, "account.UpdateProfileUsecase.Run")
	profile, err := domain.NewProfile(input.Profile)
	if err != nil {
		return UpdateProfileOutput{}, err
	}
	id, err := userID(input.Actor.AccountID())
	if err != nil {
		return UpdateProfileOutput{}, err
	}
	var account *domain.Account
	err = u.deps.AccountRepository.Update(ctx, id, func(ctx context.Context, a *domain.Account) error {
		account = a
		if err := checkUser(a); err != nil {
			return err
		}
		return a.UpdateProfile(id, profile)
	})
	if errors.Is(err, domain.ErrAccountNotFound) {
		return UpdateProfileOutput{}, ErrUserNotFound
	}
	if err != nil {
		return UpdateProfileOutput{}, err
	}
	user, err := userOf(ctx, u.deps.OrganizationDirectoryPort, account)
	if err != nil {
		return UpdateProfileOutput{}, err
	}
	return UpdateProfileOutput{User: user}, nil
}
