package main

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"

	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	clientdomain "github.com/IT-TEPPEN/auth/internal/client/domain"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ssoClients implements session's SSOClientPort with the client use cases.
type ssoClients struct {
	findSignInClientInternalUsecase   *clientapp.FindSignInClientInternalUsecase
	authenticateClientInternalUsecase *clientapp.AuthenticateClientInternalUsecase
	checkSignInAllowedInternalUsecase *clientapp.CheckSignInAllowedInternalUsecase
	// pkceOptional are the client_ids of OIDC_PKCE_OPTIONAL_CLIENTS.
	pkceOptional []string
}

func (c ssoClients) MaySignIn(ctx context.Context, id sessiondomain.ClientID, account sessiondomain.AccountID, scopes sessiondomain.ScopeSet, apiScopes sessiondomain.APIScopes) (bool, error) {
	output, err := c.checkSignInAllowedInternalUsecase.Run(ctx, clientapp.CheckSignInAllowedInternalInput{
		AppID: id.String(), AccountID: account.Int64(), Scopes: append(ownScopes(scopes), otherScopes(apiScopes)...),
	})
	return output.Allowed, err
}

func (c ssoClients) Authenticate(ctx context.Context, id sessiondomain.ClientID, clientSecret string) (bool, error) {
	output, err := c.authenticateClientInternalUsecase.Run(ctx, clientapp.AuthenticateClientInternalInput{ClientID: id.String(), ClientSecret: clientSecret})
	return output.Authenticated, err
}

func (c ssoClients) Find(ctx context.Context, id sessiondomain.ClientID) (*sessionapp.SSOClient, error) {
	output, err := c.findSignInClientInternalUsecase.Run(ctx, clientapp.FindSignInClientInternalInput{ClientID: id.String()})
	if err != nil || output.Client == nil {
		return nil, err
	}
	_, delegated, err := splitScopes(output.Client.DelegatedAPIScopes)
	if err != nil {
		return nil, err
	}
	confidential := output.Client.Type == clientdomain.Confidential
	return &sessionapp.SSOClient{
		Name: output.Client.Name, Owners: output.Client.Owners, Approved: output.Client.Approved, Stopped: output.Client.Stopped,
		Confidential: confidential, PKCEOptional: confidential && slices.Contains(c.pkceOptional, id.String()),
		RedirectURIs:           output.Client.RedirectURIs,
		PostLogoutRedirectURIs: output.Client.PostLogoutRedirectURIs,
		DelegatedScopes:        output.Client.DelegatedScopes,
		DelegatedAPIScopes:     delegated,
	}, nil
}

// approvedApps implements session's ApprovedAppPort with the client use case.
type approvedApps struct {
	findApprovedAppInternalUsecase *clientapp.FindApprovedAppInternalUsecase
}

func (a approvedApps) Find(ctx context.Context, id sessiondomain.ClientID) (*sessionapp.ApprovedApp, error) {
	output, err := a.findApprovedAppInternalUsecase.Run(ctx, clientapp.FindApprovedAppInternalInput{AppID: id.String()})
	if err != nil || output.App == nil {
		return nil, err
	}
	_, delegated, err := splitScopes(output.App.DelegatedAPIScopes)
	if err != nil {
		return nil, err
	}
	app := &sessionapp.ApprovedApp{DelegatedAPIScopes: delegated}
	if output.App.APIIdentifier != "" {
		if app.API, err = sessiondomain.NewResourceAudience(output.App.APIIdentifier); err != nil {
			return nil, err
		}
	}
	return app, nil
}

// clientStatus implements session's ClientStatusPort with the client use case.
type clientStatus struct {
	findAppInternalUsecase *clientapp.FindAppInternalUsecase
}

func (s clientStatus) IsActive(ctx context.Context, id sessiondomain.ClientID) (bool, error) {
	output, err := s.findAppInternalUsecase.Run(ctx, clientapp.FindAppInternalInput{AppID: id.String()})
	return output.App != nil && !output.App.IsStopped(), err
}

// appTokens implements client's AppTokensPort with the session use case.
type appTokens struct {
	stopAppTokensInternalUsecase *sessionapp.StopAppTokensInternalUsecase
}

func (t appTokens) StopAll(ctx context.Context, app clientdomain.AppID) error {
	return t.stopAppTokensInternalUsecase.Run(ctx, sessionapp.StopAppTokensInternalInput{ClientID: app.String()})
}

// consents implements session's ConsentPort with the client use cases.
type consents struct {
	giveConsentInternalUsecase   *clientapp.GiveConsentInternalUsecase
	listConsentsInternalUsecase  *clientapp.ListConsentsInternalUsecase
	revokeConsentInternalUsecase *clientapp.RevokeConsentInternalUsecase
}

func newConsents(repository clientdomain.ConsentRepository) consents {
	return consents{
		giveConsentInternalUsecase:   clientapp.NewGiveConsentInternalUsecase(clientapp.GiveConsentInternalDeps{ConsentRepository: repository}),
		listConsentsInternalUsecase:  clientapp.NewListConsentsInternalUsecase(clientapp.ListConsentsInternalDeps{ConsentRepository: repository}),
		revokeConsentInternalUsecase: clientapp.NewRevokeConsentInternalUsecase(clientapp.RevokeConsentInternalDeps{ConsentRepository: repository}),
	}
}

func (c consents) Give(ctx context.Context, client sessiondomain.ClientID, account sessiondomain.AccountID, scopes sessiondomain.ScopeSet, apiScopes sessiondomain.APIScopes) error {
	return c.giveConsentInternalUsecase.Run(ctx, clientapp.GiveConsentInternalInput{
		AppID: client.String(), AccountID: account.Int64(), Scopes: append(ownScopes(scopes), otherScopes(apiScopes)...),
	})
}

func (c consents) GivenBy(ctx context.Context, account sessiondomain.AccountID) (map[sessiondomain.ClientID]sessionapp.Consent, error) {
	output, err := c.listConsentsInternalUsecase.Run(ctx, clientapp.ListConsentsInternalInput{AccountID: account.Int64()})
	if err != nil {
		return nil, err
	}
	given := map[sessiondomain.ClientID]sessionapp.Consent{}
	for _, consent := range output.Consents {
		client, err := sessiondomain.NewClientID(consent.AppID)
		if err != nil {
			return nil, err
		}
		own, others, err := splitScopes(consent.Scopes)
		if err != nil {
			return nil, err
		}
		given[client] = sessionapp.Consent{Scopes: own, APIScopes: others}
	}
	return given, nil
}

func (c consents) Revoke(ctx context.Context, client sessiondomain.ClientID, account sessiondomain.AccountID) error {
	return c.revokeConsentInternalUsecase.Run(ctx, clientapp.RevokeConsentInternalInput{AppID: client.String(), AccountID: account.Int64()})
}

func ownScopes(scopes sessiondomain.ScopeSet) []clientapp.APIScope {
	var own []clientapp.APIScope
	for _, s := range scopes.Scopes() {
		own = append(own, clientapp.APIScope{APIID: clientdomain.SelfAPIID.String(), Scope: s.String()})
	}
	return own
}

func otherScopes(scopes sessiondomain.APIScopes) []clientapp.APIScope {
	var others []clientapp.APIScope
	for _, api := range scopes.APIs() {
		for _, s := range scopes.Of(api).Scopes() {
			others = append(others, clientapp.APIScope{APIID: api.String(), Scope: s.String()})
		}
	}
	return others
}

// splitScopes is the reverse of ownScopes and otherScopes.
func splitScopes(scopes []clientapp.APIScope) (sessiondomain.ScopeSet, sessiondomain.APIScopes, error) {
	names := map[string][]string{}
	for _, s := range scopes {
		names[s.APIID] = append(names[s.APIID], s.Scope)
	}
	var own sessiondomain.ScopeSet
	others := map[sessiondomain.APIID]sessiondomain.ScopeSet{}
	for rawID, of := range names {
		set, err := sessiondomain.ParseScopeSet(strings.Join(of, " "))
		if err != nil {
			return sessiondomain.ScopeSet{}, sessiondomain.APIScopes{}, err
		}
		if rawID == clientdomain.SelfAPIID.String() {
			own = set
			continue
		}
		id, err := sessiondomain.NewAPIID(rawID)
		if err != nil {
			return sessiondomain.ScopeSet{}, sessiondomain.APIScopes{}, err
		}
		others[id] = set
	}
	return own, sessiondomain.NewAPIScopes(others), nil
}

// cleanUpInterval: the rows are small, and a few hours more do no harm.
const cleanUpInterval = time.Hour

// every runs run every interval until ctx ends. Failures are logged as failure, and the next run
// tries again.
func every(ctx context.Context, interval time.Duration, run func(context.Context) error, failure string) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := run(ctx); err != nil && ctx.Err() == nil {
					slog.ErrorContext(ctx, failure, errAttr(err))
				}
			}
		}
	}()
}
