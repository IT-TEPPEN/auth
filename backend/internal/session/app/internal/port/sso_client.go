package port

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// SSOClientPort reads an app as an OIDC client, in the client context.
type SSOClientPort interface {
	// Find returns nil unless the app exists and has SSO settings.
	Find(ctx context.Context, id domain.ClientID) (*SSOClient, error)
	// Authenticate: the app may use the token endpoint with the client_secret it sent ("" for none).
	// A confidential app needs an active client_secret that has not expired; a public app sends none.
	Authenticate(ctx context.Context, id domain.ClientID, clientSecret string) (bool, error)
}

type SSOClient struct {
	// Name and Owners (account IDs) are shown on the consent screen (ADR-026 §5).
	Name         string
	Owners       []int64
	Confidential bool
	RedirectURIs []string
	// Approved: an administrator approved the app (ADR-026 §8), so no consent screen is shown.
	Approved bool
	// DelegatedScopes are the auth app's own scopes it may use on behalf of a person now.
	DelegatedScopes []string
}
