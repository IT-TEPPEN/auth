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

// RemoveManagerUsecase: an admin or a manager takes an account off the managers of a system user that
// is not deleted (DELETE /api/v2/system-users/{id}/managers/{user_id}). Managers may remove
// themselves. It refuses to leave the system user without a manager whose account is active (ADR-013).
type RemoveManagerUsecase struct{ deps RemoveManagerDeps }

type RemoveManagerDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
	AccountStatusPort    port.AccountStatusPort
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type RemoveManagerInput struct {
	Actor        principal.Principal
	SystemUserID string
	AccountID    int64 // of the manager to remove
}

type RemoveManagerOutput struct {
	SystemUser *domain.SystemUser
	AccessKeys []*domain.AccessKey // not expired
}

func NewRemoveManagerUsecase(deps RemoveManagerDeps) *RemoveManagerUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &RemoveManagerUsecase{deps: deps}
}

func (u *RemoveManagerUsecase) Run(ctx context.Context, input RemoveManagerInput) (_ RemoveManagerOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.RemoveManagerUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return RemoveManagerOutput{}, ErrNotFound
	}
	target := systemUserTarget(input.SystemUserID)
	details := map[string]any{"account_id": input.AccountID}

	// One transaction: Find locks the system user so that concurrent changes are not lost (two
	// managers removing each other cannot both succeed), and the change and its audit record are
	// saved together (ADR-012).
	var systemUser *domain.SystemUser
	err = u.deps.TransactorPort.WithinTx(ctx, func(ctx context.Context) error {
		systemUser, err = u.deps.SystemUserRepository.Find(ctx, id)
		if err != nil {
			return err
		}
		if systemUser == nil || systemUser.IsDeleted() {
			return ErrNotFound
		}
		if !mayChange(input.Actor, systemUser) {
			return audit.DenyWith(ErrNotAllowedUpdate, actionRemoveManager, target, details)
		}

		account, err := domain.NewAccountID(input.AccountID)
		if err != nil {
			return domain.ErrNotManager
		}
		if err := systemUser.RemoveManager(account, u.deps.Now()); err != nil {
			return err
		}
		activeManagerLeft := false
		for _, manager := range systemUser.Managers() {
			active, err := u.deps.AccountStatusPort.IsActive(ctx, manager.Int64())
			if err != nil {
				return err
			}
			if active {
				activeManagerLeft = true
				break
			}
		}
		if !activeManagerLeft {
			return ErrNoActiveManagerLeft
		}
		if err := u.deps.SystemUserRepository.Save(ctx, systemUser); err != nil {
			return err
		}

		return u.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: input.Actor.Audit(), Action: actionRemoveManager, Target: target, Result: audit.Success, Details: details,
		})
	})
	if err != nil {
		return RemoveManagerOutput{}, err
	}
	return RemoveManagerOutput{SystemUser: systemUser, AccessKeys: systemUser.AccessKeys(u.deps.Now())}, nil
}
