package app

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
	// Check returns ErrInvalidAssertion unless an approved app signed it with its key.
	Check(ctx context.Context, assertion string) (TokenAssertion, error)
}

type TokenAssertion struct {
	App     domain.ClientID
	Subject string // as the app wrote it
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

// TokenGrantPort keeps what the tokens that an app hands to others allow (ADR-015), in the grant context.
type TokenGrantPort interface {
	// Create returns ErrInvalidAuthorizationDetails unless authorizationDetails is JSON that says what
	// token allows at its audience, and from where.
	Create(ctx context.Context, token domain.StandardAccessToken, authorizationDetails string) error
}
