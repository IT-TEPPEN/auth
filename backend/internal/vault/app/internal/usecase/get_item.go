package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// GetItemUsecase: a member of the owning group or of a group it is shared with, or an
// administrator, reads an item without its secret (GET /api/v3/secrets/{id}, ADR-016 §6).
type GetItemUsecase struct{ deps GetItemDeps }

type GetItemDeps struct {
	ItemRepository domain.ItemRepository
	GroupPort      port.GroupPort
}

type GetItemInput struct {
	Actor  principal.Principal
	ItemID string // from the path
}

type GetItemOutput struct {
	Item *domain.Item
}

func NewGetItemUsecase(deps GetItemDeps) *GetItemUsecase { return &GetItemUsecase{deps: deps} }

func (u *GetItemUsecase) Run(ctx context.Context, in GetItemInput) (_ GetItemOutput, err error) {
	defer derrors.Wrap(&err, "vault.GetItemUsecase.Run")
	id, err := domain.NewItemID(in.ItemID)
	if err != nil {
		return GetItemOutput{}, domain.ErrItemNotFound
	}
	item, err := u.deps.ItemRepository.Find(ctx, id)
	if err != nil {
		return GetItemOutput{}, err
	}
	if item == nil {
		return GetItemOutput{}, domain.ErrItemNotFound
	}
	allowed, err := mayRead(ctx, u.deps.GroupPort, in.Actor, item)
	if err != nil {
		return GetItemOutput{}, err
	}
	if !allowed {
		return GetItemOutput{}, audit.Deny(ErrNotAllowedReadItem, actionReadItem, itemTarget(id))
	}
	return GetItemOutput{Item: item}, nil
}
