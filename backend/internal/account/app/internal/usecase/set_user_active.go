package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// SetUserActiveUsecase: an admin deactivates a user or makes it active again (ADR-013).
// Deactivating also revokes every refresh session of the user, in the same transaction (ADR-023).
// Access tokens already issued stay valid until they expire.
//
// Deactivating the only active manager of active system users or of groups, or the only active owner of
// apps, is refused with *LeavesUnmanagedError, unless Force: then those system users are deactivated
// too, and the groups and the apps stay as they are, without an active one (ADR-022 §3, ADR-026 §1). Reactivating the user does not reactivate
// the system users; their managers do that after checking them.
type SetUserActiveUsecase struct{ deps SetUserActiveDeps }

type SetUserActiveDeps struct {
	AccountRepository         domain.AccountRepository
	OrganizationDirectoryPort port.OrganizationDirectoryPort
	SessionRevokerPort        port.SessionRevokerPort
	ManagedSystemUsersPort    port.ManagedSystemUsersPort
	ManagedGroupsPort         port.ManagedGroupsPort
	ManagedAppsPort           port.ManagedAppsPort
	// AdminEmail (APP_ADMIN_EMAIL) is the startup admin, who stays active.
	AdminEmail string
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type SetUserActiveInput struct {
	Actor  principal.Principal
	UserID int64
	Active bool
	Force  bool
}

type SetUserActiveOutput struct {
	User User
}

func NewSetUserActiveUsecase(deps SetUserActiveDeps) *SetUserActiveUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &SetUserActiveUsecase{deps: deps}
}

func (u *SetUserActiveUsecase) Run(ctx context.Context, input SetUserActiveInput) (_ SetUserActiveOutput, err error) {
	defer derrors.Wrap(&err, "account.SetUserActiveUsecase.Run")
	if !input.Actor.IsAdmin() {
		return SetUserActiveOutput{}, audit.Deny(ErrNotAllowedSetActive, activeAction(input.Active), userTargetID64(input.UserID))
	}
	if input.UserID == input.Actor.AccountID() {
		return SetUserActiveOutput{}, ErrCantSetOwnActive
	}
	by, err := domain.NewID(input.Actor.AccountID())
	if err != nil {
		return SetUserActiveOutput{}, err
	}
	id, err := userID(input.UserID)
	if err != nil {
		return SetUserActiveOutput{}, err
	}
	var account *domain.Account
	err = u.deps.AccountRepository.UpdateStatus(ctx, id, func(ctx context.Context, a *domain.Account) error {
		account = a
		if err := checkChangeable(a); err != nil {
			return err
		}
		if input.Active {
			a.Reactivate(by)
			return nil
		}
		if isStartupAdmin(a, u.deps.AdminEmail) {
			return ErrCantDeactivateAdmin
		}
		// Repeating the request stops nothing more.
		if !a.IsActive() {
			return nil
		}
		stopped, err := u.stopSolelyManaged(ctx, by, id, input.Force)
		if err != nil {
			return err
		}
		revoked, err := u.deps.SessionRevokerPort.RevokeAll(ctx, id.Int64())
		if err != nil {
			return err
		}
		a.Deactivate(by, u.deps.Now(), revoked, stopped)
		return nil
	})
	if errors.Is(err, domain.ErrAccountNotFound) {
		return SetUserActiveOutput{}, ErrUserNotFound
	}
	if err != nil {
		return SetUserActiveOutput{}, err
	}
	user, err := userOf(ctx, u.deps.OrganizationDirectoryPort, account)
	if err != nil {
		return SetUserActiveOutput{}, err
	}
	return SetUserActiveOutput{User: user}, nil
}

// stopSolelyManaged deactivates the active system users that only the user manages, if allowed, and
// returns their IDs. Inactive ones are already stopped and are left as they are. The groups and the
// apps that only the user manages stay, without an active manager.
func (u *SetUserActiveUsecase) stopSolelyManaged(ctx context.Context, by, user domain.ID, force bool) ([]string, error) {
	refs, err := u.deps.ManagedSystemUsersPort.SolelyManaged(ctx, user.Int64())
	if err != nil {
		return nil, err
	}
	var running []port.SystemUserRef
	for _, r := range refs {
		if r.Active {
			running = append(running, r)
		}
	}
	groups, err := u.deps.ManagedGroupsPort.SolelyManaged(ctx, user.Int64())
	if err != nil {
		return nil, err
	}
	apps, err := u.deps.ManagedAppsPort.SolelyOwned(ctx, user.Int64())
	if err != nil {
		return nil, err
	}
	if err := refuseUnmanaged(running, groups, apps, force); err != nil {
		return nil, err
	}
	if len(groups) > 0 {
		if err := u.deps.ManagedGroupsPort.LeftWithoutManager(ctx, by.Int64(), groupIDs(groups)); err != nil {
			return nil, err
		}
	}
	ids := make([]string, 0, len(running))
	for _, r := range running {
		if err := u.deps.ManagedSystemUsersPort.Deactivate(ctx, by.Int64(), r.ID); err != nil {
			return nil, err
		}
		ids = append(ids, r.ID)
	}
	return ids, nil
}
