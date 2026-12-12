package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// ListAccessKeysUsecase: anyone signed in lists a system user's keys that have not expired
// (GET /api/v2/system-users/{id}/access-keys). Key values are never returned. As in the Python
// version, an unknown system user has no keys (not an error), and a deleted one still lists its keys.
type ListAccessKeysUsecase struct{ deps ListAccessKeysDeps }

type ListAccessKeysDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type ListAccessKeysInput struct {
	SystemUserID string
}

type ListAccessKeysOutput struct {
	AccessKeys []*domain.AccessKey // not expired
}

func NewListAccessKeysUsecase(deps ListAccessKeysDeps) *ListAccessKeysUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &ListAccessKeysUsecase{deps: deps}
}

func (u *ListAccessKeysUsecase) Run(ctx context.Context, input ListAccessKeysInput) (_ ListAccessKeysOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.ListAccessKeysUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return ListAccessKeysOutput{}, nil
	}
	systemUser, err := u.deps.SystemUserRepository.Find(ctx, id)
	if err != nil {
		return ListAccessKeysOutput{}, err
	}
	if systemUser == nil {
		return ListAccessKeysOutput{}, nil
	}
	return ListAccessKeysOutput{AccessKeys: systemUser.AccessKeys(u.deps.Now())}, nil
}
