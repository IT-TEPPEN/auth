package port

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ConsentPort keeps what a person allowed an app on the consent screen (ADR-026 §5), in the client
// context. Whether that lets the app sign them in is SSOClientPort.MaySignIn.
type ConsentPort interface {
	// Give adds the scopes to what the person has allowed the app.
	Give(ctx context.Context, client domain.ClientID, account domain.AccountID, scopes domain.ScopeSet) error
}
