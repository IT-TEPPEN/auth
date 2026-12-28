package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// RequestGrantUsecase: an owner of an app, or an administrator, asks to use a scope of another app's
// API in one mode (POST /api/v3/apps/{id}/grants, ADR-026 §4). Input errors are answered before the
// permission. Asking again after a refusal makes a new request; asking again for a grant requested
// approves it if the scope's policy now lets the app have it so; asking for one approved changes
// nothing.
type RequestGrantUsecase struct{ deps RequestGrantDeps }

type RequestGrantDeps struct {
	GrantRepository domain.GrantRepository
	APIRepository   domain.APIRepository
	AppRepository   domain.AppRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type RequestGrantInput struct {
	Actor principal.Principal
	AppID string // from the path: the app that will use the scope
	APIID string
	Scope string
	Mode  string
}

type RequestGrantOutput struct {
	Grant *domain.Grant
	App   *domain.App
	// Created is false when the app had the grant already, rejected ones included.
	Created bool
}

func NewRequestGrantUsecase(deps RequestGrantDeps) *RequestGrantUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &RequestGrantUsecase{deps: deps}
}

func (u *RequestGrantUsecase) Run(ctx context.Context, in RequestGrantInput) (_ RequestGrantOutput, err error) {
	defer derrors.Wrap(&err, "client.RequestGrantUsecase.Run")
	request, err := validateGrant(in.APIID, in.Scope, in.Mode)
	if err != nil {
		return RequestGrantOutput{}, err
	}
	appID, err := domain.NewAppID(in.AppID)
	if err != nil {
		return RequestGrantOutput{}, domain.ErrAppNotFound
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return RequestGrantOutput{}, err
	}
	app, err := u.deps.AppRepository.Find(ctx, appID)
	if err != nil {
		return RequestGrantOutput{}, err
	}
	if app == nil {
		return RequestGrantOutput{}, domain.ErrAppNotFound
	}
	if !isOwnerOrAdmin(in.Actor, app) {
		return RequestGrantOutput{}, audit.DenyWith(ErrNotAllowedRequestGrant, actionRequestGrant, appTarget(appID), map[string]any{
			"api_id": request.API.String(), "scope": request.Scope.String(), "mode": request.Mode.String(),
		})
	}
	api, err := u.deps.APIRepository.Find(ctx, request.API)
	if err != nil {
		return RequestGrantOutput{}, err
	}
	if api == nil {
		return RequestGrantOutput{}, domain.ErrAPINotFound
	}
	existing, err := u.deps.GrantRepository.FindFor(ctx, appID, request.API, request.Scope, request.Mode)
	if err != nil {
		return RequestGrantOutput{}, err
	}
	if existing == nil {
		id, err := u.deps.GrantRepository.NextID(ctx)
		if err != nil {
			return RequestGrantOutput{}, err
		}
		grant, err := domain.NewGrant(id, app, api, request, by, u.deps.Now())
		if err != nil {
			return RequestGrantOutput{}, err
		}
		err = u.deps.GrantRepository.Create(ctx, grant)
		if err == nil {
			return RequestGrantOutput{Grant: grant, App: app, Created: true}, nil
		}
		if !errors.Is(err, domain.ErrDuplicateGrant) {
			return RequestGrantOutput{}, err
		}
		// Another request for the same grant was stored first: ask on that one.
		if existing, err = u.deps.GrantRepository.FindFor(ctx, appID, request.API, request.Scope, request.Mode); err != nil || existing == nil {
			return RequestGrantOutput{}, errors.Join(domain.ErrDuplicateGrant, err)
		}
	}
	var asked *domain.Grant
	err = u.deps.GrantRepository.Update(ctx, existing.ID(), func(_ context.Context, grant *domain.Grant) error {
		asked = grant
		return grant.RequestAgain(app, api, by, u.deps.Now())
	})
	if err != nil {
		return RequestGrantOutput{}, err
	}
	return RequestGrantOutput{Grant: asked, App: app}, nil
}
