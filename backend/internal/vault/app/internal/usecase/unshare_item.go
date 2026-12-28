package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// UnshareItemUsecase: a manager of the owning group, or of the group it is shared with, removes the
// share (DELETE /api/v3/secrets/{id}/shares/{group_id}, ADR-016 §7). Either may make fewer groups
// use the item.
type UnshareItemUsecase struct{ deps UnshareItemDeps }

type UnshareItemDeps struct {
	ItemRepository domain.ItemRepository
	GroupPort      port.GroupPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type UnshareItemInput struct {
	Actor   principal.Principal
	ItemID  string // from the path
	GroupID string // from the path
}

type UnshareItemOutput struct {
	Item *domain.Item
}

func NewUnshareItemUsecase(deps UnshareItemDeps) *UnshareItemUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &UnshareItemUsecase{deps: deps}
}

func (u *UnshareItemUsecase) Run(ctx context.Context, in UnshareItemInput) (_ UnshareItemOutput, err error) {
	defer derrors.Wrap(&err, "vault.UnshareItemUsecase.Run")
	id, err := domain.NewItemID(in.ItemID)
	if err != nil {
		return UnshareItemOutput{}, domain.ErrItemNotFound
	}
	var changed *domain.Item
	err = u.deps.ItemRepository.Update(ctx, id, func(ctx context.Context, item *domain.Item) error {
		// An invalid ID names no group the item is shared with.
		group, _ := domain.NewGroupID(in.GroupID)
		allowed, _, err := can(ctx, u.deps.GroupPort, in.Actor, item.GroupID(), port.Manager)
		if err != nil {
			return err
		}
		if !allowed && item.SharedWith(group) {
			if allowed, _, err = can(ctx, u.deps.GroupPort, in.Actor, group, port.Manager); err != nil {
				return err
			}
		}
		if !allowed {
			return audit.Deny(ErrNotAllowedUnshareItem, actionUnshareItem, itemTarget(item.ID()))
		}
		by, err := domain.NewAccountID(in.Actor.AccountID())
		if err != nil {
			return err
		}
		changed = item
		return item.Unshare(by, group, u.deps.Now())
	})
	return UnshareItemOutput{Item: changed}, err
}
