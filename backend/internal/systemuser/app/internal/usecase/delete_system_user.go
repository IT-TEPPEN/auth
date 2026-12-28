package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// DeleteSystemUserUsecase: an admin or a manager deletes a system user (DELETE /api/v3/system-users/{id}).
// The account context deletes the system users that a user it deletes alone managed (ADR-013 6).
type DeleteSystemUserUsecase struct{ deps DeleteSystemUserDeps }

type DeleteSystemUserDeps struct {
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

	return u.deps.SystemUserRepository.Update(ctx, id, func(_ context.Context, systemUser *domain.SystemUser) error {
		if systemUser.IsDeleted() {
			return ErrNotFound
		}
		by, allowed := changerOf(input.Actor, systemUser)
		if !allowed {
			return audit.DenyWith(ErrNotAllowedDelete, actionDelete, systemUserTarget(input.SystemUserID), nil)
		}
		return systemUser.Delete(by, u.deps.Now())
	})
}
