package usecase

import (
	"slices"

	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// changerOf is the one rule of who may change a system user: an admin or one of its
// managers (ADR-013). Every changing use case asks it, so that the rule cannot drift between them.
func changerOf(actor principal.Principal, systemUser *domain.SystemUser) (by domain.AccountID, allowed bool) {
	by, err := domain.NewAccountID(actor.AccountID())
	if err != nil {
		return domain.AccountID{}, false
	}
	return by, actor.IsAdmin() || systemUser.IsManagedBy(by)
}

// mayRead is the one rule of who may read a system user: an admin, its managers and the owners of
// its app. What a system user may call is not for everyone signed in to read.
func mayRead(actor principal.Principal, systemUser *domain.SystemUser, app port.App) bool {
	if _, allowed := changerOf(actor, systemUser); allowed {
		return true
	}
	return slices.Contains(app.Owners, actor.AccountID())
}
