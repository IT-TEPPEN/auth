package app

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ConsentPort keeps what a person allowed an app on the consent screen (ADR-026 §5), in the client
// context. Whether that lets the app sign them in is SSOClientPort.MaySignIn.
type ConsentPort interface {
	// Give adds the scopes to what the person has allowed the app.
	Give(ctx context.Context, client domain.ClientID, account domain.AccountID, scopes domain.ScopeSet, apiScopes domain.APIScopes) error
	// GivenBy returns what the person allows each app now, by client_id.
	GivenBy(ctx context.Context, account domain.AccountID) (map[domain.ClientID]Consent, error)
	// Revoke takes back everything the person allowed the app, if anything.
	Revoke(ctx context.Context, client domain.ClientID, account domain.AccountID) error
}

type Consent struct {
	Scopes    domain.ScopeSet // the auth app's own
	APIScopes domain.APIScopes
}
