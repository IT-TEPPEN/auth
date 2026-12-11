package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// GetSystemUserUsecase: anyone signed in reads a system user with its unexpired keys
// (GET /api/v2/system-users/{id}); the session context reads it to issue tokens. Deleted system
// users are returned too.
type GetSystemUserUsecase struct{ deps GetSystemUserDeps }

type GetSystemUserDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to time.Now in microseconds; tests replace it.
	Now func() time.Time
}

type GetSystemUserInput struct {
	SystemUserID string
}

type GetSystemUserOutput struct {
	SystemUserDetail
}

func NewGetSystemUserUsecase(deps GetSystemUserDeps) *GetSystemUserUsecase {
	deps.Now = nowOrDefault(deps.Now)
	return &GetSystemUserUsecase{deps: deps}
}

func (u *GetSystemUserUsecase) Run(ctx context.Context, input GetSystemUserInput) (_ GetSystemUserOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.GetSystemUserUsecase.Run")
	systemUser, err := findSystemUser(ctx, u.deps.SystemUserRepository, input.SystemUserID, true)
	if err != nil {
		return GetSystemUserOutput{}, err
	}
	return GetSystemUserOutput{newSystemUserDetail(systemUser, u.deps.Now())}, nil
}
