package app

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// FindApprovedAppInternalUsecase: the session context reads an app that people's requests go through on
// their way to other apps, which only an approved one may be (ADR-010 §2.1).
type FindApprovedAppInternalUsecase struct{ deps FindApprovedAppInternalDeps }

type FindApprovedAppInternalDeps struct {
	AppRepository   domain.AppRepository
	APIRepository   domain.APIRepository
	GrantRepository domain.GrantRepository
	IssuerURL       domain.IssuerURL
}

type FindApprovedAppInternalInput struct {
	AppID string
}

type FindApprovedAppInternalOutput struct {
	App *ApprovedApp // nil unless an administrator approved the app, and none stopped it
}

type ApprovedApp struct {
	APIIdentifier string // of its own API; "" if it has none
	// DelegatedAPIScopes are the scopes it may use on behalf of a person now.
	DelegatedAPIScopes []APIScope
}

func NewFindApprovedAppInternalUsecase(deps FindApprovedAppInternalDeps) *FindApprovedAppInternalUsecase {
	return &FindApprovedAppInternalUsecase{deps: deps}
}

func (u *FindApprovedAppInternalUsecase) Run(ctx context.Context, in FindApprovedAppInternalInput) (_ FindApprovedAppInternalOutput, err error) {
	defer derrors.Wrap(&err, "client.FindApprovedAppInternalUsecase.Run")
	id, err := domain.NewAppID(in.AppID)
	if err != nil {
		return FindApprovedAppInternalOutput{}, nil
	}
	app, err := u.deps.AppRepository.Find(ctx, id)
	if err != nil || app == nil || app.Approval() == nil || app.IsStopped() {
		return FindApprovedAppInternalOutput{}, err
	}
	api, err := u.deps.APIRepository.FindByApp(ctx, id)
	if err != nil {
		return FindApprovedAppInternalOutput{}, err
	}
	grants, err := u.deps.GrantRepository.ListByApp(ctx, id)
	if err != nil {
		return FindApprovedAppInternalOutput{}, err
	}
	found := &ApprovedApp{}
	if api != nil {
		found.APIIdentifier = api.Identifier(u.deps.IssuerURL).String()
	}
	for _, grant := range grants {
		if grant.Mode() == domain.Delegated && grant.InEffect(app) {
			found.DelegatedAPIScopes = append(found.DelegatedAPIScopes, APIScope{APIID: grant.API().String(), Scope: grant.Scope().String()})
		}
	}
	return FindApprovedAppInternalOutput{App: found}, nil
}
