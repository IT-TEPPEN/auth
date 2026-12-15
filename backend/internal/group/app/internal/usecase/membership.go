package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/group/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/group/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// MembershipDeps are what the use cases that change who is in a group, or who manages it, need.
type MembershipDeps struct {
	GroupRepository   domain.GroupRepository
	AccountStatusPort port.AccountStatusPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type MembershipInput struct {
	Actor     principal.Principal
	GroupID   string // from the path
	AccountID int64  // of the person added or taken off
}

type MembershipOutput struct {
	Group *domain.Group // after the change
}

func withNow(deps MembershipDeps) MembershipDeps {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return deps
}

// changeMembership lets a manager or an administrator make one change to who is in the group.
// change gets the account of in.AccountID; notAccount is what it returns when that is no account.
func changeMembership(ctx context.Context, deps MembershipDeps, in MembershipInput, action string, notAccount error,
	change func(group *domain.Group, by, account domain.AccountID, now time.Time) error) (MembershipOutput, error) {
	id, err := domain.NewGroupID(in.GroupID)
	if err != nil {
		return MembershipOutput{}, domain.ErrGroupNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return MembershipOutput{}, err
	}
	var changed *domain.Group
	err = deps.GroupRepository.Update(ctx, id, func(group *domain.Group) error {
		if !canManage(in.Actor, group) {
			return audit.DenyWith(ErrNotAllowedChangeGroup, action, groupTarget(id), map[string]any{"account_id": in.AccountID})
		}
		changed = group
		account, err := domain.NewAccountID(in.AccountID)
		if err != nil {
			return notAccount
		}
		return change(group, by, account, deps.Now())
	})
	if err != nil {
		return MembershipOutput{}, err
	}
	return MembershipOutput{Group: changed}, nil
}

// mustBeActive: only accounts that exist and are not deactivated are added. It runs after the
// permission check, so that someone who may not change the group learns nothing about accounts.
func mustBeActive(ctx context.Context, accounts port.AccountStatusPort, account domain.AccountID) error {
	active, err := accounts.IsActive(ctx, account.Int64())
	if err != nil {
		return err
	}
	if !active {
		return ErrAccountNotFound
	}
	return nil
}

// mustKeepActiveManager: managers count only while their account is active (ADR-022 §3).
func mustKeepActiveManager(ctx context.Context, accounts port.AccountStatusPort, group *domain.Group) error {
	for _, manager := range group.Managers() {
		active, err := accounts.IsActive(ctx, manager.Int64())
		if err != nil {
			return err
		}
		if active {
			return nil
		}
	}
	return ErrNoActiveManagerLeft
}
