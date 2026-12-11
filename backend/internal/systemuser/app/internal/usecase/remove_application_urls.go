package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// RemoveApplicationURLsUsecase: an admin or a manager removes application URLs from a system user
// (DELETE /api/v2/system-users/{id}/application-urls). A change that leaves the URLs as they were
// records nothing.
type RemoveApplicationURLsUsecase struct {
	deps    RemoveApplicationURLsDeps
	changer systemUserChanger
}

type RemoveApplicationURLsDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to time.Now in microseconds; tests replace it.
	Now func() time.Time
}

type RemoveApplicationURLsInput struct {
	Actor           principal.Principal
	SystemUserID    string
	ApplicationURLs []string
}

type RemoveApplicationURLsOutput struct {
	SystemUserDetail
}

func NewRemoveApplicationURLsUsecase(deps RemoveApplicationURLsDeps) *RemoveApplicationURLsUsecase {
	deps.Now = nowOrDefault(deps.Now)
	return &RemoveApplicationURLsUsecase{
		deps:    deps,
		changer: newSystemUserChanger(deps.TransactorPort, deps.AuditLogPort, deps.SystemUserRepository),
	}
}

func (u *RemoveApplicationURLsUsecase) Run(ctx context.Context, input RemoveApplicationURLsInput) (_ RemoveApplicationURLsOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.RemoveApplicationURLsUsecase.Run")
	systemUser, err := u.changer.change(ctx, input.Actor, input.SystemUserID, updateOp(input.SystemUserID),
		func(_ context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
			applicationURLs, err := domain.NewApplicationURLs(input.ApplicationURLs)
			if err != nil {
				return nil, err
			}
			before := urlStrings(systemUser)
			if err := systemUser.RemoveApplicationURLs(applicationURLs, u.deps.Now()); err != nil {
				return nil, err
			}
			return changed(map[string]any{"application_urls": before}, map[string]any{"application_urls": urlStrings(systemUser)}), nil
		})
	if err != nil {
		return RemoveApplicationURLsOutput{}, err
	}
	return RemoveApplicationURLsOutput{newSystemUserDetail(systemUser, u.deps.Now())}, nil
}
