package port

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// SSOClientPort reads an app as an OIDC client, in the client context.
type SSOClientPort interface {
	// Find returns nil unless the app exists and has SSO settings.
	Find(ctx context.Context, id domain.ClientID) (*SSOClient, error)
}

type SSOClient struct {
	Confidential bool
	RedirectURIs []string
	// Approved: an administrator approved the app (ADR-026 §8), so no consent screen is needed.
	Approved bool
	// DelegatedScopes are the auth app's own scopes it may use on behalf of a person now.
	DelegatedScopes []string
}
