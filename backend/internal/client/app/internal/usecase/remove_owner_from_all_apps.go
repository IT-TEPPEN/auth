package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// RemoveOwnerFromAllAppsUsecase: when an admin deletes a user, the account context takes the user off
// the owners of every app (ADR-026 §1), recorded as apps:remove_owner. It checks no permission and
// does not keep an active owner: the caller has asked first (ListSolelyOwnedAppsUsecase), and a forced
// deletion leaves such apps to an admin.
type RemoveOwnerFromAllAppsUsecase struct{ deps RemoveOwnerFromAllAppsDeps }

type RemoveOwnerFromAllAppsDeps struct {
	AppRepository domain.AppRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RemoveOwnerFromAllAppsInput struct {
	ActorID   int64 // of the admin
	AccountID int64 // of the user being deleted
}

func NewRemoveOwnerFromAllAppsUsecase(deps RemoveOwnerFromAllAppsDeps) *RemoveOwnerFromAllAppsUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RemoveOwnerFromAllAppsUsecase{deps: deps}
}

func (u *RemoveOwnerFromAllAppsUsecase) Run(ctx context.Context, in RemoveOwnerFromAllAppsInput) (err error) {
	defer derrors.Wrap(&err, "client.RemoveOwnerFromAllAppsUsecase.Run")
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
