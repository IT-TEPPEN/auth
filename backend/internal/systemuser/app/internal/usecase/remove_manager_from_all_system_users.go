package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// RemoveManagerFromAllSystemUsersUsecase: when an admin deletes a user, the account context takes the
// user off the managers of every system user (not deleted) it manages (ADR-013 6). Each removal is
// recorded as system_users:remove_manager. It does not check that an active manager is left: the
// caller has first deleted the system users the user alone managed
// (ListSolelyManagedSystemUsersUsecase, DeleteSystemUserUsecase).
type RemoveManagerFromAllSystemUsersUsecase struct {
	deps RemoveManagerFromAllSystemUsersDeps
}

type RemoveManagerFromAllSystemUsersDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type RemoveManagerFromAllSystemUsersInput struct {
	Actor     principal.Principal
	AccountID int64 // of the user being deleted
}

type RemoveManagerFromAllSystemUsersOutput struct {
	SystemUserIDs []string // the system users it was removed from
}

func NewRemoveManagerFromAllSystemUsersUsecase(deps RemoveManagerFromAllSystemUsersDeps) *RemoveManagerFromAllSystemUsersUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &RemoveManagerFromAllSystemUsersUsecase{deps: deps}
}

func (u *RemoveManagerFromAllSystemUsersUsecase) Run(ctx context.Context, input RemoveManagerFromAllSystemUsersInput) (_ RemoveManagerFromAllSystemUsersOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.RemoveManagerFromAllSystemUsersUsecase.Run")
	account, err := domain.NewAccountID(input.AccountID)
	if err != nil {
		return RemoveManagerFromAllSystemUsersOutput{SystemUserIDs: []string{}}, nil
	}
	details := map[string]any{"account_id": input.AccountID}

	managed, err := u.deps.SystemUserRepository.List(ctx, domain.Filter{Manager: &account, Active: domain.Both, Deleted: domain.No})
	if err != nil {
		return RemoveManagerFromAllSystemUsersOutput{}, err
	}
	systemUserIDs := []string{}
	for _, listed := range managed {
		target := systemUserTarget(listed.ID().String())
		if err := u.deps.SystemUserRepository.Update(ctx, listed.ID(), func(_ context.Context, systemUser *domain.SystemUser) error {
			if systemUser.IsDeleted() {
				return ErrNotFound
			}
			by, allowed := changerOf(input.Actor, systemUser)
			if !allowed {
				return audit.DenyWith(ErrNotAllowedUpdate, actionRemoveManager, target, details)
			}
			return systemUser.RemoveManager(by, account, u.deps.Now())
		}); err != nil {
			return RemoveManagerFromAllSystemUsersOutput{}, err
		}
		systemUserIDs = append(systemUserIDs, listed.ID().String())
	}
	return RemoveManagerFromAllSystemUsersOutput{SystemUserIDs: systemUserIDs}, nil
}
