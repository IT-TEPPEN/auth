package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// DeactivateUnmanagedSystemUserUsecase: when an admin deactivates a user, the account context stops the
// system users that the user alone managed (ADR-013 6), whatever their version. Repeating it changes
// nothing and records nothing. It checks no permission: the caller does.
type DeactivateUnmanagedSystemUserUsecase struct {
	deps DeactivateUnmanagedSystemUserDeps
}

type DeactivateUnmanagedSystemUserDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type DeactivateUnmanagedSystemUserInput struct {
	ActorID      int64 // of the admin
	SystemUserID string
}

func NewDeactivateUnmanagedSystemUserUsecase(deps DeactivateUnmanagedSystemUserDeps) *DeactivateUnmanagedSystemUserUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &DeactivateUnmanagedSystemUserUsecase{deps: deps}
}

func (u *DeactivateUnmanagedSystemUserUsecase) Run(ctx context.Context, input DeactivateUnmanagedSystemUserInput) (err error) {
	defer derrors.Wrap(&err, "systemuser.DeactivateUnmanagedSystemUserUsecase.Run")
	by, err := domain.NewAccountID(input.ActorID)
	if err != nil {
		return err
	}
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return ErrNotFound
	}
	return u.deps.SystemUserRepository.Update(ctx, id, func(_ context.Context, systemUser *domain.SystemUser) error {
		if systemUser.IsDeleted() {
			return ErrNotFound
		}
		return systemUser.SetActive(by, false, u.deps.Now())
	})
}
