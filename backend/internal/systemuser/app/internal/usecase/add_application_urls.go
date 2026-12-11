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

// AddApplicationURLsUsecase: an admin or a manager adds application URLs to a system user
// (POST /api/v2/system-users/{id}/application-urls). A change that leaves the URLs as they were
// records nothing.
type AddApplicationURLsUsecase struct {
	deps    AddApplicationURLsDeps
	changer systemUserChanger
}

type AddApplicationURLsDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
	SystemUserRepository domain.SystemUserRepository
	// Now defaults to time.Now in microseconds; tests replace it.
	Now func() time.Time
}

type AddApplicationURLsInput struct {
	Actor           principal.Principal
	SystemUserID    string
	ApplicationURLs []string
}

type AddApplicationURLsOutput struct {
	SystemUserDetail
}

func NewAddApplicationURLsUsecase(deps AddApplicationURLsDeps) *AddApplicationURLsUsecase {
	deps.Now = nowOrDefault(deps.Now)
	return &AddApplicationURLsUsecase{
		deps:    deps,
		changer: newSystemUserChanger(deps.TransactorPort, deps.AuditLogPort, deps.SystemUserRepository),
	}
}

func (u *AddApplicationURLsUsecase) Run(ctx context.Context, input AddApplicationURLsInput) (_ AddApplicationURLsOutput, err error) {
	defer derrors.Wrap(&err, "systemuser.AddApplicationURLsUsecase.Run")
	systemUser, err := u.changer.change(ctx, input.Actor, input.SystemUserID, updateOp(input.SystemUserID),
		func(_ context.Context, systemUser *domain.SystemUser) (*audit.Event, error) {
			applicationURLs, err := domain.NewApplicationURLs(input.ApplicationURLs)
			if err != nil {
				return nil, err
			}
			before := urlStrings(systemUser)
			if err := systemUser.AddApplicationURLs(applicationURLs, u.deps.Now()); err != nil {
				return nil, err
			}
			return changed(map[string]any{"application_urls": before}, map[string]any{"application_urls": urlStrings(systemUser)}), nil
		})
	if err != nil {
		return AddApplicationURLsOutput{}, err
	}
	return AddApplicationURLsOutput{newSystemUserDetail(systemUser, u.deps.Now())}, nil
}
