package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// OwnershipDeps are what the use cases that change who owns an app need.
type OwnershipDeps struct {
	AppRepository     domain.AppRepository
	AccountStatusPort port.AccountStatusPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type OwnershipInput struct {
	Actor     principal.Principal
	AppID     string // from the path
	AccountID int64  // of the person added or taken off
}

type OwnershipOutput struct {
	App *domain.App // after the change
}

func ownershipWithNow(deps OwnershipDeps) OwnershipDeps {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return deps
}

// changeOwnership lets an owner or an administrator make one change to who owns the app. change
// gets the account of in.AccountID; notAccount is what it returns when that is no account.
func changeOwnership(ctx context.Context, deps OwnershipDeps, in OwnershipInput, action string, notAccount error,
	change func(app *domain.App, by, account domain.AccountID, now time.Time) error) (OwnershipOutput, error) {
	id, err := domain.NewAppID(in.AppID)
	if err != nil {
		return OwnershipOutput{}, domain.ErrAppNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return OwnershipOutput{}, err
	}
	var changed *domain.App
	err = deps.AppRepository.Update(ctx, id, func(app *domain.App) error {
		if !isOwnerOrAdmin(in.Actor, app) {
			return audit.DenyWith(ErrNotAllowedChangeApp, action, appTarget(id), map[string]any{"account_id": in.AccountID})
		}
		changed = app
		account, err := domain.NewAccountID(in.AccountID)
		if err != nil {
			return notAccount
		}
		return change(app, by, account, deps.Now())
	})
	if err != nil {
		return OwnershipOutput{}, err
	}
	return OwnershipOutput{App: changed}, nil
}
