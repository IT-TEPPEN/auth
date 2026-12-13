package usecase

import (
	"context"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// GetStandardJWKSUsecase: other applications fetch the public keys that verify standard-format
// tokens (GET /.well-known/jwks.json, B1, ADR-021 §8). No sign-in, no writes.
//
// It reads the database on every call instead of keeping the keys in memory: the callers cache
// the result for an hour, so calls are rare, and a revoked key leaves the list at once.
type GetStandardJWKSUsecase struct{ deps GetStandardJWKSDeps }

type GetStandardJWKSDeps struct {
	SigningKeyRepository domain.SigningKeyRepository
	// Now defaults to time.Now; tests replace it.
	Now func() time.Time
}

// GetStandardJWKSOutput holds the keys only; the caller writes them in the JWKS format (RFC 7517).
type GetStandardJWKSOutput struct {
	Keys []PublishedKey // oldest first; empty, not nil, before the first key is made
}

// PublishedKey is a key that other applications may see. It never holds the private key.
type PublishedKey struct {
	ID        domain.KeyID
	PublicKey domain.SigningPublicKey
}

func NewGetStandardJWKSUsecase(deps GetStandardJWKSDeps) *GetStandardJWKSUsecase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &GetStandardJWKSUsecase{deps: deps}
}

func (u *GetStandardJWKSUsecase) Run(ctx context.Context) (_ GetStandardJWKSOutput, err error) {
	defer derrors.Wrap(&err, "session.GetStandardJWKSUsecase.Run")
	ring, err := u.deps.SigningKeyRepository.LoadKeyRing(ctx, domain.StandardAccessTokenKeys)
	if err != nil {
		return GetStandardJWKSOutput{}, err
	}
	// The next key, the signing key and the keys that only verify; not retired or revoked ones.
	published := ring.Published(u.deps.Now())
	keys := make([]PublishedKey, 0, len(published))
	for _, k := range published {
		keys = append(keys, PublishedKey{ID: k.ID(), PublicKey: k.PublicKey()})
	}
	return GetStandardJWKSOutput{Keys: keys}, nil
}
