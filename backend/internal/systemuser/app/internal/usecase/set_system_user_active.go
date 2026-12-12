package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// SetSystemUserActiveUsecase: an admin or a manager stops a system user that is not deleted (its
// access keys no longer get tokens, ADR-013) or lets it run again
// (PATCH /api/v2/system-users/{id}/active/{is_active}). The account context stops the system users
// of a user it deactivates. Repeating it changes nothing and records nothing.
type SetSystemUserActiveUsecase struct{ deps SetSystemUserActiveDeps }

type SetSystemUserActiveDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type SetSystemUserActiveInput struct {
	Actor        principal.Principal
	SystemUserID string
	Active       bool
}

type SetSystemUserActiveOutput struct {
	SystemUser *domain.SystemUser
	AccessKeys []*domain.AccessKey // not expired
}

func NewSetSystemUserActiveUsecase(deps SetSystemUserActiveDeps) *SetSystemUserActiveUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &SetSystemUserActiveUsecase{deps: deps}
}

func (u *SetSystemUserActiveUsecase) Run(ctx context.Context, input SetSystemUserActiveInput) (_ SetSystemUserActiveOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.SetSystemUserActiveUsecase.Run")
	action := actionDeactivate
	if input.Active {
		action = actionReactivate
	}
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return SetSystemUserActiveOutput{}, ErrNotFound
	}

	var systemUser *domain.SystemUser
	for {
		err = u.deps.TransactorPort.WithinTx(ctx, func(ctx context.Context) error {
			systemUser, err = u.deps.SystemUserRepository.Find(ctx, id)
			if err != nil {
				return err
			}
			if systemUser == nil || systemUser.IsDeleted() {
				return ErrNotFound
			}
			if !mayChange(input.Actor, systemUser) {
				return audit.DenyWith(ErrNotAllowedUpdate, action, systemUserTarget(input.SystemUserID), nil)
			}

			changed, err := systemUser.SetActive(input.Active, u.deps.Now())
			if err != nil {
				return err
			}
			if err := u.deps.SystemUserRepository.Save(ctx, systemUser); err != nil {
				return err
			}
			if !changed {
				return nil
			}
			return u.deps.AuditLogPort.Record(ctx, audit.Event{
				Actor: input.Actor.Audit(), Action: action, Target: systemUserTarget(input.SystemUserID), Result: audit.Success,
				Details: map[string]any{
					"before": map[string]any{"is_active": !input.Active}, "after": map[string]any{"is_active": input.Active},
				},
			})
		})
		if !errors.Is(err, domain.ErrConflict) {
			break
		}
	}
	if err != nil {
		return SetSystemUserActiveOutput{}, err
	}
	return SetSystemUserActiveOutput{SystemUser: systemUser, AccessKeys: systemUser.AccessKeys(u.deps.Now())}, nil
}
