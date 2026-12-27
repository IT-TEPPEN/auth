package port

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// AuditLogPort records an event (ADR-012).
type AuditLogPort interface {
	Record(ctx context.Context, e audit.Event) error
}

// TokenAssertionPort checks the JWT an app signs to ask for a token (RFC 7523), in the client context.
type TokenAssertionPort interface {
	// Check returns usecase.ErrInvalidAssertion unless an approved app signed it with its key.
	Check(ctx context.Context, assertion string) (TokenAssertion, error)
}

type TokenAssertion struct {
	App     domain.ClientID
	Subject string // as the app wrote it
}

// APIPort reads the APIs of the client context.
type APIPort interface {
	// IDOf returns "" if no API has the identifier.
	IDOf(ctx context.Context, identifier string) (string, error)
}

// SystemUserPort reads the systemuser context.
type SystemUserPort interface {
	// Find returns nil if there is no such system user.
	Find(ctx context.Context, id string) (*SystemUser, error)
}

type SystemUser struct {
	App    string
	Active bool // false if deactivated or deleted
	// Scopes are those in effect, by API ID (ADR-026 §4).
	Scopes map[string][]string
}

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
