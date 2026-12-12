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

// AddManagerUsecase: an admin or a manager lets another account change a system user that is not
// deleted (POST /api/v2/system-users/{id}/managers). The account must exist and not be deactivated.
// Adding a manager twice records nothing.
type AddManagerUsecase struct{ deps AddManagerDeps }

type AddManagerDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
	AccountStatusPort    port.AccountStatusPort
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type AddManagerInput struct {
	Actor        principal.Principal
	SystemUserID string
	AccountID    int64 // of the new manager
}

type AddManagerOutput struct {
	SystemUser *domain.SystemUser
	AccessKeys []*domain.AccessKey // not expired
}

func NewAddManagerUsecase(deps AddManagerDeps) *AddManagerUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &AddManagerUsecase{deps: deps}
}

func (u *AddManagerUsecase) Run(ctx context.Context, input AddManagerInput) (_ AddManagerOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.AddManagerUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return AddManagerOutput{}, ErrNotFound
	}
	target := systemUserTarget(input.SystemUserID)
	details := map[string]any{"account_id": input.AccountID}

	// One transaction: Find locks the system user so that concurrent changes are not lost, and the
	// change and its audit record are saved together (ADR-012).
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
			return audit.DenyWith(ErrNotAllowedUpdate, actionAddManager, target, details)
		}

		// The account is looked up only after the permission check, so that someone who may not
		// change the system user learns nothing about accounts.
		account, err := domain.NewAccountID(input.AccountID)
		if err != nil {
			return ErrManagerNotFound
		}
		active, err := u.deps.AccountStatusPort.IsActive(ctx, input.AccountID)
		if err != nil {
			return err
		}
		if !active {
			return ErrManagerNotFound
		}
		added, err := systemUser.AddManager(account, u.deps.Now())
		if err != nil {
			return err
		}
		if err := u.deps.SystemUserRepository.Save(ctx, systemUser); err != nil {
			return err
		}

		if !added {
			return nil
		}
		return u.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: input.Actor.Audit(), Action: actionAddManager, Target: target, Result: audit.Success, Details: details,
		})
	})
	if err != nil {
		return AddManagerOutput{}, err
	}
	return AddManagerOutput{SystemUser: systemUser, AccessKeys: systemUser.AccessKeys(u.deps.Now())}, nil
}
