package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// DeleteUnmanagedSystemUserInternalUsecase: when an admin deletes a user, the account context deletes
// the system users that the user alone managed (ADR-013 6).
type DeleteUnmanagedSystemUserInternalUsecase struct {
	deps DeleteUnmanagedSystemUserInternalDeps
}

type DeleteUnmanagedSystemUserInternalDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type DeleteUnmanagedSystemUserInternalInput struct {
	ActorID      int64 // of the admin
	SystemUserID string
}

func NewDeleteUnmanagedSystemUserInternalUsecase(deps DeleteUnmanagedSystemUserInternalDeps) *DeleteUnmanagedSystemUserInternalUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &DeleteUnmanagedSystemUserInternalUsecase{deps: deps}
}

func (u *DeleteUnmanagedSystemUserInternalUsecase) Run(ctx context.Context, input DeleteUnmanagedSystemUserInternalInput) (err error) {
	defer derrors.Wrap(&err, "systemuser.DeleteUnmanagedSystemUserInternalUsecase.Run")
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
		return systemUser.Delete(by, u.deps.Now())
	})
}
