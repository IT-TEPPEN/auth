package token

import (
	"context"
	"crypto"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// typAccessToken is the JWS typ of a standard access token (RFC 9068 §2.1). Verification also
// accepts the full media type "application/at+jwt" (RFC 7515 §4.1.9).
const typAccessToken = "at+jwt"

// standardAlgorithms are the JWS algorithms the standard format accepts. A token must also use
// the algorithm of its key, so that one key is never verified with another algorithm.
var standardAlgorithms = []string{"RS256"}

// Signer signs with one key. A key held in KMS never leaves it, so the signer is asked to sign
// instead of handing out its private key.
type Signer interface {
	KeyID() string
	// Algorithm is the JWS alg, e.g. "RS256".
	Algorithm() string
	// Sign returns the JWS signature of signingInput (RFC 7515 §5.1), not yet base64url-encoded.
	Sign(ctx context.Context, signingInput []byte) ([]byte, error)
}

// StandardKeys holds the keys of the standard format, which are never the legacy keys
// (ADR-020 §1). Key states and KMS come with K4.
type StandardKeys interface {
	Signer(ctx context.Context) (Signer, error)
	// PublicKey returns ErrUnknownKey for a kid it does not know or no longer accepts, and the
	// algorithm the key is for.
	PublicKey(ctx context.Context, kid string) (crypto.PublicKey, string, error)
}

// StandardAccessTokens signs and verifies standard-format access tokens (ADR-020 §3).
type StandardAccessTokens struct {
	keys   StandardKeys
	issuer string
	now    func() time.Time
}

var errNoIssuer = errors.New("標準形式のトークンには ISSUER_URL が要ります")

// issuer is ISSUER_URL, which config.Check has verified.
func NewStandardAccessTokens(keys StandardKeys, issuer string) (*StandardAccessTokens, error) {
	if issuer == "" {
		return nil, errNoIssuer
	}
	return &StandardAccessTokens{keys: keys, issuer: issuer, now: time.Now}, nil
}

// Issue adds iss, iat, exp and jti to claims (domain.StandardAccessClaims). The lifetime depends
// on the grant, so the caller gives it.
func (t *StandardAccessTokens) Issue(ctx context.Context, claims map[string]any, lifetime time.Duration) (_ string, err error) {
	defer derrors.Wrap(&err, "session.StandardAccessTokens.Issue")
	signer, err := t.keys.Signer(ctx)
	if err != nil {
		return "", err
	}
	now := t.now()
	payload := make(map[string]any, len(claims)+4)
	for k, v := range claims {
		payload[k] = v
	}
	payload["iss"] = t.issuer
	payload["iat"] = now.Unix()
	payload["exp"] = now.Add(lifetime).Unix()
	payload["jti"] = uuid.NewString()

	header, err := json.Marshal(map[string]string{"alg": signer.Algorithm(), "kid": signer.KeyID(), "typ": typAccessToken})
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	input := enc.EncodeToString(header) + "." + enc.EncodeToString(body)
	signature, err := signer.Sign(ctx, []byte(input))
	if err != nil {
		return "", err
	}
	return input + "." + enc.EncodeToString(signature), nil
}

// Verify checks the signature, typ, iss, that aud includes audience, and exp. Errors are
// domain.ErrToken*. Read the claims with domain.ParseStandardAccessClaims.
func (t *StandardAccessTokens) Verify(ctx context.Context, raw, audience string) (_ map[string]any, err error) {
	defer derrors.Wrap(&err, "session.StandardAccessTokens.Verify")
	if raw == "" {
		return nil, domain.ErrTokenMissing
	}
	if audience == "" {
		// A standard access token is accepted only by the API it is for.
		return nil, domain.ErrTokenAudience
	}
	parser := jwt.NewParser(
		jwt.WithValidMethods(standardAlgorithms),
		jwt.WithIssuer(t.issuer),
		jwt.WithAudience(audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithTimeFunc(t.now),
	)
	claims := jwt.MapClaims{}
	var keyErr error // a failure to read the key (e.g. the database), not a bad token
	_, err = parser.ParseWithClaims(raw, claims, func(tok *jwt.Token) (any, error) {
		if !isAccessTokenType(tok.Header["typ"]) {
			return nil, domain.ErrTokenInvalid
		}
		kid, _ := tok.Header["kid"].(string)
		if kid == "" {
			return nil, domain.ErrTokenInvalid
		}
		public, alg, err := t.keys.PublicKey(ctx, kid)
		if errors.Is(err, ErrUnknownKey) {
			return nil, domain.ErrTokenInvalid
		}
		if err != nil {
			keyErr = err
			return nil, err
		}
		if alg != tok.Method.Alg() {
			return nil, domain.ErrTokenInvalid
		}
		return public, nil
	})
	switch {
	case err == nil:
		return claims, nil
	case keyErr != nil:
		return nil, keyErr
	case errors.Is(err, jwt.ErrTokenExpired):
		return nil, domain.ErrTokenExpired
	case errors.Is(err, jwt.ErrTokenInvalidAudience):
		return nil, domain.ErrTokenAudience
	default:
		// bad signature, wrong typ or iss, unknown key, malformed token, ...
		return nil, domain.ErrTokenInvalid
	}
}

func isAccessTokenType(v any) bool {
	typ, _ := v.(string)
	return strings.EqualFold(typ, typAccessToken) || strings.EqualFold(typ, "application/"+typAccessToken)
}
