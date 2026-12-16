package usecase

import (
	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// canManage: the group's managers, and administrators, who restore groups left without a manager
// (ADR-022 §3).
func canManage(actor principal.Principal, group *domain.Group) bool {
	if actor.IsAdmin() {
		return true
	}
	account, err := domain.NewAccountID(actor.AccountID())
	return err == nil && actor.IsUser() && group.IsManager(account)
}

// canRead: the group's members, and administrators. Others do not learn who is in it.
func canRead(actor principal.Principal, group *domain.Group) bool {
	if actor.IsAdmin() {
		return true
	}
	account, err := domain.NewAccountID(actor.AccountID())
	return err == nil && actor.IsUser() && group.HasMember(account)
}

// isSelf: people may always take themselves out of a group; it only narrows what they can use.
func isSelf(actor principal.Principal, accountID int64) bool {
	return actor.IsUser() && actor.AccountID() == accountID
}
