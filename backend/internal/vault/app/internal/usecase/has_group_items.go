package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// HasGroupItemsUsecase tells the group context whether a group owns items or is shared some: such a
// group is not deleted (ADR-016 §4, §7).
type HasGroupItemsUsecase struct{ deps HasGroupItemsDeps }

type HasGroupItemsDeps struct {
	ItemRepository domain.ItemRepository
}

type HasGroupItemsInput struct {
	GroupID string
}

type HasGroupItemsOutput struct {
	HasItems bool
}

func NewHasGroupItemsUsecase(deps HasGroupItemsDeps) *HasGroupItemsUsecase {
	return &HasGroupItemsUsecase{deps: deps}
}

func (u *HasGroupItemsUsecase) Run(ctx context.Context, in HasGroupItemsInput) (_ HasGroupItemsOutput, err error) {
	defer derrors.Wrap(&err, "vault.HasGroupItemsUsecase.Run")
	group, err := domain.NewGroupID(in.GroupID)
	if err != nil {
		return HasGroupItemsOutput{}, err
	}
	items, err := u.deps.ItemRepository.ListOwnedOrSharedWith(ctx, []domain.GroupID{group})
	return HasGroupItemsOutput{HasItems: len(items) > 0}, err
}
