package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// isOwnerOrAdmin: the app's owners read and change it; administrators too, to restore apps left
// without an owner (ADR-026 §1, as ADR-013 does for system users).
func isOwnerOrAdmin(actor principal.Principal, app *domain.App) bool {
	if actor.IsAdmin() {
		return true
	}
	account, err := domain.NewAccountID(actor.AccountID())
	return err == nil && actor.IsUser() && app.IsOwner(account)
}

// appIDForOwnerOrAdmin returns the ID of the app if the actor is an owner or an administrator, and
// otherwise denied, recorded as a refused action.
func appIDForOwnerOrAdmin(ctx context.Context, apps domain.AppRepository, actor principal.Principal, rawID string, denied error, action string) (domain.AppID, error) {
	id, err := domain.NewAppID(rawID)
	if err != nil {
		return domain.AppID{}, domain.ErrAppNotFound
	}
	app, err := apps.Find(ctx, id)
	if err != nil {
		return domain.AppID{}, err
	}
	if app == nil {
		return domain.AppID{}, domain.ErrAppNotFound
	}
	if !isOwnerOrAdmin(actor, app) {
		return domain.AppID{}, audit.Deny(denied, action, appTarget(id))
	}
	return id, nil
}
