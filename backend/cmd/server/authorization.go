package main

import (
	"context"
	"log/slog"
	"slices"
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

func (c ssoClients) MaySignIn(ctx context.Context, id sessiondomain.ClientID, account sessiondomain.AccountID, scopes sessiondomain.ScopeSet) (bool, error) {
	output, err := c.checkSignInAllowedInternalUsecase.Run(ctx, clientapp.CheckSignInAllowedInternalInput{
		AppID: id.String(), AccountID: account.Int64(), Scopes: scopeStrings(scopes),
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
	confidential := output.Client.Type == clientdomain.Confidential
	return &sessionapp.SSOClient{
		Name: output.Client.Name, Owners: output.Client.Owners,
		Confidential: confidential, PKCEOptional: confidential && slices.Contains(c.pkceOptional, id.String()),
		RedirectURIs:           output.Client.RedirectURIs,
		PostLogoutRedirectURIs: output.Client.PostLogoutRedirectURIs,
		DelegatedScopes:        output.Client.DelegatedScopes,
	}, nil
}

// consents implements session's ConsentPort with the client use cases.
type consents struct {
	giveConsentInternalUsecase *clientapp.GiveConsentInternalUsecase
}

func newConsents(repository clientdomain.ConsentRepository) consents {
	return consents{
		giveConsentInternalUsecase: clientapp.NewGiveConsentInternalUsecase(clientapp.GiveConsentInternalDeps{ConsentRepository: repository}),
	}
}

func (c consents) Give(ctx context.Context, client sessiondomain.ClientID, account sessiondomain.AccountID, scopes sessiondomain.ScopeSet) error {
	return c.giveConsentInternalUsecase.Run(ctx, clientapp.GiveConsentInternalInput{
		AppID: client.String(), AccountID: account.Int64(), Scopes: scopeStrings(scopes),
	})
}

func scopeStrings(scopes sessiondomain.ScopeSet) []string {
	var names []string
	for _, s := range scopes.Scopes() {
		names = append(names, s.String())
	}
	return names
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
