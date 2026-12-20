// Package assertion checks the JWTs an app signs to prove itself (client_assertion, RFC 7523).
package assertion

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"time"

	"github.com/golang-jwt/jwt/v5"

	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
)

// maxLifetime limits how far ahead an assertion may expire; a short one is of little use if copied.
const (
	maxLifetime = 5 * time.Minute
	leeway      = 30 * time.Second
	minRSABits  = 2048
)

// algorithms are those an app may sign with, each with the one key type it fits.
var algorithms = map[string]string{"RS256": "RSA", "ES256": "EC", "EdDSA": "OKP"}

// JWTClientAssertions accepts assertions addressed to the auth app: to ISSUER_URL, or to the
// endpoint the app called.
type JWTClientAssertions struct {
	audiences []string
	now       func() time.Time
}

var _ clientapp.ClientAssertionPort = (*JWTClientAssertions)(nil)

// now defaults to time.Now; tests replace it.
func NewJWTClientAssertions(issuer domain.IssuerURL, now func() time.Time) *JWTClientAssertions {
	if now == nil {
		now = time.Now
	}
	base := issuer.String()
	return &JWTClientAssertions{
		audiences: []string{base, base + "/oauth2/device_authorization", base + "/oauth2/device_authorization/status"},
		now:       now,
	}
}

func (a *JWTClientAssertions) KeyOf(_ context.Context, assertion string, app domain.AppID) (_ domain.PublicKey, err error) {
	defer derrors.Wrap(&err, "client.JWTClientAssertions.KeyOf")
	var key domain.PublicKey
	err = a.check(assertion, app, func(token *jwt.Token) (crypto.PublicKey, error) {
		raw, err := json.Marshal(token.Header["jwk"])
		if err != nil || token.Header["jwk"] == nil {
			return nil, errors.New("no jwk in the header")
		}
		public, canonical, err := readJWK(raw)
		if err != nil {
			return nil, err
		}
		key, err = domain.NewPublicKey(string(canonical), thumbprint(canonical))
		return public, err
	})
	if err != nil {
		return domain.PublicKey{}, err
	}
	return key, nil
}

func (a *JWTClientAssertions) Check(_ context.Context, assertion string, app domain.AppID, key domain.PublicKey) (err error) {
	defer derrors.Wrap(&err, "client.JWTClientAssertions.Check")
	return a.check(assertion, app, func(*jwt.Token) (crypto.PublicKey, error) {
		public, _, err := readJWK([]byte(key.JWK()))
		return public, err
	})
}

func (a *JWTClientAssertions) check(assertion string, app domain.AppID, keyOf func(*jwt.Token) (crypto.PublicKey, error)) error {
	parser := jwt.NewParser(
		jwt.WithValidMethods(slices.Collect(maps.Keys(algorithms))),
		jwt.WithIssuer(app.String()),
		jwt.WithSubject(app.String()),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(leeway),
		jwt.WithTimeFunc(a.now),
	)
	claims := jwt.RegisteredClaims{}
	_, err := parser.ParseWithClaims(assertion, &claims, func(token *jwt.Token) (any, error) {
		public, err := keyOf(token)
		if err != nil {
			return nil, err
		}
		if kty := algorithms[token.Method.Alg()]; kty != keyType(public) {
			return nil, fmt.Errorf("%s does not fit the key", token.Method.Alg())
		}
		return public, nil
	})
	switch {
	case err != nil:
		return fmt.Errorf("%w: %v", clientapp.ErrInvalidClientAssertion, err)
	case claims.ExpiresAt.Sub(a.now()) > maxLifetime+leeway:
		return fmt.Errorf("%w: expires too late", clientapp.ErrInvalidClientAssertion)
	case !slices.ContainsFunc(claims.Audience, func(aud string) bool { return slices.Contains(a.audiences, aud) }):
		return fmt.Errorf("%w: not addressed to the auth app", clientapp.ErrInvalidClientAssertion)
	}
	return nil
}

func keyType(public crypto.PublicKey) string {
	switch public.(type) {
	case *rsa.PublicKey:
		return "RSA"
	case *ecdsa.PublicKey:
		return "EC"
	case ed25519.PublicKey:
		return "OKP"
	}
	return ""
}

// jwk holds the members read; private members are refused, so that a private key sent by mistake
// is neither used nor stored.
type jwk struct {
	Kty string `json:"kty"`
	Crv string `json:"crv,omitempty"`
	N   string `json:"n,omitempty"`
	E   string `json:"e,omitempty"`
	X   string `json:"x,omitempty"`
	Y   string `json:"y,omitempty"`
	D   string `json:"d,omitempty"`
}

// readJWK returns the public key and its canonical JWK: the required members in lexicographic order
// (RFC 7638 §3), which is also what is stored.
func readJWK(raw []byte) (crypto.PublicKey, []byte, error) {
	var k jwk
	if err := json.Unmarshal(raw, &k); err != nil {
		return nil, nil, err
	}
	if k.D != "" {
		return nil, nil, errors.New("the jwk holds a private key")
	}
	switch k.Kty {
	case "RSA":
		n, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			return nil, nil, err
		}
		e, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil || len(e) == 0 || len(e) > 4 {
			return nil, nil, errors.New("bad RSA exponent")
		}
		public := &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
		if public.N.BitLen() < minRSABits || public.E < 3 || public.E%2 == 0 {
			return nil, nil, errors.New("weak RSA key")
		}
		return public, canonical(`{"e":%q,"kty":"RSA","n":%q}`, k.E, k.N), nil
	case "EC":
		if k.Crv != "P-256" {
			return nil, nil, errors.New("only P-256")
		}
		x, errX := base64.RawURLEncoding.DecodeString(k.X)
		y, errY := base64.RawURLEncoding.DecodeString(k.Y)
		if errX != nil || errY != nil || len(x) != 32 || len(y) != 32 {
			return nil, nil, errors.New("bad EC point")
		}
		public, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), append(append([]byte{4}, x...), y...))
		if err != nil {
			return nil, nil, err
		}
		return public, canonical(`{"crv":"P-256","kty":"EC","x":%q,"y":%q}`, k.X, k.Y), nil
	case "OKP":
		x, err := base64.RawURLEncoding.DecodeString(k.X)
		if k.Crv != "Ed25519" || err != nil || len(x) != ed25519.PublicKeySize {
			return nil, nil, errors.New("only Ed25519")
		}
		return ed25519.PublicKey(x), canonical(`{"crv":"Ed25519","kty":"OKP","x":%q}`, k.X), nil
	}
	return nil, nil, fmt.Errorf("key type %q", k.Kty)
}

func canonical(format string, members ...any) []byte { return fmt.Appendf(nil, format, members...) }

func thumbprint(canonical []byte) string {
	sum := sha256.Sum256(canonical)
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
