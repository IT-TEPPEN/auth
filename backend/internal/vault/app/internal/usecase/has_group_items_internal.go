package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// HasGroupItemsInternalUsecase tells the group context whether a group owns items or is shared some: such a
// group is not deleted (ADR-016 §4, §7).
type HasGroupItemsInternalUsecase struct{ deps HasGroupItemsInternalDeps }

type HasGroupItemsInternalDeps struct {
	ItemRepository domain.ItemRepository
}

type HasGroupItemsInternalInput struct {
	GroupID string
}

type HasGroupItemsInternalOutput struct {
	HasItems bool
}

func NewHasGroupItemsInternalUsecase(deps HasGroupItemsInternalDeps) *HasGroupItemsInternalUsecase {
	return &HasGroupItemsInternalUsecase{deps: deps}
}

func (u *HasGroupItemsInternalUsecase) Run(ctx context.Context, in HasGroupItemsInternalInput) (_ HasGroupItemsInternalOutput, err error) {
	defer derrors.Wrap(&err, "vault.HasGroupItemsInternalUsecase.Run")
	group, err := domain.NewGroupID(in.GroupID)
	if err != nil {
		return HasGroupItemsInternalOutput{}, err
	}
	items, err := u.deps.ItemRepository.ListOwnedOrSharedWith(ctx, []domain.GroupID{group})
	return HasGroupItemsInternalOutput{HasItems: len(items) > 0}, err
}
