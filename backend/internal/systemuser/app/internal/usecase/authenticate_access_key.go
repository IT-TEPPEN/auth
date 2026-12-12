package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// AuthenticateAccessKeyUsecase: the session context asks whose access key a presented value is, to
// issue a token to the system user. The key must be usable (active and not expired); the system user's
// own state (stopped, deleted) is the caller's to check.
type AuthenticateAccessKeyUsecase struct{ deps AuthenticateAccessKeyDeps }

type AuthenticateAccessKeyDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type AuthenticateAccessKeyInput struct {
	AccessKey string // the value presented; only its hash is compared
}

type AuthenticateAccessKeyOutput struct {
	SystemUser *domain.SystemUser
}

func NewAuthenticateAccessKeyUsecase(deps AuthenticateAccessKeyDeps) *AuthenticateAccessKeyUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &AuthenticateAccessKeyUsecase{deps: deps}
}

// Run returns domain.ErrInvalidAccessKey for a value that matches no usable key.
func (u *AuthenticateAccessKeyUsecase) Run(ctx context.Context, input AuthenticateAccessKeyInput) (_ AuthenticateAccessKeyOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.AuthenticateAccessKeyUsecase.Run")
	hash := domain.HashAccessKey(input.AccessKey)
	systemUser, err := u.deps.SystemUserRepository.FindByAccessKey(ctx, hash)
	if err != nil {
		return AuthenticateAccessKeyOutput{}, err
	}
	if systemUser == nil {
		return AuthenticateAccessKeyOutput{}, domain.ErrInvalidAccessKey
	}
	if _, err := systemUser.Authenticate(hash, u.deps.Now()); err != nil {
		return AuthenticateAccessKeyOutput{}, err
	}
	return AuthenticateAccessKeyOutput{SystemUser: systemUser}, nil
}
