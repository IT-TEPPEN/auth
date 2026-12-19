package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/vault/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

// isMember: the group's members, and administrators, who may do everything (ADR-016 §4). found is
// false if the group does not exist.
func isMember(ctx context.Context, groups port.GroupPort, actor principal.Principal, group domain.GroupID) (allowed, found bool, err error) {
	if !actor.IsUser() {
		return false, true, nil
	}
	role, found, err := groups.RoleOf(ctx, group.String(), actor.AccountID())
	if err != nil {
		return false, false, err
	}
	return actor.IsAdmin() || found && role != port.NotInGroup, found, nil
}
