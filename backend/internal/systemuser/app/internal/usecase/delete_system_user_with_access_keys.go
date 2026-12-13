package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// DeleteSystemUserWithAccessKeysUsecase: when an admin deletes a user who alone managed a system user,
// the account context deletes that system user with its access keys (ADR-013 6). The API's delete
// (DeleteSystemUserUsecase) still refuses a system user that has keys.
type DeleteSystemUserWithAccessKeysUsecase struct {
	deps DeleteSystemUserWithAccessKeysDeps
}

type DeleteSystemUserWithAccessKeysDeps struct {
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

	return u.deps.SystemUserRepository.Update(ctx, id, func(systemUser *domain.SystemUser) error {
		if systemUser.IsDeleted() {
			return ErrNotFound
		}
		by, allowed := changerOf(input.Actor, systemUser)
		if !allowed {
			return audit.DenyWith(ErrNotAllowedDelete, actionDelete, target, nil)
		}
		return systemUser.DeleteWithAccessKeys(by, u.deps.Now())
	})
}
