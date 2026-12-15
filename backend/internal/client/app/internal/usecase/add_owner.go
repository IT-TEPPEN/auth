package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// AddOwnerUsecase: an owner or an administrator makes a person an owner of an app (POST
// /api/v3/apps/{id}/owners). The account must exist and not be deactivated. Adding an owner twice
// records nothing.
type AddOwnerUsecase struct{ deps OwnershipDeps }

func NewAddOwnerUsecase(deps OwnershipDeps) *AddOwnerUsecase {
	return &AddOwnerUsecase{deps: ownershipWithNow(deps)}
}

func (u *AddOwnerUsecase) Run(ctx context.Context, in OwnershipInput) (_ OwnershipOutput, err error) {
	defer derrors.Wrap(&err, "client.AddOwnerUsecase.Run")
	return changeOwnership(ctx, u.deps, in, actionAddOwner, ErrAccountNotFound,
		func(app *domain.App, by, account domain.AccountID, now time.Time) error {
			// Looked up only after the permission check, so that someone who may not change the
			// app learns nothing about accounts.
			active, err := u.deps.AccountStatusPort.IsActive(ctx, account.Int64())
			if err != nil {
				return err
			}
			if !active {
				return ErrAccountNotFound
			}
			return app.AddOwner(by, account, now)
		})
}
