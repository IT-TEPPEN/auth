package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// GetSystemUserUsecase: anyone signed in reads a system user with its unexpired keys
// (GET /api/v2/system-users/{id}); the session context reads it to issue tokens. Deleted system
// users are returned too, as in the Python version.
type GetSystemUserUsecase struct{ deps GetSystemUserDeps }

type GetSystemUserDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type GetSystemUserInput struct {
	SystemUserID string
}

type GetSystemUserOutput struct {
	SystemUser *domain.SystemUser
	AccessKeys []*domain.AccessKey // not expired
}

func NewGetSystemUserUsecase(deps GetSystemUserDeps) *GetSystemUserUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &GetSystemUserUsecase{deps: deps}
}

func (u *GetSystemUserUsecase) Run(ctx context.Context, input GetSystemUserInput) (_ GetSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.GetSystemUserUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return GetSystemUserOutput{}, ErrNotFound
	}
	systemUser, err := u.deps.SystemUserRepository.Find(ctx, id)
	if err != nil {
		return GetSystemUserOutput{}, err
	}
	if systemUser == nil {
		return GetSystemUserOutput{}, ErrNotFound
	}
	return GetSystemUserOutput{SystemUser: systemUser, AccessKeys: systemUser.AccessKeys(u.deps.Now())}, nil
}
