// Package port defines the ports of the session use cases (implemented in session/infra and cmd/server).
package port

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// TokenCodec signs and verifies one kind of token. Verification errors are domain.ErrToken*.
type TokenCodec interface {
	// Encode adds the issue and expiry times and jti.
	Encode(ctx context.Context, claims map[string]any) (string, error)
	// Decode checks aud only if audience is not nil. Refresh tokens have no aud.
	Decode(ctx context.Context, raw string, audience *domain.Audience) (map[string]any, error)
	// Peek reads claims without verifying them; sign-out uses it to find the session to delete.
	Peek(ctx context.Context, raw string) (map[string]any, error)
	Lifetime() time.Duration
}

// SubjectReader reads the token owner from the account and organization contexts.
type SubjectReader interface {
	// Subject returns nil if the account does not exist.
	Subject(ctx context.Context, id domain.AccountID) (*domain.Subject, error)
}

// JWK is a public key in JWKS format.
type JWK struct {
	Use string `json:"use"`
	Kty string `json:"kty"`
	N   string `json:"n"`
	E   string `json:"e"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
}

type KeySet interface {
	JWKS(ctx context.Context) ([]JWK, error)
}
