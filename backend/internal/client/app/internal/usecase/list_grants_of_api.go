package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// ListGrantsOfAPIUsecase: those who decide on an API's grants read its requests and grants (GET
// /api/v3/apis/{id}/grants), with the apps that asked.
type ListGrantsOfAPIUsecase struct{ deps ListGrantsOfAPIDeps }

type ListGrantsOfAPIDeps struct {
	GrantRepository domain.GrantRepository
	APIRepository   domain.APIRepository
	AppRepository   domain.AppRepository
}

type ListGrantsOfAPIInput struct {
	Actor principal.Principal
	APIID string // from the path
}

type ListGrantsOfAPIOutput struct {
	Grants []*domain.Grant // oldest request first
	// Apps are the apps that asked, by ID.
	Apps map[domain.AppID]*domain.App
}

func NewListGrantsOfAPIUsecase(deps ListGrantsOfAPIDeps) *ListGrantsOfAPIUsecase {
	return &ListGrantsOfAPIUsecase{deps: deps}
}

func (u *ListGrantsOfAPIUsecase) Run(ctx context.Context, in ListGrantsOfAPIInput) (_ ListGrantsOfAPIOutput, err error) {
	defer derrors.Wrap(&err, "client.ListGrantsOfAPIUsecase.Run")
	id, err := domain.NewAPIID(in.APIID)
	if err != nil {
		return ListGrantsOfAPIOutput{}, domain.ErrAPINotFound
	}
	api, err := u.deps.APIRepository.Find(ctx, id)
	if err != nil {
		return ListGrantsOfAPIOutput{}, err
	}
	if api == nil {
		return ListGrantsOfAPIOutput{}, domain.ErrAPINotFound
	}
	decides, err := decidesOn(ctx, in.Actor, api, u.deps.AppRepository)
	if err != nil {
		return ListGrantsOfAPIOutput{}, err
	}
	if !decides {
		return ListGrantsOfAPIOutput{}, audit.Deny(ErrNotAllowedReadGrants, actionReadGrants, apiTarget(id))
	}
	grants, err := u.deps.GrantRepository.ListByAPI(ctx, id)
	if err != nil {
		return ListGrantsOfAPIOutput{}, err
	}
	apps := map[domain.AppID]*domain.App{}
	for _, grant := range grants {
		if _, ok := apps[grant.App()]; ok {
			continue
		}
		app, err := u.deps.AppRepository.Find(ctx, grant.App())
		if err != nil {
			return ListGrantsOfAPIOutput{}, err
		}
		apps[grant.App()] = app
	}
	return ListGrantsOfAPIOutput{Grants: grants, Apps: apps}, nil
}
