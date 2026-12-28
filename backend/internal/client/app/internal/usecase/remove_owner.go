package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RemoveOwnerUsecase: an owner or an administrator takes an owner off an app (DELETE
// /api/v3/apps/{id}/owners/{account_id}), as long as an owner whose account is active is left.
// Owners may remove themselves.
type RemoveOwnerUsecase struct{ deps RemoveOwnerDeps }

type RemoveOwnerDeps struct {
	AppRepository     domain.AppRepository
	AccountStatusPort port.AccountStatusPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RemoveOwnerInput struct {
	Actor     principal.Principal
	AppID     string // from the path
	AccountID int64  // of the owner to remove
}

type RemoveOwnerOutput struct {
	App *domain.App // after the change
}

func NewRemoveOwnerUsecase(deps RemoveOwnerDeps) *RemoveOwnerUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RemoveOwnerUsecase{deps: deps}
}

func (u *RemoveOwnerUsecase) Run(ctx context.Context, in RemoveOwnerInput) (_ RemoveOwnerOutput, err error) {
	defer derrors.Wrap(&err, "client.RemoveOwnerUsecase.Run")
	id, err := domain.NewAppID(in.AppID)
	if err != nil {
		return RemoveOwnerOutput{}, domain.ErrAppNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return RemoveOwnerOutput{}, err
	}
	var changed *domain.App
	err = u.deps.AppRepository.Update(ctx, id, func(ctx context.Context, app *domain.App) error {
		if !isOwnerOrAdmin(in.Actor, app) {
			return audit.DenyWith(ErrNotAllowedChangeApp, actionRemoveOwner, appTarget(id), map[string]any{"account_id": in.AccountID})
		}
		changed = app
		account, err := domain.NewAccountID(in.AccountID)
		if err != nil {
			return domain.ErrNotOwner
		}
		if err := app.RemoveOwner(by, account, u.deps.Now()); err != nil {
			return err
		}
		for _, owner := range app.Owners() {
			active, err := u.deps.AccountStatusPort.IsActive(ctx, owner.Int64())
			if err != nil {
				return err
			}
			if active {
				return nil
			}
		}
		return ErrNoActiveOwnerLeft
	})
	if err != nil {
		return RemoveOwnerOutput{}, err
	}
	return RemoveOwnerOutput{App: changed}, nil
}
