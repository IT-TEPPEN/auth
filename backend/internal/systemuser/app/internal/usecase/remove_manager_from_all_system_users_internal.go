package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// RemoveManagerFromAllSystemUsersInternalUsecase: when an admin deletes a user, the account context
// takes the user off the managers of every system user (not deleted) it manages (ADR-013 6). Each
// removal is recorded as system_users:remove_manager. It does not check that an active manager is left:
// the caller has first deleted the system users the user alone managed
// (ListSolelyManagedSystemUsersInternalUsecase, DeleteUnmanagedSystemUserInternalUsecase).
type RemoveManagerFromAllSystemUsersInternalUsecase struct {
	deps RemoveManagerFromAllSystemUsersInternalDeps
}

type RemoveManagerFromAllSystemUsersInternalDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type RemoveManagerFromAllSystemUsersInternalInput struct {
	ActorID   int64 // of the admin
	AccountID int64 // of the user being deleted
}

type RemoveManagerFromAllSystemUsersInternalOutput struct {
	SystemUserIDs []string // the system users it was removed from
}

func NewRemoveManagerFromAllSystemUsersInternalUsecase(deps RemoveManagerFromAllSystemUsersInternalDeps) *RemoveManagerFromAllSystemUsersInternalUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &RemoveManagerFromAllSystemUsersInternalUsecase{deps: deps}
}

func (u *RemoveManagerFromAllSystemUsersInternalUsecase) Run(ctx context.Context, input RemoveManagerFromAllSystemUsersInternalInput) (_ RemoveManagerFromAllSystemUsersInternalOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.RemoveManagerFromAllSystemUsersInternalUsecase.Run")
	account, err := domain.NewAccountID(input.AccountID)
	if err != nil {
		return RemoveManagerFromAllSystemUsersInternalOutput{SystemUserIDs: []string{}}, nil
	}
	by, err := domain.NewAccountID(input.ActorID)
	if err != nil {
		return RemoveManagerFromAllSystemUsersInternalOutput{}, err
	}

	managed, err := u.deps.SystemUserRepository.List(ctx, domain.Filter{Manager: &account, Active: domain.Both, Deleted: domain.No})
	if err != nil {
		return RemoveManagerFromAllSystemUsersInternalOutput{}, err
	}
	systemUserIDs := []string{}
	for _, listed := range managed {
		if err := u.deps.SystemUserRepository.Update(ctx, listed.ID(), func(_ context.Context, systemUser *domain.SystemUser) error {
			if systemUser.IsDeleted() {
				return ErrNotFound
			}
			return systemUser.RemoveManager(by, account, u.deps.Now())
		}); err != nil {
			return RemoveManagerFromAllSystemUsersInternalOutput{}, err
		}
		systemUserIDs = append(systemUserIDs, listed.ID().String())
	}
	return RemoveManagerFromAllSystemUsersInternalOutput{SystemUserIDs: systemUserIDs}, nil
}
