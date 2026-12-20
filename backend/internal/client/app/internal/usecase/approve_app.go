package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// ApproveAppUsecase: an administrator approves the app with the key of the request whose user code
// they were told (POST /api/v3/app-registrations/{user_code}/approve, ADR-026 §8).
type ApproveAppUsecase struct{ deps ApproveAppDeps }

type ApproveAppDeps struct {
	AppRepository domain.AppRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ApproveAppInput struct {
	Actor    principal.Principal
	UserCode string // from the path
}

type ApproveAppOutput struct {
	App          *domain.App // after the change
	Registration domain.Registration
}

func NewApproveAppUsecase(deps ApproveAppDeps) *ApproveAppUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ApproveAppUsecase{deps: deps}
}

func (u *ApproveAppUsecase) Run(ctx context.Context, in ApproveAppInput) (_ ApproveAppOutput, err error) {
	defer derrors.Wrap(&err, "client.ApproveAppUsecase.Run")
	found, code, err := findRegistration(ctx, u.deps.AppRepository, in.UserCode)
	if err != nil {
		return ApproveAppOutput{}, err
	}
	if !in.Actor.IsAdmin() {
		return ApproveAppOutput{}, audit.Deny(ErrNotAllowedApproveApp, actionApproveApp, appTarget(found.ID()))
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return ApproveAppOutput{}, err
	}
	var approved *domain.App
	err = u.deps.AppRepository.Update(ctx, found.ID(), func(app *domain.App) error {
		approved = app
		return app.Approve(code, by, u.deps.Now())
	})
	if err != nil {
		return ApproveAppOutput{}, err
	}
	registration, _ := approved.RegistrationOf(code)
	return ApproveAppOutput{App: approved, Registration: registration}, nil
}
