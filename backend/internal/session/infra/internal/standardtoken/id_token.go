package standardtoken

import (
	"context"
	"errors"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// typIDToken: ID tokens are told apart from access tokens (at+jwt) by typ (ADR-020 §3).
const typIDToken = "JWT"

var _ app.IDTokenSignerPort = (*IDTokens)(nil)

// IDTokens signs ID tokens with the keys of the standard JWKS.
type IDTokens struct {
	keys   *SigningKeyCache
	issuer string
}

// issuer is ISSUER_URL, which config.Check has verified.
func NewIDTokens(keys *SigningKeyCache, issuer string) (*IDTokens, error) {
	if issuer == "" {
		return nil, errNoIssuer
	}
	return &IDTokens{keys: keys, issuer: issuer}, nil
}

var errZeroIDToken = errors.New("空の ID トークンには署名しません")

func (t *IDTokens) Sign(ctx context.Context, tok domain.IDToken) (_ string, err error) {
	defer derrors.Wrap(&err, "session.IDTokens.Sign")
	if tok.IsZero() {
		return "", errZeroIDToken
	}
	key, err := t.keys.signing()
	if err != nil {
		return "", err
	}
	claims := domain.IDTokenClaims(tok)
	claims["iss"] = t.issuer
	return signJWS(key, typIDToken, claims)
}
