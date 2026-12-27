package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// CreateAppUsecase: anyone signed in makes an app and becomes its first owner (POST /api/v3/apps,
// ADR-026 §1).
type CreateAppUsecase struct{ deps CreateAppDeps }

type CreateAppDeps struct {
	AppRepository domain.AppRepository
	// Schemes are what the server allows for the app's URL.
	Schemes domain.Schemes
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type CreateAppInput struct {
	Actor       principal.Principal
	Name        string
	Description string
	URL         string // empty for an app without one
}

type CreateAppOutput struct {
	App *domain.App
}

func NewCreateAppUsecase(deps CreateAppDeps) *CreateAppUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &CreateAppUsecase{deps: deps}
}

func (u *CreateAppUsecase) Run(ctx context.Context, in CreateAppInput) (_ CreateAppOutput, err error) {
	defer derrors.Wrap(&err, "client.CreateAppUsecase.Run")
	values, err := validateApp(in.Name, in.Description, in.URL, u.deps.Schemes)
	if err != nil {
		return CreateAppOutput{}, err
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return CreateAppOutput{}, err
	}
	id, err := u.deps.AppRepository.NextID(ctx)
	if err != nil {
		return CreateAppOutput{}, err
	}
	app, err := domain.NewApp(id, values, by, u.deps.Now())
	if err != nil {
		return CreateAppOutput{}, err
	}
	if err := u.deps.AppRepository.Create(ctx, app); err != nil {
		return CreateAppOutput{}, err
	}
	return CreateAppOutput{App: app}, nil
}
