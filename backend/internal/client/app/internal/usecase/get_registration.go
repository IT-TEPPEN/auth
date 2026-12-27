package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// GetRegistrationUsecase: an owner reads the registration their app started, before requesting the
// approval with it, and an administrator before deciding on it
// (GET /api/v3/app-registrations/{user_code}, ADR-026 §8).
type GetRegistrationUsecase struct{ deps GetRegistrationDeps }

type GetRegistrationDeps struct {
	AppRepository domain.AppRepository
}

type GetRegistrationInput struct {
	Actor    principal.Principal
	UserCode string // from the path
}

type GetRegistrationOutput struct {
	App          *domain.App
	Registration domain.Registration
}

func NewGetRegistrationUsecase(deps GetRegistrationDeps) *GetRegistrationUsecase {
	return &GetRegistrationUsecase{deps: deps}
}

func (u *GetRegistrationUsecase) Run(ctx context.Context, in GetRegistrationInput) (_ GetRegistrationOutput, err error) {
	defer derrors.Wrap(&err, "client.GetRegistrationUsecase.Run")
	app, code, err := findRegistration(ctx, u.deps.AppRepository, in.UserCode)
	if err != nil {
		return GetRegistrationOutput{}, err
	}
	if !isOwnerOrAdmin(in.Actor, app) {
		return GetRegistrationOutput{}, audit.Deny(ErrNotAllowedReadRegistration, actionReadRegistration, appTarget(app.ID()))
	}
	registration, _ := app.RegistrationOf(code)
	return GetRegistrationOutput{App: app, Registration: registration}, nil
}

// findRegistration returns the app with the request, or domain.ErrRegistrationNotFound.
func findRegistration(ctx context.Context, apps domain.AppRepository, userCode string) (*domain.App, domain.UserCode, error) {
	code, err := domain.NewUserCode(userCode)
	if err != nil {
		return nil, domain.UserCode{}, domain.ErrRegistrationNotFound
	}
	app, err := apps.FindByUserCode(ctx, code)
	if err != nil {
		return nil, domain.UserCode{}, err
	}
	if app == nil {
		return nil, domain.UserCode{}, domain.ErrRegistrationNotFound
	}
	return app, code, nil
}
