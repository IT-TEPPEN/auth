package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// DeleteUnmanagedSystemUserUsecase: when an admin deletes a user, the account context deletes the
// system users that the user alone managed (ADR-013 6). It checks no permission: the caller does.
type DeleteUnmanagedSystemUserUsecase struct {
	deps DeleteUnmanagedSystemUserDeps
}

type DeleteUnmanagedSystemUserDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type DeleteUnmanagedSystemUserInput struct {
	ActorID      int64 // of the admin
	SystemUserID string
}

func NewDeleteUnmanagedSystemUserUsecase(deps DeleteUnmanagedSystemUserDeps) *DeleteUnmanagedSystemUserUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &DeleteUnmanagedSystemUserUsecase{deps: deps}
}

func (u *DeleteUnmanagedSystemUserUsecase) Run(ctx context.Context, input DeleteUnmanagedSystemUserInput) (err error) {
	defer derrors.Wrap(&err, "systemuser.DeleteUnmanagedSystemUserUsecase.Run")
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
