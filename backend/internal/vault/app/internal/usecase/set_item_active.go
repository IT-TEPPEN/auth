package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// SetItemActiveUsecase: a manager of the owning group suspends an item, which then refuses every
// use, or resumes it (POST /api/v3/secrets/{id}/suspend and /resume, ADR-016 §2).
type SetItemActiveUsecase struct{ deps SetItemActiveDeps }

type SetItemActiveDeps struct {
	ItemRepository domain.ItemRepository
	GroupPort      port.GroupPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type SetItemActiveInput struct {
	Actor  principal.Principal
	ItemID string // from the path
	Active bool
}

type SetItemActiveOutput struct {
	Item *domain.Item
}

func NewSetItemActiveUsecase(deps SetItemActiveDeps) *SetItemActiveUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &SetItemActiveUsecase{deps: deps}
}

func (u *SetItemActiveUsecase) Run(ctx context.Context, in SetItemActiveInput) (_ SetItemActiveOutput, err error) {
	defer derrors.Wrap(&err, "vault.SetItemActiveUsecase.Run")
	action := actionSuspendItem
	if in.Active {
		action = actionResumeItem
	}
	id, err := domain.NewItemID(in.ItemID)
	if err != nil {
		return SetItemActiveOutput{}, domain.ErrItemNotFound
	}
	var changed *domain.Item
	err = u.deps.ItemRepository.Update(ctx, id, func(ctx context.Context, item *domain.Item) error {
		by, err := mayChange(ctx, u.deps.GroupPort, in.Actor, item, port.Manager, ErrNotAllowedChangeItem, action)
		if err != nil {
			return err
		}
		changed = item
		item.SetActive(by, in.Active, u.deps.Now())
		return nil
	})
	return SetItemActiveOutput{Item: changed}, err
}
