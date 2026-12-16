package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RegisterAPIUsecase: an owner of an app, or an administrator, makes the app's API (POST
// /api/v3/apis, ADR-026 §1). The identifier is issued from ISSUER_URL (ADR-026 §6). Input errors
// are answered before the permission, like the other use cases.
type RegisterAPIUsecase struct{ deps RegisterAPIDeps }

type RegisterAPIDeps struct {
	APIRepository domain.APIRepository
	AppRepository domain.AppRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RegisterAPIInput struct {
	Actor principal.Principal
	AppID string
	API   domain.APIInput
	// IssuerURL is ISSUER_URL; empty when it is not set.
	IssuerURL string
	// Schemes is domain.HTTPOrHTTPS where http URLs are allowed, else domain.HTTPSOnly.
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
	values, err := domain.ValidateAPI(in.API)
	if err != nil {
		return RegisterAPIOutput{}, err
	}
	appID, err := domain.NewAppID(in.AppID)
	if err != nil {
		return RegisterAPIOutput{}, domain.ErrAppNotFound
	}
	app, err := u.deps.AppRepository.Find(ctx, appID)
	if err != nil {
		return RegisterAPIOutput{}, err
	}
	if app == nil {
		return RegisterAPIOutput{}, domain.ErrAppNotFound
	}
	if !isOwnerOrAdmin(in.Actor, app) {
		return RegisterAPIOutput{}, audit.DenyWith(ErrNotAllowedRegisterAPI, actionCreateAPI, nil, map[string]any{"app_id": appID.String()})
	}
	if in.IssuerURL == "" {
		return RegisterAPIOutput{}, ErrNoIssuerURL
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return RegisterAPIOutput{}, err
	}
	id, err := u.deps.APIRepository.NextID(ctx)
	if err != nil {
		return RegisterAPIOutput{}, err
	}
	identifier, err := domain.APIIdentifier(in.IssuerURL, id, in.Schemes)
	if err != nil {
		return RegisterAPIOutput{}, err
	}
	api, err := domain.NewAPI(id, appID, identifier, values, by, u.deps.Now())
	if err != nil {
		return RegisterAPIOutput{}, err
	}
	if err := u.deps.APIRepository.Create(ctx, api); err != nil {
		return RegisterAPIOutput{}, err
	}
	return RegisterAPIOutput{API: api}, nil
}
