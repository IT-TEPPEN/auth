package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// DeleteItemUsecase: a manager of the owning group deletes an item with every version of its
// secret (DELETE /api/v3/secrets/{id}). It cannot be undone.
type DeleteItemUsecase struct{ deps DeleteItemDeps }

type DeleteItemDeps struct {
	ItemRepository domain.ItemRepository
	GroupPort      port.GroupPort
}

type DeleteItemInput struct {
	Actor  principal.Principal
	ItemID string // from the path
}

func NewDeleteItemUsecase(deps DeleteItemDeps) *DeleteItemUsecase {
	return &DeleteItemUsecase{deps: deps}
}

func (u *DeleteItemUsecase) Run(ctx context.Context, in DeleteItemInput) (err error) {
	defer derrors.Wrap(&err, "vault.DeleteItemUsecase.Run")
	id, err := domain.NewItemID(in.ItemID)
	if err != nil {
		return domain.ErrItemNotFound
	}
	return u.deps.ItemRepository.Update(ctx, id, func(ctx context.Context, item *domain.Item) error {
		by, err := mayChange(ctx, u.deps.GroupPort, in.Actor, item, port.Manager, ErrNotAllowedChangeItem, actionDeleteItem)
		if err != nil {
			return err
		}
		item.Delete(by)
		return nil
	})
}
