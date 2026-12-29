package app

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// ResumeAppUsecase: an administrator lets a stopped app get tokens again
// (POST /api/v3/apps/{id}/resume, ADR-026 §4). People sign in to it anew.
type ResumeAppUsecase struct{ deps ResumeAppDeps }

type ResumeAppDeps struct {
	AppRepository domain.AppRepository
	AppTokensPort AppTokensPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ResumeAppInput struct {
	Actor principal.Principal
	AppID string // from the path
}

func NewResumeAppUsecase(deps ResumeAppDeps) *ResumeAppUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ResumeAppUsecase{deps: deps}
}

// Run does nothing to an app not stopped. It stops the refresh tokens once more: one issued while the
// app was being stopped would work again otherwise.
func (u *ResumeAppUsecase) Run(ctx context.Context, in ResumeAppInput) (err error) {
	defer derrors.Wrap(&err, "client.ResumeAppUsecase.Run")
	id, err := domain.NewAppID(in.AppID)
	if err != nil {
		return domain.ErrAppNotFound
	}
	if !in.Actor.IsAdmin() {
		return audit.Deny(ErrNotAllowedStopApp, actionResumeApp, appTarget(id))
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return err
	}
	return u.deps.AppRepository.Update(ctx, id, func(ctx context.Context, app *domain.App) error {
		if !app.IsStopped() {
			return nil
		}
		if err := app.Resume(by, u.deps.Now()); err != nil {
			return err
		}
		return u.deps.AppTokensPort.StopAll(ctx, id)
	})
}
