package app

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// ChangeRotationIntervalUsecase: a manager of the owning group chooses how often the auth app rotates
// the secret by itself, or that it does not (PUT /api/v3/secrets/{id}/rotation-interval, ADR-016 §9).
type ChangeRotationIntervalUsecase struct {
	deps ChangeRotationIntervalDeps
}

type ChangeRotationIntervalDeps struct {
	ItemRepository domain.ItemRepository
	GroupPort      GroupPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ChangeRotationIntervalInput struct {
	Actor  principal.Principal
	ItemID string // from the path
	Days   *int64 // nil: never
}

type ChangeRotationIntervalOutput struct {
	Item *domain.Item
}

func NewChangeRotationIntervalUsecase(deps ChangeRotationIntervalDeps) *ChangeRotationIntervalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ChangeRotationIntervalUsecase{deps: deps}
}

func (u *ChangeRotationIntervalUsecase) Run(ctx context.Context, in ChangeRotationIntervalInput) (_ ChangeRotationIntervalOutput, err error) {
	defer derrors.Wrap(&err, "vault.ChangeRotationIntervalUsecase.Run")
	var interval domain.RotationInterval
	if in.Days != nil {
		if interval, err = domain.NewRotationInterval(int(*in.Days)); err != nil {
			return ChangeRotationIntervalOutput{}, err
		}
	}
	id, err := domain.NewItemID(in.ItemID)
	if err != nil {
		return ChangeRotationIntervalOutput{}, domain.ErrItemNotFound
	}
	var changed *domain.Item
	err = u.deps.ItemRepository.Update(ctx, id, func(ctx context.Context, item *domain.Item) error {
		by, err := mayChange(ctx, u.deps.GroupPort, in.Actor, item, Manager, ErrNotAllowedChangeItem, actionUpdateItem)
		if err != nil {
			return err
		}
		changed = item
		return item.ChangeRotationInterval(by, interval, u.deps.Now())
	})
	return ChangeRotationIntervalOutput{Item: changed}, err
}
