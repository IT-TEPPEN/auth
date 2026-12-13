package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ListAccountsByIDUsecase reads accounts whatever their status, with or without a profile: the
// audit log names every account it records.
type ListAccountsByIDUsecase struct{ deps ListAccountsByIDDeps }

type ListAccountsByIDDeps struct {
	AccountRepository domain.AccountRepository
}

type ListAccountsByIDInput struct {
	// Invalid and unknown IDs are left out of the output.
	AccountIDs []int64
}

type ListAccountsByIDOutput struct {
	Accounts []*domain.Account
}

func NewListAccountsByIDUsecase(deps ListAccountsByIDDeps) *ListAccountsByIDUsecase {
	return &ListAccountsByIDUsecase{deps: deps}
}

func (u *ListAccountsByIDUsecase) Run(ctx context.Context, input ListAccountsByIDInput) (_ ListAccountsByIDOutput, err error) {
	defer derrors.Wrap(&err, "account.ListAccountsByIDUsecase.Run")
	filter := domain.UserFilter{WithoutProfile: true}
	for _, raw := range input.AccountIDs {
		if id, err := domain.NewID(raw); err == nil {
			filter.IDs = append(filter.IDs, id)
		}
	}
	if len(filter.IDs) == 0 {
		return ListAccountsByIDOutput{}, nil
	}
	accounts, err := u.deps.AccountRepository.List(ctx, filter)
	if err != nil {
		return ListAccountsByIDOutput{}, err
	}
	return ListAccountsByIDOutput{Accounts: accounts}, nil
}
