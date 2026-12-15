package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// GetAppUsecase: an owner, or an administrator, reads an app (GET /api/v3/apps/{id}).
type GetAppUsecase struct{ deps GetAppDeps }

type GetAppDeps struct {
	AppRepository domain.AppRepository
}

type GetAppInput struct {
	Actor principal.Principal
	AppID string // from the path
}

type GetAppOutput struct {
	App *domain.App
}

func NewGetAppUsecase(deps GetAppDeps) *GetAppUsecase { return &GetAppUsecase{deps: deps} }

func (u *GetAppUsecase) Run(ctx context.Context, in GetAppInput) (_ GetAppOutput, err error) {
	defer derrors.Wrap(&err, "client.GetAppUsecase.Run")
	id, err := domain.NewAppID(in.AppID)
	if err != nil {
		return GetAppOutput{}, domain.ErrAppNotFound
	}
	app, err := u.deps.AppRepository.Find(ctx, id)
	if err != nil {
		return GetAppOutput{}, err
	}
	if app == nil {
		return GetAppOutput{}, domain.ErrAppNotFound
	}
	if !isOwnerOrAdmin(in.Actor, app) {
		return GetAppOutput{}, audit.Deny(ErrNotAllowedReadApp, actionReadApp, appTarget(id))
	}
	return GetAppOutput{App: app}, nil
}
