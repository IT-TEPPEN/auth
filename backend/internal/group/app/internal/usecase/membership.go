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

// manage lets a manager or an administrator make one change to a group. A refusal is recorded as
// action, with details.
func manage(ctx context.Context, groups domain.GroupRepository, actor principal.Principal, groupID, action string,
	details map[string]any, change func(group *domain.Group, by domain.AccountID) error) (*domain.Group, error) {
	id, err := domain.NewGroupID(groupID)
	if err != nil {
		return nil, domain.ErrGroupNotFound
	}
	by, err := domain.NewAccountID(actor.AccountID())
	if err != nil {
		return nil, err
	}
	var changed *domain.Group
	err = groups.Update(ctx, id, func(group *domain.Group) error {
		if !canManage(actor, group) {
			return audit.DenyWith(ErrNotAllowedChangeGroup, action, groupTarget(id), details)
		}
		changed = group
		return change(group, by)
	})
	if err != nil {
		return nil, err
	}
	return changed, nil
}

// changeMembership changes who is in the group. change gets the account of in.AccountID;
// notAccount is what it returns when that is no account.
func changeMembership(ctx context.Context, deps MembershipDeps, in MembershipInput, action string, notAccount error,
	change func(group *domain.Group, by, account domain.AccountID, now time.Time) error) (MembershipOutput, error) {
	group, err := manage(ctx, deps.GroupRepository, in.Actor, in.GroupID, action, map[string]any{"account_id": in.AccountID},
		func(group *domain.Group, by domain.AccountID) error {
			account, err := domain.NewAccountID(in.AccountID)
			if err != nil {
				return notAccount
			}
			return change(group, by, account, deps.Now())
		})
	return MembershipOutput{Group: group}, err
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
