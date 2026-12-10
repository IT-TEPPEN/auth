package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app/internal/port"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// StandardTokens issues and verifies standard-format access tokens (ADR-020 §3) with the keys of
// domain.StandardAccessTokenKeys (ADR-021). It picks the key; the codec only encodes and checks.
type StandardTokens struct {
	keys  *currentKeys
	codec port.StandardAccessTokens
}

func NewStandardTokens(keys *SigningKeys, codec port.StandardAccessTokens) *StandardTokens {
	return &StandardTokens{keys: newCurrentKeys(keys, domain.StandardAccessTokenKeys), codec: codec}
}

// Prepare loads the keys (adding the first ones) and opens the signing key, so that a broken key
// setup shows at startup rather than on the first token.
func (s *StandardTokens) Prepare(ctx context.Context) (err error) {
	defer derrors.Wrap(&err, "session.StandardTokens.Prepare")
	_, err = s.keys.signer(ctx)
	return err
}

func (s *StandardTokens) Issue(ctx context.Context, t domain.StandardAccessToken) (_ string, err error) {
	defer derrors.Wrap(&err, "session.StandardTokens.Issue")
	signer, err := s.keys.signer(ctx)
	if err != nil {
		return "", err
	}
	return s.codec.Issue(ctx, t, signer)
}

// Verify returns domain.ErrToken* for a bad token, including one signed by a key that is not
// published (unknown, retired or revoked); other errors mean the keys could not be read.
func (s *StandardTokens) Verify(ctx context.Context, raw string, audience domain.ResourceAudience) (_ domain.StandardAccessToken, err error) {
	defer derrors.Wrap(&err, "session.StandardTokens.Verify")
	kid, err := s.codec.KeyID(ctx, raw)
	if err != nil {
		return domain.StandardAccessToken{}, err
	}
	key, err := s.keys.publicKey(ctx, kid)
	if errors.Is(err, domain.ErrUnknownSigningKey) {
		return domain.StandardAccessToken{}, fmt.Errorf("%w: %w", domain.ErrTokenInvalid, err)
	}
	if err != nil {
		return domain.StandardAccessToken{}, err
	}
	return s.codec.Verify(ctx, raw, audience, key)
}

// PublishedKeys are the keys for the JWKS (B1).
func (s *StandardTokens) PublishedKeys(ctx context.Context) (_ []domain.SigningKey, err error) {
	defer derrors.Wrap(&err, "session.StandardTokens.PublishedKeys")
	return s.keys.published(ctx)
}
