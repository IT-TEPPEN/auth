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

// DeleteSystemUserUsecase: an admin or a manager deletes a system user (DELETE /api/v2/system-users/{id}).
// A system user that still has access keys is refused (domain.ErrHasAccessKeys).
type DeleteSystemUserUsecase struct {
	deps    DeleteSystemUserDeps
	changer systemUserChanger
}

type DeleteSystemUserDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to time.Now in microseconds; tests replace it.
	Now func() time.Time
}

type DeleteSystemUserInput struct {
	Actor        principal.Principal
	SystemUserID string
}

func NewDeleteSystemUserUsecase(deps DeleteSystemUserDeps) *DeleteSystemUserUsecase {
	deps.Now = nowOrDefault(deps.Now)
	return &DeleteSystemUserUsecase{
		deps:    deps,
		changer: newSystemUserChanger(deps.TransactorPort, deps.AuditLogPort, deps.SystemUserRepository),
	}
}

func (u *DeleteSystemUserUsecase) Run(ctx context.Context, input DeleteSystemUserInput) (err error) {
	defer derrors.Wrap(&err, "systemuser.DeleteSystemUserUsecase.Run")
	op := operation{action: actionDelete, target: systemUserTarget(input.SystemUserID), notAllowed: ErrNotAllowedDelete}
	_, err = u.changer.change(ctx, input.Actor, input.SystemUserID, op,
		func(_ context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
			if err := systemUser.Delete(u.deps.Now()); err != nil {
				return nil, err
			}
			return &audit.Event{Details: map[string]any{"name": systemUser.Name().String()}}, nil
		})
	return err
}
