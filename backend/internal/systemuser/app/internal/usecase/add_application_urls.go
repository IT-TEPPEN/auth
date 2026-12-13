package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// AddApplicationURLsUsecase: an admin or a manager adds application URLs to a system user that is not deleted
// (POST /api/v2/system-users/{id}/application-urls). A change that leaves the URLs as they were
// records nothing.
type AddApplicationURLsUsecase struct{ deps AddApplicationURLsDeps }

type AddApplicationURLsDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type AddApplicationURLsInput struct {
	Actor           principal.Principal
	SystemUserID    string
	ApplicationURLs []string
}

type AddApplicationURLsOutput struct {
	SystemUser *domain.SystemUser
	AccessKeys []*domain.AccessKey // not expired
}

func NewAddApplicationURLsUsecase(deps AddApplicationURLsDeps) *AddApplicationURLsUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &AddApplicationURLsUsecase{deps: deps}
}

func (u *AddApplicationURLsUsecase) Run(ctx context.Context, input AddApplicationURLsInput) (_ AddApplicationURLsOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.AddApplicationURLsUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return AddApplicationURLsOutput{}, ErrNotFound
	}
	applicationURLs, err := domain.NewApplicationURLs(input.ApplicationURLs)
	if err != nil {
		return AddApplicationURLsOutput{}, err
	}

	var systemUser *domain.SystemUser
	err = u.deps.SystemUserRepository.Update(ctx, id, func(found *domain.SystemUser) error {
		systemUser = found
		if systemUser.IsDeleted() {
			return ErrNotFound
		}
		by, allowed := changerOf(input.Actor, systemUser)
		if !allowed {
			return audit.DenyWith(ErrNotAllowedUpdate, actionUpdate, systemUserTarget(input.SystemUserID), nil)
		}
		return systemUser.AddApplicationURLs(by, applicationURLs, u.deps.Now())
	})
	if err != nil {
		return AddApplicationURLsOutput{}, err
	}
	return AddApplicationURLsOutput{SystemUser: systemUser, AccessKeys: systemUser.AccessKeys(u.deps.Now())}, nil
}
