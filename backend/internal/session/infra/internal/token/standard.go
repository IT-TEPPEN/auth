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

	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/session/app"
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

var _ app.StandardAccessTokens = (*StandardAccessTokens)(nil)

// StandardAccessTokens signs and verifies standard-format access tokens (ADR-020 §3). The JWT
// claims are known only here: sub, client_id, aud, scope, jti, iat, exp and iss.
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

// Issue signs tok with iss set to this server (ISSUER_URL).
func (t *StandardAccessTokens) Issue(ctx context.Context, tok domain.StandardAccessToken) (_ string, err error) {
	defer derrors.Wrap(&err, "session.StandardAccessTokens.Issue")
	if tok.IsZero() {
		return "", domain.ErrInvalidStandardAccessToken
	}
	signer, err := t.keys.Signer(ctx)
	if err != nil {
		return "", err
	}
	payload := t.claimsOf(tok)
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

// Verify checks the signature, typ, iss, that aud includes audience, and exp, then reads the claims
// with the domain's rules: a token that breaks them is domain.ErrTokenInvalid.
func (t *StandardAccessTokens) Verify(ctx context.Context, raw string, audience domain.ResourceAudience) (_ domain.StandardAccessToken, err error) {
	defer derrors.Wrap(&err, "session.StandardAccessTokens.Verify")
	if raw == "" {
		return domain.StandardAccessToken{}, domain.ErrTokenMissing
	}
	if audience.IsZero() {
		// A standard access token is accepted only by the API it is for.
		return domain.StandardAccessToken{}, domain.ErrTokenAudience
	}
	parser := jwt.NewParser(
		jwt.WithValidMethods(standardAlgorithms),
		jwt.WithIssuer(t.issuer),
		jwt.WithAudience(audience.String()),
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
		tok, ok := readStandardAccessToken(claims, audience)
		if !ok {
			return domain.StandardAccessToken{}, domain.ErrTokenInvalid
		}
		return tok, nil
	case keyErr != nil:
		return domain.StandardAccessToken{}, keyErr
	case errors.Is(err, jwt.ErrTokenExpired):
		return domain.StandardAccessToken{}, domain.ErrTokenExpired
	case errors.Is(err, jwt.ErrTokenInvalidAudience):
		return domain.StandardAccessToken{}, domain.ErrTokenAudience
	default:
		// bad signature, wrong typ or iss, unknown key, malformed token, ...
		return domain.StandardAccessToken{}, domain.ErrTokenInvalid
	}
}

func (t *StandardAccessTokens) claimsOf(tok domain.StandardAccessToken) map[string]any {
	c := map[string]any{
		"iss":       t.issuer,
		"sub":       tok.Subject().String(),
		"client_id": tok.Client().String(),
		"aud":       tok.Audience().String(),
		"jti":       tok.JWTID().String(),
		"iat":       tok.IssuedAt().Unix(),
		"exp":       tok.ExpiresAt().Unix(),
	}
	// Without scopes the claim is left out rather than empty.
	if !tok.Scopes().IsEmpty() {
		c["scope"] = tok.Scopes().String()
	}
	return c
}

// readStandardAccessToken builds the token from verified claims. aud has been checked to include
// audience; the token is kept for that audience, the only one it is used for here.
func readStandardAccessToken(c jwt.MapClaims, audience domain.ResourceAudience) (domain.StandardAccessToken, bool) {
	sub, _ := c["sub"].(string)
	rawClient, _ := c["client_id"].(string)
	rawID, _ := c["jti"].(string)
	client, errClient := domain.NewClientID(rawClient)
	subject, errSubject := domain.ParseTokenSubject(sub, client)
	id, errID := domain.NewTokenID(rawID)
	scopes, errScopes := readScopes(c)
	iat, errIat := c.GetIssuedAt()
	exp, errExp := c.GetExpirationTime()
	if err := errors.Join(errClient, errSubject, errID, errScopes, errIat, errExp); err != nil || iat == nil || exp == nil {
		return domain.StandardAccessToken{}, false
	}
	lifetime, err := domain.NewAccessTokenLifetime(exp.Sub(iat.Time))
	if err != nil {
		return domain.StandardAccessToken{}, false
	}
	tok, err := domain.NewStandardAccessToken(domain.StandardAccessTokenInput{
		Subject: subject, Client: client, Audience: audience, Scopes: scopes, ID: id,
		IssuedAt: iat.Time, Lifetime: lifetime,
	})
	return tok, err == nil
}

// readScopes treats a missing scope claim as no scopes; a scope claim that is not a string is an error.
func readScopes(c jwt.MapClaims) (domain.ScopeSet, error) {
	raw, ok := c["scope"]
	if !ok {
		return domain.ParseScopeSet("")
	}
	s, ok := raw.(string)
	if !ok {
		return domain.ScopeSet{}, domain.ErrInvalidScope
	}
	return domain.ParseScopeSet(s)
}

func isAccessTokenType(v any) bool {
	typ, _ := v.(string)
	return strings.EqualFold(typ, typAccessToken) || strings.EqualFold(typ, "application/"+typAccessToken)
}
