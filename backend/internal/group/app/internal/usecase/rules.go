package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/group/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// changeTarget reads the group a change is for and the account that makes it. An ID that cannot be
// a group's is a group that does not exist.
func changeTarget(actor principal.Principal, groupID string) (domain.GroupID, domain.AccountID, error) {
	id, err := domain.NewGroupID(groupID)
	if err != nil {
		return domain.GroupID{}, domain.AccountID{}, domain.ErrGroupNotFound
	}
	by, err := domain.NewAccountID(actor.AccountID())
	if err != nil {
		return domain.GroupID{}, domain.AccountID{}, err
	}
	return id, by, nil
}

// mustBeActive: only accounts that exist and are not deactivated are added. Use cases call it after
// the permission check, so that someone who may not change the group learns nothing about accounts.
func mustBeActive(ctx context.Context, accounts port.AccountStatusPort, accountID int64) (domain.AccountID, error) {
	account, err := domain.NewAccountID(accountID)
	if err != nil {
		return domain.AccountID{}, ErrAccountNotFound
	}
	active, err := accounts.IsActive(ctx, accountID)
	if err != nil {
		return domain.AccountID{}, err
	}
	if !active {
		return domain.AccountID{}, ErrAccountNotFound
	}
	return account, nil
}

// mustKeepActiveManager: managers count only while their account is active (ADR-022 §3).
func mustKeepActiveManager(ctx context.Context, accounts port.AccountStatusPort, group *domain.Group) error {
	ok, err := anyActive(ctx, accounts, group.Managers())
	if err != nil {
		return err
	}
	if !ok {
		return ErrNoActiveManagerLeft
	}
	return nil
}

// anyActive reports whether one of the accounts is active.
func anyActive(ctx context.Context, accounts port.AccountStatusPort, ids []domain.AccountID) (bool, error) {
	for _, id := range ids {
		active, err := accounts.IsActive(ctx, id.Int64())
		if err != nil {
			return false, err
		}
		if active {
			return true, nil
		}
	}
	return false, nil
}
