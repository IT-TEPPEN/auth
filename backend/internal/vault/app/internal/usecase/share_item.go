package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// ShareItemUsecase: a manager of the owning group lets another group use an item, until ExpiresAt
// if given (PUT /api/v3/secrets/{id}/shares/{group_id}, ADR-016 §7). Sharing again changes the expiry.
type ShareItemUsecase struct{ deps ShareItemDeps }

type ShareItemDeps struct {
	ItemRepository domain.ItemRepository
	GroupPort      port.GroupPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ShareItemInput struct {
	Actor     principal.Principal
	ItemID    string // from the path
	GroupID   string // from the path
	ExpiresAt *time.Time
}

type ShareItemOutput struct {
	Item *domain.Item
}

func NewShareItemUsecase(deps ShareItemDeps) *ShareItemUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ShareItemUsecase{deps: deps}
}

func (u *ShareItemUsecase) Run(ctx context.Context, in ShareItemInput) (_ ShareItemOutput, err error) {
	defer derrors.Wrap(&err, "vault.ShareItemUsecase.Run")
	id, err := domain.NewItemID(in.ItemID)
	if err != nil {
		return ShareItemOutput{}, domain.ErrItemNotFound
	}
	var changed *domain.Item
	err = u.deps.ItemRepository.Update(ctx, id, func(ctx context.Context, item *domain.Item) error {
		by, err := mayChange(ctx, u.deps.GroupPort, in.Actor, item, port.Manager, ErrNotAllowedShareItem, actionShareItem)
		if err != nil {
			return err
		}
		group, err := domain.NewGroupID(in.GroupID)
		if err != nil {
			return ErrGroupNotFound
		}
		// Asked only of a manager, so that others cannot learn which groups exist.
		if _, found, err := u.deps.GroupPort.RoleOf(ctx, group.String(), in.Actor.AccountID()); err != nil {
			return err
		} else if !found {
			return ErrGroupNotFound
		}
		changed = item
		return item.Share(by, group, in.ExpiresAt, u.deps.Now())
	})
	return ShareItemOutput{Item: changed}, err
}
