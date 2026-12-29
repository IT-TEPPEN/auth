package app

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// FindSignInClientInternalUsecase: the session context reads an app as an OIDC client, to sign a person
// in to it (ADR-010 §2).
type FindSignInClientInternalUsecase struct{ deps FindSignInClientInternalDeps }

type FindSignInClientInternalDeps struct {
	AppRepository         domain.AppRepository
	SSOSettingsRepository domain.SSOSettingsRepository
	GrantRepository       domain.GrantRepository
}

type FindSignInClientInternalInput struct {
	ClientID string // as the app sent it
}

type FindSignInClientInternalOutput struct {
	Client *SSOClient // nil unless the app exists and has SSO settings
}

type SSOClient struct {
	// Name and Owners are shown on the consent screen (ADR-026 §5).
	Name                   string
	Owners                 []int64
	Approved               bool // by an administrator (ADR-026 §8)
	Stopped                bool // by an administrator (ADR-026 §4)
	Type                   domain.ClientType
	RedirectURIs           []string
	PostLogoutRedirectURIs []string
	// DelegatedScopes are the auth app's own scopes the app may use on behalf of a person now, and
	// offline_access if it may ask for it (ADR-026 §3・§4, ADR-027 §6).
	DelegatedScopes []string
	// DelegatedAPIScopes are the other APIs'.
	DelegatedAPIScopes []APIScope
}

func NewFindSignInClientInternalUsecase(deps FindSignInClientInternalDeps) *FindSignInClientInternalUsecase {
	return &FindSignInClientInternalUsecase{deps: deps}
}

func (u *FindSignInClientInternalUsecase) Run(ctx context.Context, in FindSignInClientInternalInput) (_ FindSignInClientInternalOutput, err error) {
	defer derrors.Wrap(&err, "client.FindSignInClientInternalUsecase.Run")
	id, err := domain.NewAppID(in.ClientID)
	if err != nil {
		return FindSignInClientInternalOutput{}, nil
	}
	app, err := u.deps.AppRepository.Find(ctx, id)
	if err != nil || app == nil {
		return FindSignInClientInternalOutput{}, err
	}
	settings, err := u.deps.SSOSettingsRepository.Find(ctx, id)
	if err != nil || settings == nil {
		return FindSignInClientInternalOutput{}, err
	}
	grants, err := u.deps.GrantRepository.ListByApp(ctx, id)
	if err != nil {
		return FindSignInClientInternalOutput{}, err
	}
	client := &SSOClient{Name: app.Name().String(), Approved: app.Approval() != nil, Stopped: app.IsStopped(), Type: settings.ClientType()}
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
		switch {
		case grant.Mode() != domain.Delegated || !grant.InEffect(app):
		case grant.API() == domain.SelfAPIID:
			client.DelegatedScopes = append(client.DelegatedScopes, grant.Scope().String())
		default:
			client.DelegatedAPIScopes = append(client.DelegatedAPIScopes, APIScope{APIID: grant.API().String(), Scope: grant.Scope().String()})
		}
	}
	if app.MayUseOfflineAccess() {
		client.DelegatedScopes = append(client.DelegatedScopes, domain.OfflineAccess.String())
	}
	return FindSignInClientInternalOutput{Client: client}, nil
}
