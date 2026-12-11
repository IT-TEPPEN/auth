package usecase

import (
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// mayChange is the one rule of who may change a system user or its keys: an admin or one of its
// managers (ADR-013). Every changing use case asks it, so that the rule cannot drift between them.
func mayChange(actor principal.Principal, systemUser *domain.SystemUser) bool {
	if actor.IsAdmin() {
		return true
	}
	accountID, err := domain.NewAccountID(actor.AccountID())
	return err == nil && systemUser.IsManagedBy(accountID)
}
