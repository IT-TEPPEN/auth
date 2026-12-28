package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// FindSignInClientUsecase: the session context reads an app as an OIDC client, to sign a person in to it
// (ADR-010 §2). It checks no permission: the caller does.
type FindSignInClientUsecase struct{ deps FindSignInClientDeps }

type FindSignInClientDeps struct {
	AppRepository         domain.AppRepository
	SSOSettingsRepository domain.SSOSettingsRepository
	GrantRepository       domain.GrantRepository
}

type FindSignInClientInput struct {
	ClientID string // as the app sent it
}

type FindSignInClientOutput struct {
	Client *SSOClient // nil unless the app exists and has SSO settings
}

type SSOClient struct {
	// Name and Owners are shown on the consent screen (ADR-026 §5).
	Name                   string
	Owners                 []int64
	Type                   domain.ClientType
	RedirectURIs           []string
	PostLogoutRedirectURIs []string
	// DelegatedScopes are the auth app's own scopes the app may use on behalf of a person now, and
	// offline_access if it may ask for it (ADR-027 §6)
	// (ADR-026 §3・§4).
	DelegatedScopes []string
}

func NewFindSignInClientUsecase(deps FindSignInClientDeps) *FindSignInClientUsecase {
	return &FindSignInClientUsecase{deps: deps}
}

func (u *FindSignInClientUsecase) Run(ctx context.Context, in FindSignInClientInput) (_ FindSignInClientOutput, err error) {
	defer derrors.Wrap(&err, "client.FindSignInClientUsecase.Run")
	id, err := domain.NewAppID(in.ClientID)
	if err != nil {
		return FindSignInClientOutput{}, nil
	}
	app, err := u.deps.AppRepository.Find(ctx, id)
	if err != nil || app == nil {
		return FindSignInClientOutput{}, err
	}
	settings, err := u.deps.SSOSettingsRepository.Find(ctx, id)
	if err != nil || settings == nil {
		return FindSignInClientOutput{}, err
	}
	grants, err := u.deps.GrantRepository.ListByApp(ctx, id)
	if err != nil {
		return FindSignInClientOutput{}, err
	}
	client := &SSOClient{Name: app.Name().String(), Type: settings.ClientType()}
	for _, owner := range app.Owners() {
		client.Owners = append(client.Owners, owner.Int64())
	}
	for _, uri := range settings.RedirectURIs() {
		client.RedirectURIs = append(client.RedirectURIs, uri.String())
	}
	for _, uri := range settings.PostLogoutRedirectURIs() {
		client.PostLogoutRedirectURIs = append(client.PostLogoutRedirectURIs, uri.String())
	}
	for _, grant := range grants {
		if grant.API() == domain.SelfAPIID && grant.Mode() == domain.Delegated && grant.InEffect(app) {
			client.DelegatedScopes = append(client.DelegatedScopes, grant.Scope().String())
		}
	}
	if app.MayUseOfflineAccess() {
		client.DelegatedScopes = append(client.DelegatedScopes, domain.OfflineAccess.String())
	}
	return FindSignInClientOutput{Client: client}, nil
}
