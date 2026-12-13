package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// GetAccountUsecase reads an account for the other contexts: session builds token claims from it,
// systemuser checks that a manager is active.
type GetAccountUsecase struct{ deps GetAccountDeps }

type GetAccountDeps struct {
	AccountRepository domain.AccountRepository
}

type GetAccountInput struct {
	AccountID int64
}

type GetAccountOutput struct {
	// Account is nil if not found. Deleted accounts are found.
	Account *domain.Account
}

func NewGetAccountUsecase(deps GetAccountDeps) *GetAccountUsecase {
	return &GetAccountUsecase{deps: deps}
}

func (u *GetAccountUsecase) Run(ctx context.Context, input GetAccountInput) (_ GetAccountOutput, err error) {
	defer derrors.Wrap(&err, "account.GetAccountUsecase.Run")
	id, err := domain.NewID(input.AccountID)
	if err != nil {
		return GetAccountOutput{}, nil
	}
	a, err := u.deps.AccountRepository.FindByID(ctx, id)
	if err != nil {
		return GetAccountOutput{}, err
	}
	return GetAccountOutput{Account: a}, nil
}
