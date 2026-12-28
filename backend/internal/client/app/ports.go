package app

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/client/domain"
)

// AccountStatusPort reads the account context.
type AccountStatusPort interface {
	// IsActive reports whether the account exists and is not deactivated (ADR-013). A locked account is active.
	IsActive(ctx context.Context, accountID int64) (bool, error)
}

// AppTokensPort stops the tokens apps hold, in the session context.
type AppTokensPort interface {
	// StopAll stops every refresh token of the app, whoever it is of.
	StopAll(ctx context.Context, app domain.AppID) error
}

// ClientAssertionPort checks the JWTs an app signs to prove itself (client_assertion, RFC 7523);
// the client infra implements it.
type ClientAssertionPort interface {
	// KeyOf checks an assertion the app signed with the key in its own header (jwk, RFC 7515), and
	// returns that key. It returns ErrInvalidClientAssertion for one that does not hold.
	KeyOf(ctx context.Context, assertion string, app domain.AppID) (domain.PublicKey, error)
}

// AppKeyPort reads the key an app wants to be approved with (ADR-026 §8); the client infra
// implements it.
type AppKeyPort interface {
	// FetchFrom takes the key the app publishes at domain.AppKeyPath under its URL. It returns
	// ErrAppKeyNotFetched if there is none an app may use.
	FetchFrom(ctx context.Context, url domain.AppURL) (domain.PublicKey, error)
	// Read reads a JWK; it returns domain.ErrInvalidPublicKey for one an app may not use.
	Read(ctx context.Context, jwk string) (domain.PublicKey, error)
}

// TokenAssertionPort checks the JWTs an app signs to ask for a token (assertion, RFC 7523 §2.1); the
// client infra implements it. Both return ErrInvalidClientAssertion for an assertion that
// does not hold.
type TokenAssertionPort interface {
	// UncheckedAppOf reads which app an assertion says it is from, to find the key to check it with.
	UncheckedAppOf(ctx context.Context, assertion string) (domain.AppID, error)
	// SubjectOf checks an assertion the app signed with key, and returns whom it asks for (sub).
	SubjectOf(ctx context.Context, assertion string, app domain.AppID, key domain.PublicKey) (string, error)
}
