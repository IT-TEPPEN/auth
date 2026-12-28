package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// DeactivateUnmanagedSystemUserInternalUsecase: when an admin deactivates a user, the account context
// stops the system users that the user alone managed (ADR-013 6), whatever their version. Repeating it
// changes nothing and records nothing.
type DeactivateUnmanagedSystemUserInternalUsecase struct {
	deps DeactivateUnmanagedSystemUserInternalDeps
}

type DeactivateUnmanagedSystemUserInternalDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type DeactivateUnmanagedSystemUserInternalInput struct {
	ActorID      int64 // of the admin
	SystemUserID string
}

func NewDeactivateUnmanagedSystemUserInternalUsecase(deps DeactivateUnmanagedSystemUserInternalDeps) *DeactivateUnmanagedSystemUserInternalUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &DeactivateUnmanagedSystemUserInternalUsecase{deps: deps}
}

func (u *DeactivateUnmanagedSystemUserInternalUsecase) Run(ctx context.Context, input DeactivateUnmanagedSystemUserInternalInput) (err error) {
	defer derrors.Wrap(&err, "systemuser.DeactivateUnmanagedSystemUserInternalUsecase.Run")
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
