package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// ChangeItemUsecase: a manager of the owning group changes how an item is used (PATCH
// /api/v3/secrets/{id}). Widening it to shown (③) is theirs to decide (ADR-016 §5).
type ChangeItemUsecase struct{ deps ChangeItemDeps }

type ChangeItemDeps struct {
	ItemRepository domain.ItemRepository
	GroupPort      port.GroupPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ChangeItemInput struct {
	Actor  principal.Principal
	ItemID string // from the path
	Usage  string
}

type ChangeItemOutput struct {
	Item *domain.Item
}

func NewChangeItemUsecase(deps ChangeItemDeps) *ChangeItemUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ChangeItemUsecase{deps: deps}
}

func (u *ChangeItemUsecase) Run(ctx context.Context, in ChangeItemInput) (_ ChangeItemOutput, err error) {
	defer derrors.Wrap(&err, "vault.ChangeItemUsecase.Run")
	usage, err := domain.ValidateUsage(in.Usage)
	if err != nil {
		return ChangeItemOutput{}, err
	}
	id, err := domain.NewItemID(in.ItemID)
	if err != nil {
		return ChangeItemOutput{}, domain.ErrItemNotFound
	}
	var changed *domain.Item
	err = u.deps.ItemRepository.Update(ctx, id, func(ctx context.Context, item *domain.Item) error {
		by, err := mayChange(ctx, u.deps.GroupPort, in.Actor, item, port.Manager, ErrNotAllowedChangeItem, actionUpdateItem)
		if err != nil {
			return err
		}
		changed = item
		item.ChangeUsage(by, usage, u.deps.Now())
		return nil
	})
	return ChangeItemOutput{Item: changed}, err
}
