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

// AddOwnerUsecase: an owner or an administrator makes a person an owner of an app (POST
// /api/v3/apps/{id}/owners). The account must exist and not be deactivated. Adding an owner twice
// records nothing.
type AddOwnerUsecase struct{ deps AddOwnerDeps }

type AddOwnerDeps struct {
	AppRepository     domain.AppRepository
	AccountStatusPort port.AccountStatusPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type AddOwnerInput struct {
	Actor     principal.Principal
	AppID     string // from the path
	AccountID int64  // of the new owner
}

type AddOwnerOutput struct {
	App *domain.App // after the change
}

func NewAddOwnerUsecase(deps AddOwnerDeps) *AddOwnerUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &AddOwnerUsecase{deps: deps}
}

func (u *AddOwnerUsecase) Run(ctx context.Context, in AddOwnerInput) (_ AddOwnerOutput, err error) {
	defer derrors.Wrap(&err, "client.AddOwnerUsecase.Run")
	id, err := domain.NewAppID(in.AppID)
	if err != nil {
		return AddOwnerOutput{}, domain.ErrAppNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return AddOwnerOutput{}, err
	}
	var changed *domain.App
	err = u.deps.AppRepository.Update(ctx, id, func(ctx context.Context, app *domain.App) error {
		if !isOwnerOrAdmin(in.Actor, app) {
			return audit.DenyWith(ErrNotAllowedChangeApp, actionAddOwner, appTarget(id), map[string]any{"account_id": in.AccountID})
		}
		changed = app
		// The account is looked up only after the permission check, so that someone who may not
		// change the app learns nothing about accounts.
		account, err := domain.NewAccountID(in.AccountID)
		if err != nil {
			return ErrAccountNotFound
		}
		active, err := u.deps.AccountStatusPort.IsActive(ctx, account.Int64())
		if err != nil {
			return err
		}
		if !active {
			return ErrAccountNotFound
		}
		return app.AddOwner(by, account, u.deps.Now())
	})
	if err != nil {
		return AddOwnerOutput{}, err
	}
	return AddOwnerOutput{App: changed}, nil
}
