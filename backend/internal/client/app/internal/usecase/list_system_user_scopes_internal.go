package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// ListSystemUserScopesInternalUsecase: another context reads the scopes an app may use for its system
// users now, which are those of its grants for system users in effect (ADR-026 §4・§8): the systemuser
// context, to give them to system users.
type ListSystemUserScopesInternalUsecase struct {
	deps ListSystemUserScopesInternalDeps
}

type ListSystemUserScopesInternalDeps struct {
	AppRepository   domain.AppRepository
	GrantRepository domain.GrantRepository
	APIRepository   domain.APIRepository
}

type ListSystemUserScopesInternalInput struct {
	AppID string
}

type ListSystemUserScopesInternalOutput struct {
	Scopes []SystemUserScope // in the order the grants were requested; none if there is no such app
}

// SystemUserScope is a scope of api.
type SystemUserScope struct {
	API   *domain.API
	Scope domain.Scope
}

func NewListSystemUserScopesInternalUsecase(deps ListSystemUserScopesInternalDeps) *ListSystemUserScopesInternalUsecase {
	return &ListSystemUserScopesInternalUsecase{deps: deps}
}

func (u *ListSystemUserScopesInternalUsecase) Run(ctx context.Context, in ListSystemUserScopesInternalInput) (_ ListSystemUserScopesInternalOutput, err error) {
	defer derrors.Wrap(&err, "client.ListSystemUserScopesInternalUsecase.Run")
	id, err := domain.NewAppID(in.AppID)
	if err != nil {
		return ListSystemUserScopesInternalOutput{}, nil
	}
	app, err := u.deps.AppRepository.Find(ctx, id)
	if err != nil || app == nil {
		return ListSystemUserScopesInternalOutput{}, err
	}
	grants, err := u.deps.GrantRepository.ListByApp(ctx, id)
	if err != nil {
		return ListSystemUserScopesInternalOutput{}, err
	}
	apis := map[domain.APIID]*domain.API{}
	var scopes []SystemUserScope
	for _, grant := range grants {
		if grant.Mode() != domain.SystemUser || !grant.InEffect(app) {
			continue
		}
		api, read := apis[grant.API()]
		if !read {
			if api, err = u.deps.APIRepository.Find(ctx, grant.API()); err != nil {
				return ListSystemUserScopesInternalOutput{}, err
			}
			apis[grant.API()] = api
		}
		if api == nil {
			continue
		}
		if scope, ok := api.Scope(grant.Scope()); ok {
			scopes = append(scopes, SystemUserScope{API: api, Scope: scope})
		}
	}
	return ListSystemUserScopesInternalOutput{Scopes: scopes}, nil
}
