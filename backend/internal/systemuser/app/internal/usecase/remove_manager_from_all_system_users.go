package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// RemoveManagerFromAllSystemUsersUsecase: when an admin deletes a user, the account context takes the
// user off the managers of every system user (not deleted) it manages (ADR-013 6). Each removal is
// recorded as system_users:remove_manager. It does not check that an active manager is left: the
// caller has first deleted the system users the user alone managed
// (ListSolelyManagedSystemUsersUsecase, DeleteSystemUserWithAccessKeysUsecase).
type RemoveManagerFromAllSystemUsersUsecase struct {
	deps RemoveManagerFromAllSystemUsersDeps
}

type RemoveManagerFromAllSystemUsersDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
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

	// One transaction: Find locks each system user so that concurrent changes are not lost, and the
	// removals and their audit records are saved together, all or none (ADR-012). Called by the
	// account context, it joins the transaction that deletes the user.
	systemUserIDs := []string{}
	err = u.deps.TransactorPort.WithinTx(ctx, func(ctx context.Context) error {
		managed, err := u.deps.SystemUserRepository.List(ctx, domain.Filter{Manager: &account, Active: domain.Both, Deleted: domain.No})
		if err != nil {
			return err
		}
		for _, listed := range managed {
			systemUser, err := u.deps.SystemUserRepository.Find(ctx, listed.ID())
			if err != nil {
				return err
			}
			if systemUser == nil || systemUser.IsDeleted() {
				return ErrNotFound
			}
			target := systemUserTarget(systemUser.ID().String())
			if !mayChange(input.Actor, systemUser) {
				return audit.DenyWith(ErrNotAllowedUpdate, actionRemoveManager, target, details)
			}

			if err := systemUser.RemoveManager(account, u.deps.Now()); err != nil {
				return err
			}
			if err := u.deps.SystemUserRepository.Save(ctx, systemUser); err != nil {
				return err
			}
			if err := u.deps.AuditLogPort.Record(ctx, audit.Event{
				Actor: input.Actor.Audit(), Action: actionRemoveManager, Target: target, Result: audit.Success, Details: details,
			}); err != nil {
				return err
			}
			systemUserIDs = append(systemUserIDs, systemUser.ID().String())
		}
		return nil
	})
	if err != nil {
		return RemoveManagerFromAllSystemUsersOutput{}, err
	}
	return RemoveManagerFromAllSystemUsersOutput{SystemUserIDs: systemUserIDs}, nil
}
