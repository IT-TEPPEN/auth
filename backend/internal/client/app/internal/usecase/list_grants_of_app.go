package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// ListGrantsOfAppUsecase: an owner of an app, or an administrator, reads what the app asked for and
// was granted (GET /api/v3/apps/{id}/grants).
type ListGrantsOfAppUsecase struct{ deps ListGrantsOfAppDeps }

type ListGrantsOfAppDeps struct {
	GrantRepository domain.GrantRepository
	AppRepository   domain.AppRepository
}

type ListGrantsOfAppInput struct {
	Actor principal.Principal
	AppID string // from the path
}

type ListGrantsOfAppOutput struct {
	App    *domain.App
	Grants []*domain.Grant // oldest request first
}

func NewListGrantsOfAppUsecase(deps ListGrantsOfAppDeps) *ListGrantsOfAppUsecase {
	return &ListGrantsOfAppUsecase{deps: deps}
}

func (u *ListGrantsOfAppUsecase) Run(ctx context.Context, in ListGrantsOfAppInput) (_ ListGrantsOfAppOutput, err error) {
	defer derrors.Wrap(&err, "client.ListGrantsOfAppUsecase.Run")
	id, err := domain.NewAppID(in.AppID)
	if err != nil {
		return ListGrantsOfAppOutput{}, domain.ErrAppNotFound
	}
	app, err := u.deps.AppRepository.Find(ctx, id)
	if err != nil {
		return ListGrantsOfAppOutput{}, err
	}
	if app == nil {
		return ListGrantsOfAppOutput{}, domain.ErrAppNotFound
	}
	if !isOwnerOrAdmin(in.Actor, app) {
		return ListGrantsOfAppOutput{}, audit.Deny(ErrNotAllowedReadGrants, actionReadGrants, appTarget(id))
	}
	grants, err := u.deps.GrantRepository.ListByApp(ctx, id)
	if err != nil {
		return ListGrantsOfAppOutput{}, err
	}
	return ListGrantsOfAppOutput{App: app, Grants: grants}, nil
}
