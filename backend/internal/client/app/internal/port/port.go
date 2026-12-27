// Package port defines the ports of the client use cases, implemented through cmd/server by the
// account context, or by the client infra.
package port

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
)

// AccountStatusPort reads the account context.
type AccountStatusPort interface {
	// IsActive reports whether the account exists and is not deactivated (ADR-013). A locked account is active.
	IsActive(ctx context.Context, accountID int64) (bool, error)
}

// ClientAssertionPort checks the JWTs an app signs to prove itself (client_assertion, RFC 7523);
// the client infra implements it. Both return usecase.ErrInvalidClientAssertion for an assertion
// that does not hold.
type ClientAssertionPort interface {
	// KeyOf checks an assertion the app signed with the key in its own header (jwk, RFC 7515), and
	// returns that key.
	KeyOf(ctx context.Context, assertion string, app domain.AppID) (domain.PublicKey, error)
	// Check checks an assertion the app signed with key.
	Check(ctx context.Context, assertion string, app domain.AppID, key domain.PublicKey) error
}

// TokenAssertionPort checks the JWTs an app signs to ask for a token (assertion, RFC 7523 §2.1); the
// client infra implements it. Both return usecase.ErrInvalidClientAssertion for an assertion that
// does not hold.
type TokenAssertionPort interface {
	// UncheckedAppOf reads which app an assertion says it is from, to find the key to check it with.
	UncheckedAppOf(ctx context.Context, assertion string) (domain.AppID, error)
	// SubjectOf checks an assertion the app signed with key, and returns whom it asks for (sub).
	SubjectOf(ctx context.Context, assertion string, app domain.AppID, key domain.PublicKey) (string, error)
}
