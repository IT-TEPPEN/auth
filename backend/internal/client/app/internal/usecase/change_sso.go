package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// ChangeSSOUsecase: an owner of an app, or an administrator, changes its SSO settings
// (PATCH /api/v3/apps/{id}/sso), based on the version they read. Input errors are answered before
// the permission, as in CreateSSOUsecase.
type ChangeSSOUsecase struct{ deps ChangeSSODeps }

type ChangeSSODeps struct {
	SSOSettingsRepository domain.SSOSettingsRepository
	AppRepository         domain.AppRepository
	// Schemes are what the server allows (HTTPOrHTTPS in development or with ALLOW_HTTP_URLS);
	// public apps' redirect URIs follow them.
	Schemes domain.Schemes
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type ChangeSSOInput struct {
	Actor   principal.Principal
	AppID   string // from the path
	Version int64  // the version the change is based on
	// nil keeps the field as it is; a list replaces the whole list.
	ClientType             *string
	RedirectURIs           *[]string
	PostLogoutRedirectURIs *[]string
}

type ChangeSSOOutput struct {
	SSOSettings *domain.SSOSettings // after the change
}

func NewChangeSSOUsecase(deps ChangeSSODeps) *ChangeSSOUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &ChangeSSOUsecase{deps: deps}
}

func (u *ChangeSSOUsecase) Run(ctx context.Context, in ChangeSSOInput) (_ ChangeSSOOutput, err error) {
	defer derrors.Wrap(&err, "client.ChangeSSOUsecase.Run")
	change, err := validateSSOChange(in.ClientType, in.RedirectURIs, in.PostLogoutRedirectURIs)
	if err != nil {
		return ChangeSSOOutput{}, err
	}
	appID, err := domain.NewAppID(in.AppID)
	if err != nil {
		return ChangeSSOOutput{}, domain.ErrAppNotFound
	}
	app, err := u.deps.AppRepository.Find(ctx, appID)
	if err != nil {
		return ChangeSSOOutput{}, err
	}
	if app == nil {
		return ChangeSSOOutput{}, domain.ErrAppNotFound
	}
	if !isOwnerOrAdmin(in.Actor, app) {
		return ChangeSSOOutput{}, audit.Deny(ErrNotAllowedChangeSSO, actionUpdateSSO, appTarget(appID))
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return ChangeSSOOutput{}, err
	}
	var changed *domain.SSOSettings
	err = u.deps.SSOSettingsRepository.Update(ctx, appID, func(_ context.Context, settings *domain.SSOSettings) error {
		changed = settings
		return settings.Change(by, in.Version, change, u.deps.Schemes, u.deps.Now())
	})
	if err != nil {
		return ChangeSSOOutput{}, err
	}
	return ChangeSSOOutput{SSOSettings: changed}, nil
}
