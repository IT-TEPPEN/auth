package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// RemoveOwnerFromAllAppsInternalUsecase: when an admin deletes a user, the account context takes the
// user off the owners of every app (ADR-026 §1), recorded as apps:remove_owner. It does not keep an
// active owner: the caller has asked first (ListSolelyOwnedAppsInternalUsecase), and a forced deletion
// leaves such apps to an admin.
type RemoveOwnerFromAllAppsInternalUsecase struct {
	deps RemoveOwnerFromAllAppsInternalDeps
}

type RemoveOwnerFromAllAppsInternalDeps struct {
	AppRepository domain.AppRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RemoveOwnerFromAllAppsInternalInput struct {
	ActorID   int64 // of the admin
	AccountID int64 // of the user being deleted
}

func NewRemoveOwnerFromAllAppsInternalUsecase(deps RemoveOwnerFromAllAppsInternalDeps) *RemoveOwnerFromAllAppsInternalUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RemoveOwnerFromAllAppsInternalUsecase{deps: deps}
}

func (u *RemoveOwnerFromAllAppsInternalUsecase) Run(ctx context.Context, in RemoveOwnerFromAllAppsInternalInput) (err error) {
	defer derrors.Wrap(&err, "client.RemoveOwnerFromAllAppsInternalUsecase.Run")
	account, err := domain.NewAccountID(in.AccountID)
	if err != nil {
		return err
	}
	by, err := domain.NewAccountID(in.ActorID)
	if err != nil {
		return err
	}
	owned, err := u.deps.AppRepository.ListOwnedBy(ctx, account)
	if err != nil {
		return err
	}
	for _, listed := range owned {
		err := u.deps.AppRepository.Update(ctx, listed.ID(), func(_ context.Context, app *domain.App) error {
			app.RemoveDeletedAccount(by, account, u.deps.Now())
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}
