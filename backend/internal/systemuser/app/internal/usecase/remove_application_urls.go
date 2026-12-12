package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// RemoveApplicationURLsUsecase: an admin or a manager removes application URLs from a system user that is not deleted
// (DELETE /api/v2/system-users/{id}/application-urls). A change that leaves the URLs as they were
// records nothing.
type RemoveApplicationURLsUsecase struct{ deps RemoveApplicationURLsDeps }

type RemoveApplicationURLsDeps struct {
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to microsecondNow; tests replace it.
	Now func() time.Time
}

type RemoveApplicationURLsInput struct {
	Actor           principal.Principal
	SystemUserID    string
	ApplicationURLs []string
}

type RemoveApplicationURLsOutput struct {
	SystemUser *domain.SystemUser
	AccessKeys []*domain.AccessKey // not expired
}

func NewRemoveApplicationURLsUsecase(deps RemoveApplicationURLsDeps) *RemoveApplicationURLsUsecase {
	if deps.Now == nil {
		deps.Now = microsecondNow
	}
	return &RemoveApplicationURLsUsecase{deps: deps}
}

func (u *RemoveApplicationURLsUsecase) Run(ctx context.Context, input RemoveApplicationURLsInput) (_ RemoveApplicationURLsOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.RemoveApplicationURLsUsecase.Run")
	id, err := domain.NewID(input.SystemUserID)
	if err != nil {
		return RemoveApplicationURLsOutput{}, ErrNotFound
	}
	applicationURLs, err := domain.NewApplicationURLs(input.ApplicationURLs)
	if err != nil {
		return RemoveApplicationURLsOutput{}, err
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
		return systemUser.RemoveApplicationURLs(by, applicationURLs, u.deps.Now())
	})
	if err != nil {
		return RemoveApplicationURLsOutput{}, err
	}
	return RemoveApplicationURLsOutput{SystemUser: systemUser, AccessKeys: systemUser.AccessKeys(u.deps.Now())}, nil
}
