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
	findSignInClientUsecase *clientapp.FindSignInClientUsecase
}

func (c ssoClients) Find(ctx context.Context, id sessiondomain.ClientID) (*sessionapp.SSOClient, error) {
	output, err := c.findSignInClientUsecase.Run(ctx, clientapp.FindSignInClientInput{ClientID: id.String()})
	if err != nil || output.Client == nil {
		return nil, err
	}
	return &sessionapp.SSOClient{
		Confidential: output.Client.Type == clientdomain.Confidential, RedirectURIs: output.Client.RedirectURIs,
		Approved: output.Client.Approved, DelegatedScopes: output.Client.DelegatedScopes,
	}, nil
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
