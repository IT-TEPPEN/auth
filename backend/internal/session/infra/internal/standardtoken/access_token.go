package standardtoken

import (
	"context"
	"crypto"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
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

var _ app.StandardAccessTokenCodecPort = (*StandardAccessTokens)(nil)

// StandardAccessTokens signs and verifies standard-format access tokens (ADR-020 §3). The JWT
// claims are known only here: sub, client_id, act, aud, scope, jti, iat, exp and iss.
type StandardAccessTokens struct {
	keys   *SigningKeyCache
	issuer string
	now    func() time.Time
}

var errNoIssuer = errors.New("標準形式のトークンには ISSUER_URL が要ります")

// issuer is ISSUER_URL, which config.Check has verified.
func NewStandardAccessTokens(keys *SigningKeyCache, issuer string) (*StandardAccessTokens, error) {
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
	key, err := t.keys.signing()
	if err != nil {
		return "", err
	}
	return signJWS(key, typAccessToken, t.claimsOf(tok))
}

// Verify checks the signature, typ, iss, that aud includes audience, and exp, then reads the
// claims with the domain's rules. A rejected token is domain.ErrNotStandardToken,
// domain.ErrTokenExpired, domain.ErrTokenAudience or domain.ErrTokenInvalid; ErrTokenInvalid wraps the reason for the
// logs. A key that cannot be read is returned as its own error.
func (t *StandardAccessTokens) Verify(ctx context.Context, raw string, audience domain.ResourceAudience) (_ domain.StandardAccessToken, err error) {
	defer derrors.Wrap(&err, "session.StandardAccessTokens.Verify")
	if raw == "" {
		return domain.StandardAccessToken{}, domain.ErrTokenMissing
	}
	if !isStandardAccessToken(raw) {
		return domain.StandardAccessToken{}, domain.ErrNotStandardToken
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
	if _, err := parser.ParseWithClaims(raw, claims, func(tok *jwt.Token) (any, error) { return keyFor(t.keys, tok) }); err != nil {
		rejected := rejection(err)
		if errors.Is(rejected, domain.ErrTokenAudience) && !errors.Is(err, jwt.ErrTokenInvalidIssuer) {
			if token, ok := forAnotherAudience(claims); ok {
				return domain.StandardAccessToken{}, &domain.WrongAudienceError{Token: token}
			}
		}
		return domain.StandardAccessToken{}, rejected
	}
	tok, err := readStandardAccessToken(claims, audience)
	if err != nil {
		return domain.StandardAccessToken{}, invalid(err)
	}
	return tok, nil
}

var (
	errNoKeyID           = errors.New("kid がありません")
	errAlgorithmMismatch = errors.New("alg が鍵のアルゴリズムと違います")
	errNoIssuedAt        = errors.New("iat がありません")
)

// keyReadError means that the server has no keys to check with, not a bad token: the
// caller answers 500, not 401. It carries the error through the parser; rejection takes it out.
type keyReadError struct{ err error }

func (e *keyReadError) Error() string { return e.err.Error() }

// keyFor picks the public key that must have signed tok.
func keyFor(keys *SigningKeyCache, tok *jwt.Token) (crypto.PublicKey, error) {
	kid, _ := tok.Header["kid"].(string)
	if kid == "" {
		return nil, invalid(errNoKeyID)
	}
	public, err := keys.verifying(kid)
	if errors.Is(err, errUnknownKey) {
		return nil, invalid(err)
	}
	if err != nil {
		return nil, &keyReadError{err: err}
	}
	// Without this, an RS256 key could be used to check an HS256 MAC with the public key as secret.
	if public.Algorithm() != tok.Method.Alg() {
		return nil, invalid(errAlgorithmMismatch)
	}
	return public.RSA(), nil
}

// rejection turns a parser error into the domain's token errors.
func rejection(err error) error {
	var keyErr *keyReadError
	switch {
	case errors.As(err, &keyErr):
		return keyErr.err
	case errors.Is(err, jwt.ErrTokenExpired):
		return domain.ErrTokenExpired
	case errors.Is(err, jwt.ErrTokenInvalidAudience):
		return domain.ErrTokenAudience
	case errors.Is(err, domain.ErrTokenInvalid):
		return err // keyFor already gave the reason
	default:
		// bad signature, wrong iss, malformed token, ...
		return invalid(err)
	}
}

func invalid(reason error) error { return fmt.Errorf("%w: %w", domain.ErrTokenInvalid, reason) }

// signJWS builds a JWS in compact serialization (RFC 7515 §7.1) signed with key.
func signJWS(key openedKey, typ string, payload any) (string, error) {
	header, err := json.Marshal(map[string]string{"alg": key.algorithm, "kid": key.kid.String(), "typ": typ})
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	input := enc.EncodeToString(header) + "." + enc.EncodeToString(body)
	signature, err := key.sign([]byte(input))
	if err != nil {
		return "", err
	}
	return input + "." + enc.EncodeToString(signature), nil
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
	if !tok.Actors().IsEmpty() {
		c["act"] = actClaim(tok.Actors())
	}
	return c
}

// actClaim nests each app in the one it called (RFC 8693 §4.1).
func actClaim(actors domain.ActorChain) map[string]any {
	var act map[string]any
	for _, client := range slices.Backward(actors.Clients()) {
		outer := map[string]any{"sub": client.String()}
		if act != nil {
			outer["act"] = act
		}
		act = outer
	}
	return act
}

func readActors(c jwt.MapClaims) (domain.ActorChain, error) {
	var clients []domain.ClientID
	for claims := map[string]any(c); claims["act"] != nil; {
		act, ok := claims["act"].(map[string]any)
		if !ok {
			return domain.ActorChain{}, domain.ErrInvalidActorChain
		}
		sub, _ := act["sub"].(string)
		client, err := domain.NewClientID(sub)
		if err != nil {
			return domain.ActorChain{}, err
		}
		clients, claims = append(clients, client), act
	}
	return domain.NewActorChain(clients...)
}

// readStandardAccessToken builds the token from verified claims and reports every rule they
// break. aud has been checked to include audience; the token is kept for that audience, the only
// one it is used for here.
func readStandardAccessToken(c jwt.MapClaims, audience domain.ResourceAudience) (domain.StandardAccessToken, error) {
	sub, _ := c["sub"].(string)
	rawClient, _ := c["client_id"].(string)
	rawID, _ := c["jti"].(string)
	client, errClient := domain.NewClientID(rawClient)
	subject, errSubject := domain.ParseTokenSubject(sub)
	id, errID := domain.NewTokenID(rawID)
	actors, errActors := readActors(c)
	scopes, errScopes := readScopes(c)
	lifetime, errLifetime := readLifetime(c)
	if err := errors.Join(errClient, errSubject, errID, errActors, errScopes, errLifetime); err != nil {
		return domain.StandardAccessToken{}, err
	}
	iat, _ := c.GetIssuedAt() // read by readLifetime
	return domain.NewStandardAccessToken(domain.StandardAccessTokenClaims{
		Subject: subject, Client: client, Actors: actors, Audience: audience, Scopes: scopes, ID: id,
		IssuedAt: iat.Time, Lifetime: lifetime,
	})
}

// forAnotherAudience reads the token of claims for the audience it names.
func forAnotherAudience(claims jwt.MapClaims) (domain.StandardAccessToken, bool) {
	named, err := claims.GetAudience()
	if err != nil || len(named) != 1 {
		return domain.StandardAccessToken{}, false
	}
	audience, err := domain.NewResourceAudience(named[0])
	if err != nil {
		return domain.StandardAccessToken{}, false
	}
	token, err := readStandardAccessToken(claims, audience)
	return token, err == nil
}

// readLifetime is exp - iat.
func readLifetime(c jwt.MapClaims) (domain.AccessTokenLifetime, error) {
	iat, err := c.GetIssuedAt()
	if err != nil {
		return domain.AccessTokenLifetime{}, err
	}
	if iat == nil {
		return domain.AccessTokenLifetime{}, errNoIssuedAt
	}
	exp, err := c.GetExpirationTime()
	if err != nil {
		return domain.AccessTokenLifetime{}, err
	}
	if exp == nil {
		return domain.AccessTokenLifetime{}, jwt.ErrTokenRequiredClaimMissing
	}
	return domain.NewAccessTokenLifetime(exp.Sub(iat.Time))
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

// isStandardAccessToken reads only the header, which nothing has verified yet.
func isStandardAccessToken(raw string) bool {
	encoded, _, _ := strings.Cut(raw, ".")
	decoded, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return false
	}
	var header map[string]any
	if err := json.Unmarshal(decoded, &header); err != nil {
		return false
	}
	typ, _ := header["typ"].(string)
	return strings.EqualFold(typ, typAccessToken) || strings.EqualFold(typ, "application/"+typAccessToken)
}
