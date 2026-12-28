package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ListAccountsByIDInternalUsecase reads accounts whatever their status, with or without a profile: the
// audit log names every account it records.
type ListAccountsByIDInternalUsecase struct{ deps ListAccountsByIDInternalDeps }

type ListAccountsByIDInternalDeps struct {
	AccountRepository domain.AccountRepository
}

type ListAccountsByIDInternalInput struct {
	// Invalid and unknown IDs are left out of the output.
	AccountIDs []int64
}

type ListAccountsByIDInternalOutput struct {
	Accounts []*domain.Account
}

func NewListAccountsByIDInternalUsecase(deps ListAccountsByIDInternalDeps) *ListAccountsByIDInternalUsecase {
	return &ListAccountsByIDInternalUsecase{deps: deps}
}

func (u *ListAccountsByIDInternalUsecase) Run(ctx context.Context, input ListAccountsByIDInternalInput) (_ ListAccountsByIDInternalOutput, err error) {
	defer derrors.Wrap(&err, "account.ListAccountsByIDInternalUsecase.Run")
	filter := domain.UserFilter{WithoutProfile: true}
	for _, raw := range input.AccountIDs {
		if id, err := domain.NewID(raw); err == nil {
			filter.IDs = append(filter.IDs, id)
		}
	}
	if len(filter.IDs) == 0 {
		return ListAccountsByIDInternalOutput{}, nil
	}
	accounts, err := u.deps.AccountRepository.List(ctx, filter)
	if err != nil {
		return ListAccountsByIDInternalOutput{}, err
	}
	return ListAccountsByIDInternalOutput{Accounts: accounts}, nil
}
