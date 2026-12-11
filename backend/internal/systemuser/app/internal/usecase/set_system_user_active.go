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

// SetSystemUserActiveUsecase: an admin or a manager stops a system user (its access keys no longer
// get tokens, ADR-013) or lets it run again (PATCH /api/v2/system-users/{id}/active/{is_active}).
// The account context stops the system users of a user it deactivates. Repeating it changes nothing
// and records nothing.
type SetSystemUserActiveUsecase struct {
	deps    SetSystemUserActiveDeps
	changer systemUserChanger
}

type SetSystemUserActiveDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to time.Now in microseconds; tests replace it.
	Now func() time.Time
}

type SetSystemUserActiveInput struct {
	Actor        principal.Principal
	SystemUserID string
	Active       bool
}

type SetSystemUserActiveOutput struct {
	SystemUserDetail
}

func NewSetSystemUserActiveUsecase(deps SetSystemUserActiveDeps) *SetSystemUserActiveUsecase {
	deps.Now = nowOrDefault(deps.Now)
	return &SetSystemUserActiveUsecase{
		deps:    deps,
		changer: newSystemUserChanger(deps.TransactorPort, deps.AuditLogPort, deps.SystemUserRepository),
	}
}

func (u *SetSystemUserActiveUsecase) Run(ctx context.Context, input SetSystemUserActiveInput) (_ SetSystemUserActiveOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.SetSystemUserActiveUsecase.Run")
	op := operation{action: actionDeactivate, target: systemUserTarget(input.SystemUserID), notAllowed: ErrNotAllowedUpdate}
	if input.Active {
		op.action = actionReactivate
	}
	systemUser, err := u.changer.change(ctx, input.Actor, input.SystemUserID, op,
		func(_ context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
			if changed, err := systemUser.SetActive(input.Active, u.deps.Now()); err != nil || !changed {
				return nil, err
			}
			return &audit.Event{Details: map[string]any{
				"before": map[string]any{"is_active": !input.Active}, "after": map[string]any{"is_active": input.Active},
			}}, nil
		})
	if err != nil {
		return SetSystemUserActiveOutput{}, err
	}
	return SetSystemUserActiveOutput{newSystemUserDetail(systemUser, u.deps.Now())}, nil
}
