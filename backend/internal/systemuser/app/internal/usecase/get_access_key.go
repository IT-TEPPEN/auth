package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// GetAccessKeyUsecase: anyone signed in reads one of a system user's keys that has not expired
// (GET /api/v2/system-users/{id}/access-keys/{key_id}). The key's value is never returned. A deleted
// system user's keys can be read, as in the Python version.
type GetAccessKeyUsecase struct{ deps GetAccessKeyDeps }

type GetAccessKeyDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type GetAccessKeyInput struct {
	SystemUserID string
	AccessKeyID  string
}

type GetAccessKeyOutput struct {
	AccessKey *domain.AccessKey
}

func NewGetAccessKeyUsecase(deps GetAccessKeyDeps) *GetAccessKeyUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &GetAccessKeyUsecase{deps: deps}
}

// Run looks for the system user before the key: an unknown system user is ErrNotFound whatever the
// key's ID is.
func (u *GetAccessKeyUsecase) Run(ctx context.Context, input GetAccessKeyInput) (_ GetAccessKeyOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.GetAccessKeyUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return GetAccessKeyOutput{}, ErrNotFound
	}
	systemUser, err := u.deps.SystemUserRepository.Find(ctx, id)
	if err != nil {
		return GetAccessKeyOutput{}, err
	}
	if systemUser == nil {
		return GetAccessKeyOutput{}, ErrNotFound
	}
	accessKeyID, err := domain.NewAccessKeyID(input.AccessKeyID)
	if err != nil {
		return GetAccessKeyOutput{}, domain.ErrAccessKeyNotFound
	}
	accessKey, err := systemUser.AccessKey(accessKeyID, u.deps.Now())
	if err != nil {
		return GetAccessKeyOutput{}, err
	}
	return GetAccessKeyOutput{AccessKey: accessKey}, nil
}
