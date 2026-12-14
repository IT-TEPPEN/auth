package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RegisterAPIUsecase: an administrator registers an API that receives tokens (POST /api/v3/apis,
// ADR-025). Input errors are answered before the permission, like the other use cases.
type RegisterAPIUsecase struct{ deps RegisterAPIDeps }

type RegisterAPIDeps struct {
	APIRepository domain.APIRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RegisterAPIInput struct {
	Actor principal.Principal
	API   domain.APIInput
	// Schemes is domain.HTTPOrHTTPS in development, else domain.HTTPSOnly.
	Schemes domain.Schemes
}

type RegisterAPIOutput struct {
	API *domain.API
}

func NewRegisterAPIUsecase(deps RegisterAPIDeps) *RegisterAPIUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RegisterAPIUsecase{deps: deps}
}

func (u *RegisterAPIUsecase) Run(ctx context.Context, in RegisterAPIInput) (_ RegisterAPIOutput, err error) {
	defer derrors.Wrap(&err, "client.RegisterAPIUsecase.Run")
	values, err := domain.ValidateAPI(in.API, in.Schemes)
	if err != nil {
		return RegisterAPIOutput{}, err
	}
	if !in.Actor.IsAdmin() {
		return RegisterAPIOutput{}, audit.Deny(ErrNotAllowedRegisterAPI, actionCreateAPI, nil)
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return RegisterAPIOutput{}, err
	}
	id, err := u.deps.APIRepository.NextID(ctx)
	if err != nil {
		return RegisterAPIOutput{}, err
	}
	api, err := domain.NewAPI(id, values, by, u.deps.Now())
	if err != nil {
		return RegisterAPIOutput{}, err
	}
	if err := u.deps.APIRepository.Create(ctx, api); err != nil {
		return RegisterAPIOutput{}, err
	}
	return RegisterAPIOutput{API: api}, nil
}
