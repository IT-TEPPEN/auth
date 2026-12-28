package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// GetAccountInternalUsecase reads an account for the other contexts: session builds token claims from it,
// systemuser checks that a manager is active.
type GetAccountInternalUsecase struct{ deps GetAccountInternalDeps }

type GetAccountInternalDeps struct {
	AccountRepository domain.AccountRepository
}

type GetAccountInternalInput struct {
	AccountID int64
}

type GetAccountInternalOutput struct {
	// Account is nil if not found. Deleted accounts are found.
	Account *domain.Account
}

func NewGetAccountInternalUsecase(deps GetAccountInternalDeps) *GetAccountInternalUsecase {
	return &GetAccountInternalUsecase{deps: deps}
}

func (u *GetAccountInternalUsecase) Run(ctx context.Context, input GetAccountInternalInput) (_ GetAccountInternalOutput, err error) {
	defer derrors.Wrap(&err, "account.GetAccountInternalUsecase.Run")
	id, err := domain.NewID(input.AccountID)
	if err != nil {
		return GetAccountInternalOutput{}, nil
	}
	a, err := u.deps.AccountRepository.FindByID(ctx, id)
	if err != nil {
		return GetAccountInternalOutput{}, err
	}
	return GetAccountInternalOutput{Account: a}, nil
}
