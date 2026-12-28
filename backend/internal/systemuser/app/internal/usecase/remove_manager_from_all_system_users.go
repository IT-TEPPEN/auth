package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// RemoveManagerFromAllSystemUsersUsecase: when an admin deletes a user, the account context takes the
// user off the managers of every system user (not deleted) it manages (ADR-013 6). Each removal is
// recorded as system_users:remove_manager. It checks neither the permission nor that an active manager
// is left: the caller does, and has first deleted the system users the user alone managed
// (ListSolelyManagedSystemUsersUsecase, DeleteUnmanagedSystemUserUsecase).
type RemoveManagerFromAllSystemUsersUsecase struct {
	deps RemoveManagerFromAllSystemUsersDeps
}

type RemoveManagerFromAllSystemUsersDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type RemoveManagerFromAllSystemUsersInput struct {
	ActorID   int64 // of the admin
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
	by, err := domain.NewAccountID(input.ActorID)
	if err != nil {
		return RemoveManagerFromAllSystemUsersOutput{}, err
	}

	managed, err := u.deps.SystemUserRepository.List(ctx, domain.Filter{Manager: &account, Active: domain.Both, Deleted: domain.No})
	if err != nil {
		return RemoveManagerFromAllSystemUsersOutput{}, err
	}
	systemUserIDs := []string{}
	for _, listed := range managed {
		if err := u.deps.SystemUserRepository.Update(ctx, listed.ID(), func(_ context.Context, systemUser *domain.SystemUser) error {
			if systemUser.IsDeleted() {
				return ErrNotFound
			}
			return systemUser.RemoveManager(by, account, u.deps.Now())
		}); err != nil {
			return RemoveManagerFromAllSystemUsersOutput{}, err
		}
		systemUserIDs = append(systemUserIDs, listed.ID().String())
	}
	return RemoveManagerFromAllSystemUsersOutput{SystemUserIDs: systemUserIDs}, nil
}
