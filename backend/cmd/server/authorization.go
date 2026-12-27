package main

import (
	"context"
	"log/slog"
	"time"

	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	clientdomain "github.com/IT-TEPPEN/auth/internal/client/domain"
	sessionapp "github.com/IT-TEPPEN/auth/internal/session/app"
	sessiondomain "github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ssoClients implements session's SSOClientPort with the client use cases.
type ssoClients struct {
	findSignInClientUsecase   *clientapp.FindSignInClientUsecase
	authenticateClientUsecase *clientapp.AuthenticateClientUsecase
}

func (c ssoClients) Authenticate(ctx context.Context, id sessiondomain.ClientID, clientSecret string) (bool, error) {
	output, err := c.authenticateClientUsecase.Run(ctx, clientapp.AuthenticateClientInput{ClientID: id.String(), ClientSecret: clientSecret})
	return output.Authenticated, err
}

func (c ssoClients) Find(ctx context.Context, id sessiondomain.ClientID) (*sessionapp.SSOClient, error) {
	output, err := c.findSignInClientUsecase.Run(ctx, clientapp.FindSignInClientInput{ClientID: id.String()})
	if err != nil || output.Client == nil {
		return nil, err
	}
	return &sessionapp.SSOClient{
		Name: output.Client.Name, Owners: output.Client.Owners,
		Confidential: output.Client.Type == clientdomain.Confidential, RedirectURIs: output.Client.RedirectURIs,
		Approved: output.Client.Approved, DelegatedScopes: output.Client.DelegatedScopes,
	}, nil
}

// consents implements session's ConsentPort with the client use cases.
type consents struct {
	checkConsentUsecase *clientapp.CheckConsentUsecase
	giveConsentUsecase  *clientapp.GiveConsentUsecase
}

func newConsents(repository clientdomain.ConsentRepository) consents {
	return consents{
		checkConsentUsecase: clientapp.NewCheckConsentUsecase(clientapp.CheckConsentDeps{ConsentRepository: repository}),
		giveConsentUsecase:  clientapp.NewGiveConsentUsecase(clientapp.GiveConsentDeps{ConsentRepository: repository}),
	}
}

func (c consents) Given(ctx context.Context, client sessiondomain.ClientID, account sessiondomain.AccountID, scopes sessiondomain.ScopeSet) (bool, error) {
	output, err := c.checkConsentUsecase.Run(ctx, clientapp.CheckConsentInput{
		AppID: client.String(), AccountID: account.Int64(), Scopes: scopeStrings(scopes),
	})
	return output.Given, err
}

func (c consents) Give(ctx context.Context, client sessiondomain.ClientID, account sessiondomain.AccountID, scopes sessiondomain.ScopeSet) error {
	return c.giveConsentUsecase.Run(ctx, clientapp.GiveConsentInput{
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

// deleteExpiredAuthorizationRequestsInterval: the rows are small, and a few hours more do no harm.
const deleteExpiredAuthorizationRequestsInterval = time.Hour

// deleteExpiredAuthorizationRequests runs the use case every interval until ctx ends. Failures are
// logged, and the next run tries again.
func deleteExpiredAuthorizationRequests(ctx context.Context, u *sessionapp.DeleteExpiredAuthorizationRequestsUsecase, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := u.Run(ctx); err != nil && ctx.Err() == nil {
					slog.ErrorContext(ctx, "期限の切れた認可リクエストを消せません", errAttr(err))
				}
			}
		}
	}()
}
