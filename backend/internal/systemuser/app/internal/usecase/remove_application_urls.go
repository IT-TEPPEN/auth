package usecase

import (
	"context"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/systemuser/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/systemuser/domain"
)

// RemoveApplicationURLsUsecase: an admin or a manager removes application URLs from a system user that is not deleted
// (DELETE /api/v2/system-users/{id}/application-urls). A change that leaves the URLs as they were
// records nothing.
type RemoveApplicationURLsUsecase struct{ deps RemoveApplicationURLsDeps }

type RemoveApplicationURLsDeps struct {
	TransactorPort       port.TransactorPort
	AuditLogPort         port.AuditLogPort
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

	// One transaction: Find locks the system user so that concurrent changes are not lost, and the
	// change and its audit record are saved together (ADR-012).
	var systemUser *domain.SystemUser
	err = u.deps.TransactorPort.WithinTx(ctx, func(ctx context.Context) error {
		systemUser, err = u.deps.SystemUserRepository.Find(ctx, id)
		if err != nil {
			return err
		}
		if systemUser == nil || systemUser.IsDeleted() {
			return ErrNotFound
		}
		if !mayChange(input.Actor, systemUser) {
			return audit.DenyWith(ErrNotAllowedUpdate, actionUpdate, systemUserTarget(input.SystemUserID), nil)
		}

		before := urlStrings(systemUser)
		if err := systemUser.RemoveApplicationURLs(applicationURLs, u.deps.Now()); err != nil {
			return err
		}
		if err := u.deps.SystemUserRepository.Save(ctx, systemUser); err != nil {
			return err
		}

		after := urlStrings(systemUser)
		if slices.Equal(before, after) {
			return nil
		}
		return u.deps.AuditLogPort.Record(ctx, audit.Event{
			Actor: input.Actor.Audit(), Action: actionUpdate, Target: systemUserTarget(input.SystemUserID), Result: audit.Success,
			Details: map[string]any{
				"before": map[string]any{"application_urls": before}, "after": map[string]any{"application_urls": after},
			},
		})
	})
	if err != nil {
		return RemoveApplicationURLsOutput{}, err
	}
	return RemoveApplicationURLsOutput{SystemUser: systemUser, AccessKeys: systemUser.AccessKeys(u.deps.Now())}, nil
}
