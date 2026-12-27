package usecase

import (
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// isOwnerOrAdmin: the app's owners read and change it; administrators too, to restore apps left
// without an owner (ADR-026 §1, as ADR-013 does for system users).
func isOwnerOrAdmin(actor principal.Principal, app *domain.App) bool {
	return actor.IsAdmin() || isOwner(actor, app)
}

func isOwner(actor principal.Principal, app *domain.App) bool {
	account, err := domain.NewAccountID(actor.AccountID())
	return err == nil && actor.IsUser() && app.IsOwner(account)
}
