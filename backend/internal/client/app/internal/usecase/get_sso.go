package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// GetSSOUsecase: an owner of an app, or an administrator, reads its SSO settings (GET
// /api/v3/apps/{id}/sso), as they read the app.
type GetSSOUsecase struct{ deps GetSSODeps }

type GetSSODeps struct {
	SSOSettingsRepository domain.SSOSettingsRepository
	AppRepository         domain.AppRepository
}

type GetSSOInput struct {
	Actor principal.Principal
	AppID string // from the path
}

type GetSSOOutput struct {
	SSOSettings *domain.SSOSettings
}

func NewGetSSOUsecase(deps GetSSODeps) *GetSSOUsecase {
	return &GetSSOUsecase{deps: deps}
}

func (u *GetSSOUsecase) Run(ctx context.Context, in GetSSOInput) (_ GetSSOOutput, err error) {
	defer derrors.Wrap(&err, "client.GetSSOUsecase.Run")
	app, err := appIDForOwnerOrAdmin(ctx, u.deps.AppRepository, in.Actor, in.AppID, ErrNotAllowedReadApp, actionReadApp)
	if err != nil {
		return GetSSOOutput{}, err
	}
	settings, err := u.deps.SSOSettingsRepository.Find(ctx, app)
	if err != nil {
		return GetSSOOutput{}, err
	}
	if settings == nil {
		return GetSSOOutput{}, domain.ErrSSONotFound
	}
	return GetSSOOutput{SSOSettings: settings}, nil
}
