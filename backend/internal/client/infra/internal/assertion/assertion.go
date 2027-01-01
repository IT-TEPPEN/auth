// Package assertion checks the JWTs an app signs, to prove itself or to ask for a token (RFC 7523).
package assertion

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/golang-jwt/jwt/v5"

	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	"github.com/IT-TEPPEN/auth/internal/platform/jwk"
)

// maxLifetime limits how far ahead an assertion may expire; a short one is of little use if copied.
const (
	maxLifetime = 5 * time.Minute
	leeway      = 30 * time.Second
)

// algorithms are those an app may sign with, each with the one key type it fits.
var algorithms = map[string]string{"RS256": "RSA", "ES256": "EC", "EdDSA": "OKP"}

// JWTClientAssertions accepts assertions addressed to the auth app: to ISSUER_URL, or to the
// endpoint the app called, which is the token endpoint for an app that asks about a token too.
type JWTClientAssertions struct {
	keyStatusAudiences []string
	tokenAudiences     []string
	now                func() time.Time
}

var (
	_ clientapp.ClientAssertionPort = (*JWTClientAssertions)(nil)
	_ clientapp.TokenAssertionPort  = (*JWTClientAssertions)(nil)
)

// now defaults to time.Now; tests replace it.
func NewJWTClientAssertions(issuer domain.IssuerURL, now func() time.Time) *JWTClientAssertions {
	if now == nil {
		now = time.Now
	}
	base := issuer.String()
	return &JWTClientAssertions{
		keyStatusAudiences: []string{base, base + "/oauth2/key-status"},
		tokenAudiences:     []string{base, base + "/oauth2/token"},
		now:                now,
	}
}

func (a *JWTClientAssertions) KeyOf(_ context.Context, assertion string, app domain.AppID) (_ domain.PublicKey, err error) {
	defer derrors.Wrap(&err, "client.JWTClientAssertions.KeyOf")
	var key domain.PublicKey
	_, err = a.check(assertion, app, a.keyStatusAudiences, func(token *jwt.Token) (crypto.PublicKey, error) {
		raw, err := json.Marshal(token.Header["jwk"])
		if err != nil || token.Header["jwk"] == nil {
			return nil, errors.New("no jwk in the header")
		}
		public, canonical, err := jwk.Parse(raw)
		if err != nil {
			return nil, err
		}
		key, err = domain.NewPublicKey(string(canonical), jwk.Thumbprint(canonical))
		return public, err
	}, jwt.WithSubject(app.String()))
	if err != nil {
		return domain.PublicKey{}, err
	}
	return key, nil
}

func (a *JWTClientAssertions) UncheckedAppOf(_ context.Context, assertion string) (_ domain.AppID, err error) {
	defer derrors.Wrap(&err, "client.JWTClientAssertions.UncheckedAppOf")
	claims := jwt.RegisteredClaims{}
	if _, _, err := jwt.NewParser().ParseUnverified(assertion, &claims); err != nil {
		return domain.AppID{}, fmt.Errorf("%w: %v", clientapp.ErrInvalidClientAssertion, err)
	}
	app, err := domain.NewAppID(claims.Issuer)
	if err != nil {
		return domain.AppID{}, fmt.Errorf("%w: iss: %v", clientapp.ErrInvalidClientAssertion, err)
	}
	return app, nil
}

func (a *JWTClientAssertions) SubjectOf(_ context.Context, assertion string, app domain.AppID, key domain.PublicKey) (_ string, err error) {
	defer derrors.Wrap(&err, "client.JWTClientAssertions.SubjectOf")
	claims, err := a.check(assertion, app, a.tokenAudiences, registered(key))
	return claims.Subject, err
}

func registered(key domain.PublicKey) func(*jwt.Token) (crypto.PublicKey, error) {
	return func(*jwt.Token) (crypto.PublicKey, error) {
		public, _, err := jwk.Parse([]byte(key.JWK()))
		return public, err
	}
}

func (a *JWTClientAssertions) check(assertion string, app domain.AppID, audiences []string,
	keyOf func(*jwt.Token) (crypto.PublicKey, error), more ...jwt.ParserOption) (jwt.RegisteredClaims, error) {
	parser := jwt.NewParser(append(more,
		jwt.WithValidMethods(slices.Collect(maps.Keys(algorithms))),
		jwt.WithIssuer(app.String()),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(leeway),
		jwt.WithTimeFunc(a.now),
	)...)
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
		return jwt.RegisteredClaims{}, fmt.Errorf("%w: %v", clientapp.ErrInvalidClientAssertion, err)
	case claims.ExpiresAt.Sub(a.now()) > maxLifetime+leeway:
		return jwt.RegisteredClaims{}, fmt.Errorf("%w: expires too late", clientapp.ErrInvalidClientAssertion)
	case !slices.ContainsFunc(claims.Audience, func(aud string) bool { return slices.Contains(audiences, aud) }):
		return jwt.RegisteredClaims{}, fmt.Errorf("%w: not addressed to the auth app", clientapp.ErrInvalidClientAssertion)
	}
	return claims, nil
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
