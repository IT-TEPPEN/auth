package app

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// ApprovedAppPort reads the apps an administrator approved (ADR-026 §8), in the client context.
type ApprovedAppPort interface {
	// Find returns nil unless the app is approved, and not stopped.
	Find(ctx context.Context, id domain.ClientID) (*ApprovedApp, error)
}

type ApprovedApp struct {
	API domain.ResourceAudience // its own; zero if it has none
	// DelegatedAPIScopes are other APIs' scopes it may use on behalf of a person now.
	DelegatedAPIScopes domain.APIScopes
}
