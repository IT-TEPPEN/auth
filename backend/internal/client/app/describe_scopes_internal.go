package app

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// DescribeScopesInternalUsecase: the session context shows a person what scopes let an app do, in the
// words of the APIs' owners (ADR-026 §5).
type DescribeScopesInternalUsecase struct{ deps DescribeScopesInternalDeps }

type DescribeScopesInternalDeps struct {
	APIRepository domain.APIRepository
}

type DescribeScopesInternalInput struct {
	Scopes []APIScope
}

type DescribeScopesInternalOutput struct {
	APIs []DescribedAPI // every scope of the input, in its order
}

type DescribedAPI struct {
	APIID  string
	Name   string // the ID if the API is gone
	Scopes []DescribedScope
}

type DescribedScope struct {
	Name        string
	Description string // empty if there is none, or the scope is gone
}

func NewDescribeScopesInternalUsecase(deps DescribeScopesInternalDeps) *DescribeScopesInternalUsecase {
	return &DescribeScopesInternalUsecase{deps: deps}
}

func (u *DescribeScopesInternalUsecase) Run(ctx context.Context, in DescribeScopesInternalInput) (_ DescribeScopesInternalOutput, err error) {
	defer derrors.Wrap(&err, "client.DescribeScopesInternalUsecase.Run")
	var out DescribeScopesInternalOutput
	apis := map[domain.APIID]*domain.API{}
	at := map[domain.APIID]int{} // in out.APIs
	for _, raw := range in.Scopes {
		scope, err := domain.NewAPIScope(raw.APIID, raw.Scope)
		if err != nil {
			return DescribeScopesInternalOutput{}, err
		}
		i, known := at[scope.API()]
		if !known {
			api, err := u.deps.APIRepository.Find(ctx, scope.API())
			if err != nil {
				return DescribeScopesInternalOutput{}, err
			}
			described := DescribedAPI{APIID: raw.APIID, Name: raw.APIID}
			if api != nil {
				described.Name = api.Name().String()
			}
			i = len(out.APIs)
			apis[scope.API()], at[scope.API()], out.APIs = api, i, append(out.APIs, described)
		}
		described := DescribedScope{Name: raw.Scope}
		if api := apis[scope.API()]; api != nil {
			if registered, ok := api.Scope(scope.Name()); ok {
				described.Description = registered.Description().String()
			}
		}
		out.APIs[i].Scopes = append(out.APIs[i].Scopes, described)
	}
	return out, nil
}
