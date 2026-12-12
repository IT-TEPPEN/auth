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

// DeleteSystemUserWithAccessKeysUsecase: when an admin deletes a user who alone managed a system user,
// the account context deletes that system user with its access keys (ADR-013 6). The API's delete
// (DeleteSystemUserUsecase) still refuses a system user that has keys.
type DeleteSystemUserWithAccessKeysUsecase struct {
	deps DeleteSystemUserWithAccessKeysDeps
}

type DeleteSystemUserWithAccessKeysDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type DeleteSystemUserWithAccessKeysInput struct {
	Actor        principal.Principal
	SystemUserID string
}

func NewDeleteSystemUserWithAccessKeysUsecase(deps DeleteSystemUserWithAccessKeysDeps) *DeleteSystemUserWithAccessKeysUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &DeleteSystemUserWithAccessKeysUsecase{deps: deps}
}

func (u *DeleteSystemUserWithAccessKeysUsecase) Run(ctx context.Context, input DeleteSystemUserWithAccessKeysInput) (err error) {
	defer derrors.Wrap(&err, "systemuser.DeleteSystemUserWithAccessKeysUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return ErrNotFound
	}
	target := systemUserTarget(input.SystemUserID)

	// One transaction: Find locks the system user so that concurrent changes are not lost, and the
	// deletion and its audit record are saved together (ADR-012). Called by the account context, it
	// joins the transaction that deletes the user.
	return u.deps.TransactorPort.WithinTx(ctx, func(ctx context.Context) error {
		systemUser, err := u.deps.SystemUserRepository.Find(ctx, id)
		if err != nil {
			return err
		}
		if systemUser == nil || systemUser.IsDeleted() {
			return ErrNotFound
		}
		if !mayChange(input.Actor, systemUser) {
			return audit.DenyWith(ErrNotAllowedDelete, actionDelete, target, nil)
		}

		removedAccessKeys, err := systemUser.DeleteWithAccessKeys(u.deps.Now())
		if err != nil {
			return err
		}
		if err := u.deps.SystemUserRepository.Save(ctx, systemUser); err != nil {
			return err
		}
		return u.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: input.Actor.Audit(), Action: actionDelete, Target: target, Result: audit.Success,
			Details: map[string]any{"name": systemUser.Name().String(), "removed_access_keys": removedAccessKeys},
		})
	})
}
