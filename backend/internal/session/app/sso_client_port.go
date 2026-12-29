package app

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
	// MaySignIn: the app may sign the person in with the scopes, because an administrator approved
	// it or the person allowed it them all (ADR-026 §3, §5). False for an app that does not exist.
	MaySignIn(ctx context.Context, id domain.ClientID, account domain.AccountID, scopes domain.ScopeSet, apiScopes domain.APIScopes) (bool, error)
}

// ClientStatusPort reads whether an app may use the tokens it holds, in the client context.
type ClientStatusPort interface {
	// IsActive: the app exists, and no administrator stopped it (ADR-026 §4).
	IsActive(ctx context.Context, id domain.ClientID) (bool, error)
}

type SSOClient struct {
	// Name and Owners (account IDs) are shown on the consent screen (ADR-026 §5).
	Name         string
	Owners       []int64
	Approved     bool // by an administrator (ADR-026 §8)
	Stopped      bool // by an administrator (ADR-026 §4)
	Confidential bool
	// PKCEOptional: the app may leave PKCE out (ADR-010 §2).
	PKCEOptional bool
	RedirectURIs []string
	// PostLogoutRedirectURIs are where the app may send the person back after signing out.
	PostLogoutRedirectURIs []string
	// DelegatedScopes are the auth app's own scopes it may use on behalf of a person now.
	DelegatedScopes []string
	// DelegatedAPIScopes are the other apps' APIs'.
	DelegatedAPIScopes domain.APIScopes
}
