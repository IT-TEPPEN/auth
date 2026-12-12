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
type DeleteSystemUserUsecase struct{ deps DeleteSystemUserDeps }

type DeleteSystemUserDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type DeleteSystemUserInput struct {
	Actor        principal.Principal
	SystemUserID string
}

func NewDeleteSystemUserUsecase(deps DeleteSystemUserDeps) *DeleteSystemUserUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &DeleteSystemUserUsecase{deps: deps}
}

func (u *DeleteSystemUserUsecase) Run(ctx context.Context, input DeleteSystemUserInput) (err error) {
	defer derrors.Wrap(&err, "systemuser.DeleteSystemUserUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return ErrNotFound
	}

	// One transaction: Find locks the system user so that concurrent changes are not lost, and the
	// change and its audit record are saved together (ADR-012).
	return u.deps.TransactorPort.WithinTx(ctx, func(ctx context.Context) error {
		systemUser, err := u.deps.SystemUserRepository.Find(ctx, id)
		if err != nil {
			return err
		}
		if systemUser == nil || systemUser.IsDeleted() {
			return ErrNotFound
		}
		if !mayChange(input.Actor, systemUser) {
			return audit.DenyWith(ErrNotAllowedDelete, actionDelete, systemUserTarget(input.SystemUserID), nil)
		}

		if err := systemUser.Delete(u.deps.Now()); err != nil {
			return err
		}
		if err := u.deps.SystemUserRepository.Save(ctx, systemUser); err != nil {
			return err
		}
		return u.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: input.Actor.Audit(), Action: actionDelete, Target: systemUserTarget(input.SystemUserID), Result: audit.Success,
			Details: map[string]any{"name": systemUser.Name().String()},
		})
	})
}
