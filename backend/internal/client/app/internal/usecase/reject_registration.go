package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RejectRegistrationUsecase: an administrator refuses a request for the approval
// (POST /api/v3/app-registrations/{user_code}/reject, ADR-026 §8).
type RejectRegistrationUsecase struct{ deps RejectRegistrationDeps }

type RejectRegistrationDeps struct {
	AppRepository domain.AppRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RejectRegistrationInput struct {
	Actor    principal.Principal
	UserCode string // from the path
}

type RejectRegistrationOutput struct {
	App          *domain.App // after the change
	Registration domain.Registration
}

func NewRejectRegistrationUsecase(deps RejectRegistrationDeps) *RejectRegistrationUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RejectRegistrationUsecase{deps: deps}
}

func (u *RejectRegistrationUsecase) Run(ctx context.Context, in RejectRegistrationInput) (_ RejectRegistrationOutput, err error) {
	defer derrors.Wrap(&err, "client.RejectRegistrationUsecase.Run")
	found, code, err := findRegistration(ctx, u.deps.AppRepository, in.UserCode)
	if err != nil {
		return RejectRegistrationOutput{}, err
	}
	if !in.Actor.IsAdmin() {
		return RejectRegistrationOutput{}, audit.Deny(ErrNotAllowedApproveApp, actionRejectRegistration, appTarget(found.ID()))
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return RejectRegistrationOutput{}, err
	}
	var rejected *domain.App
	err = u.deps.AppRepository.Update(ctx, found.ID(), func(app *domain.App) error {
		rejected = app
		return app.RejectRegistration(code, by, u.deps.Now())
	})
	if err != nil {
		return RejectRegistrationOutput{}, err
	}
	registration, _ := rejected.RegistrationOf(code)
	return RejectRegistrationOutput{App: rejected, Registration: registration}, nil
}
