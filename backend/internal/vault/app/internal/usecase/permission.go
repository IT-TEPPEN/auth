package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// can: administrators, who may do everything (ADR-016 §4), and the group's people of at least the
// role (a manager is a member too). found is false if the group does not exist.
func can(ctx context.Context, groups port.GroupPort, actor principal.Principal, group domain.GroupID, least port.GroupRole) (allowed, found bool, err error) {
	if !actor.IsUser() {
		return false, true, nil
	}
	role, found, err := groups.RoleOf(ctx, group.String(), actor.AccountID())
	if err != nil {
		return false, false, err
	}
	return actor.IsAdmin() || found && role >= least, found, nil
}

// mayChange returns who changes the item if the actor may (role least), and refuses with
// notAllowed, recorded as action, otherwise.
func mayChange(ctx context.Context, groups port.GroupPort, actor principal.Principal, item *domain.Item,
	least port.GroupRole, notAllowed error, action string) (domain.AccountID, error) {
	allowed, _, err := can(ctx, groups, actor, item.GroupID(), least)
	if err != nil {
		return domain.AccountID{}, err
	}
	if !allowed {
		return domain.AccountID{}, audit.Deny(notAllowed, action, itemTarget(item.ID()))
	}
	return domain.NewAccountID(actor.AccountID())
}

// mayRead: the members of the owning group and of the groups it is shared with (expired shares too,
// so that they see them) read an item.
func mayRead(ctx context.Context, groups port.GroupPort, actor principal.Principal, item *domain.Item) (bool, error) {
	allowed, _, err := can(ctx, groups, actor, item.GroupID(), port.Member)
	for _, share := range item.Shares() {
		if allowed || err != nil {
			break
		}
		allowed, _, err = can(ctx, groups, actor, share.Group(), port.Member)
	}
	return allowed, err
}
