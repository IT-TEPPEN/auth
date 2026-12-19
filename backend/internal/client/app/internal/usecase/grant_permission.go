package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// decidesOn: the owners of the API's app decide on the grants of its scopes; administrators too,
// and only they for the auth app's own API, which belongs to no app (ADR-026 §4).
func decidesOn(ctx context.Context, actor principal.Principal, api *domain.API, apps domain.AppRepository) (bool, error) {
	if api == nil { // the scopes' foreign key keeps the API while it has grants
		return false, nil
	}
	if actor.IsAdmin() {
		return true, nil
	}
	if api.IsSelf() {
		return false, nil
	}
	app, err := apps.Find(ctx, api.App())
	if err != nil || app == nil {
		return false, err
	}
	return isOwnerOrAdmin(actor, app), nil
}
