package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// RemoveOwnerUsecase: an owner or an administrator takes an owner off an app (DELETE
// /api/v3/apps/{id}/owners/{account_id}), as long as an owner whose account is active is left.
// Owners may remove themselves.
type RemoveOwnerUsecase struct{ deps OwnershipDeps }

func NewRemoveOwnerUsecase(deps OwnershipDeps) *RemoveOwnerUsecase {
	return &RemoveOwnerUsecase{deps: ownershipWithNow(deps)}
}

func (u *RemoveOwnerUsecase) Run(ctx context.Context, in OwnershipInput) (_ OwnershipOutput, err error) {
	defer derrors.Wrap(&err, "client.RemoveOwnerUsecase.Run")
	return changeOwnership(ctx, u.deps, in, actionRemoveOwner, domain.ErrNotOwner,
		func(app *domain.App, by, account domain.AccountID, now time.Time) error {
			if err := app.RemoveOwner(by, account, now); err != nil {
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
}
