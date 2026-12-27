package port

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ConsentPort reads and keeps what a person allowed an app on the consent screen (ADR-026 §5), in
// the client context.
type ConsentPort interface {
	// Given: the person has allowed the app every one of the scopes.
	Given(ctx context.Context, client domain.ClientID, account domain.AccountID, scopes domain.ScopeSet) (bool, error)
	// Give adds the scopes to what the person has allowed the app.
	Give(ctx context.Context, client domain.ClientID, account domain.AccountID, scopes domain.ScopeSet) error
}
