package app

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// StopAppUsecase: an administrator stops an app (POST /api/v3/apps/{id}/stop, ADR-026 §4). It gets no
// new token, and its refresh tokens stop for good.
type StopAppUsecase struct{ deps StopAppDeps }

type StopAppDeps struct {
	AppRepository domain.AppRepository
	AppTokensPort AppTokensPort
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type StopAppInput struct {
	Actor principal.Principal
	AppID string // from the path
}

func NewStopAppUsecase(deps StopAppDeps) *StopAppUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &StopAppUsecase{deps: deps}
}

// Run does nothing to an app already stopped.
func (u *StopAppUsecase) Run(ctx context.Context, in StopAppInput) (err error) {
	defer derrors.Wrap(&err, "client.StopAppUsecase.Run")
	id, err := domain.NewAppID(in.AppID)
	if err != nil {
		return domain.ErrAppNotFound
	}
	if !in.Actor.IsAdmin() {
		return audit.Deny(ErrNotAllowedStopApp, actionStopApp, appTarget(id))
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return err
	}
	return u.deps.AppRepository.Update(ctx, id, func(ctx context.Context, app *domain.App) error {
		if err := app.Stop(by, u.deps.Now()); err != nil {
			return err
		}
		return u.deps.AppTokensPort.StopAll(ctx, id)
	})
}
