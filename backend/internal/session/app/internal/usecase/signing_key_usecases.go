package usecase

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// The use cases of the standard-format signing keys (ADR-021 §8). Only their shape is decided
// here; each gets its logic in its own PR, and until then returns ErrNotImplemented.
// Ensure (the server keeps the keys it needs) is in signing_keys.go.

// SigningKeyView is a key as an administrator sees it. It never holds the private key.
type SigningKeyView struct {
	Key   domain.SigningKey
	State domain.KeyState // at the time of the listing
}

// ListSigningKeys: an administrator lists the keys with their purpose, state and schedule
// (GET /api/v3/signing-keys, K4-5).
func (s *SigningKeys) ListSigningKeys(ctx context.Context, actor principal.Principal) (_ []SigningKeyView, err error) {
	defer derrors.Wrap(&err, "session.SigningKeys.ListSigningKeys")
	return nil, ErrNotImplemented
}

// RevokeSigningKey: an administrator stops a leaked key at once (POST
// /api/v3/signing-keys/{kid}/revoke, K4-5, ADR-021 §4). kid is the raw path value.
func (s *SigningKeys) RevokeSigningKey(ctx context.Context, actor principal.Principal, kid string) (err error) {
	defer derrors.Wrap(&err, "session.SigningKeys.RevokeSigningKey")
	return ErrNotImplemented
}

// RotateSigningKeys: an administrator makes the next key sign now instead of waiting for the
// schedule (POST /api/v3/signing-keys/rotate, K4-5).
func (s *SigningKeys) RotateSigningKeys(ctx context.Context, actor principal.Principal) (err error) {
	defer derrors.Wrap(&err, "session.SigningKeys.RotateSigningKeys")
	return ErrNotImplemented
}

// StandardJWKS: other applications fetch the public keys that verify standard-format tokens
// (GET /.well-known/jwks.json, B1). No sign-in.
func (s *SigningKeys) StandardJWKS(ctx context.Context) (_ []port.JWK, err error) {
	defer derrors.Wrap(&err, "session.SigningKeys.StandardJWKS")
	return nil, ErrNotImplemented
}
