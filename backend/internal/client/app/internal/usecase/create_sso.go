package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
)

// CreateSSOUsecase: an owner of an app, or an administrator, sets the app up for SSO (POST
// /api/v3/apps/{id}/sso, ADR-026 §1). No administrator approves it. Input errors are answered
// before the permission, like the other use cases.
type CreateSSOUsecase struct{ deps CreateSSODeps }

type CreateSSODeps struct {
	SSOSettingsRepository domain.SSOSettingsRepository
	AppRepository         domain.AppRepository
	// Schemes are what the server allows (HTTPOrHTTPS in development or with ALLOW_HTTP_URLS);
	// public apps' redirect URIs follow them.
	Schemes domain.Schemes
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

type CreateSSOInput struct {
	Actor                  principal.Principal
	AppID                  string // from the path
	ClientType             string
	RedirectURIs           []string
	PostLogoutRedirectURIs []string
}

type CreateSSOOutput struct {
	SSOSettings *domain.SSOSettings
}

func NewCreateSSOUsecase(deps CreateSSODeps) *CreateSSOUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &CreateSSOUsecase{deps: deps}
}

func (u *CreateSSOUsecase) Run(ctx context.Context, in CreateSSOInput) (_ CreateSSOOutput, err error) {
	defer derrors.Wrap(&err, "client.CreateSSOUsecase.Run")
	values, err := validateSSO(in.ClientType, in.RedirectURIs, in.PostLogoutRedirectURIs)
	if err != nil {
		return CreateSSOOutput{}, err
	}
	appID, err := domain.NewAppID(in.AppID)
	if err != nil {
		return CreateSSOOutput{}, domain.ErrAppNotFound
	}
	app, err := u.deps.AppRepository.Find(ctx, appID)
	if err != nil {
		return CreateSSOOutput{}, err
	}
	if app == nil {
		return CreateSSOOutput{}, domain.ErrAppNotFound
	}
	if !isOwnerOrAdmin(in.Actor, app) {
		return CreateSSOOutput{}, audit.Deny(ErrNotAllowedChangeSSO, actionCreateSSO, appTarget(appID))
	}
	by, err := domain.NewAccountID(in.Actor.AccountID())
	if err != nil {
		return CreateSSOOutput{}, err
	}
	settings, err := domain.NewSSOSettings(appID, values, by, u.deps.Schemes, u.deps.Now())
	if err != nil {
		return CreateSSOOutput{}, err
	}
	if err := u.deps.SSOSettingsRepository.Create(ctx, settings); err != nil {
		return CreateSSOOutput{}, err
	}
	return CreateSSOOutput{SSOSettings: settings}, nil
}
