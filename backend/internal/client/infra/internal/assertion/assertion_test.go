package assertion

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	clientapp "github.com/IT-TEPPEN/auth/internal/client/app"
	"github.com/IT-TEPPEN/auth/internal/client/domain"
)

var (
	now    = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	app    = domain.RestoreAppID("app-abcd1234")
	issuer = func() domain.IssuerURL {
		u, err := domain.NewIssuerURL("https://auth.example", domain.HTTPSOnly)
		if err != nil {
			panic(err)
		}
		return u
	}()
	b64 = base64.RawURLEncoding.EncodeToString
)

func assertions() *JWTClientAssertions {
	return NewJWTClientAssertions(issuer, func() time.Time { return now })
}

type signer struct {
	method jwt.SigningMethod
	key    crypto.Signer
	jwk    map[string]any
}

func ecSigner(t *testing.T) signer {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return signer{jwt.SigningMethodES256, k, map[string]any{
		"kty": "EC", "crv": "P-256", "x": b64(k.X.FillBytes(make([]byte, 32))), "y": b64(k.Y.FillBytes(make([]byte, 32))),
	}}
}

func edSigner(t *testing.T) signer {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return signer{jwt.SigningMethodEdDSA, private, map[string]any{"kty": "OKP", "crv": "Ed25519", "x": b64(public)}}
}

func rsaSigner(t *testing.T, bits int) signer {
	k, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		t.Fatal(err)
	}
	return signer{jwt.SigningMethodRS256, k, map[string]any{
		"kty": "RSA", "n": b64(k.N.Bytes()), "e": b64(big.NewInt(int64(k.E)).Bytes()),
	}}
}

func claims() jwt.MapClaims {
	return jwt.MapClaims{
		"iss": app.String(), "sub": app.String(), "aud": "https://auth.example/oauth2/key-status",
		"iat": now.Unix(), "exp": now.Add(time.Minute).Unix(), "jti": "1",
	}
}

func (s signer) sign(t *testing.T, c jwt.MapClaims, withJWK bool) string {
	t.Helper()
	token := jwt.NewWithClaims(s.method, c)
	if withJWK {
		token.Header["jwk"] = s.jwk
	}
	signed, err := token.SignedString(s.key)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func TestAnAppProvesItHoldsTheKeyInTheHeader(t *testing.T) {
	for name, s := range map[string]signer{"ES256": ecSigner(t), "EdDSA": edSigner(t), "RS256": rsaSigner(t, 2048)} {
		key, err := assertions().KeyOf(context.Background(), s.sign(t, claims(), true), app)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if key.Thumbprint() == "" {
			t.Errorf("%s: key = %+v", name, key)
		}
	}
}

func TestAssertionsThatDoNotHold(t *testing.T) {
	ec, ed := ecSigner(t), edSigner(t)
	with := func(change func(jwt.MapClaims)) string {
		c := claims()
		change(c)
		return ec.sign(t, c, true)
	}
	private := ecSigner(t)
	private.jwk["d"] = "AAAA"
	mismatched := ed
	mismatched.jwk = ec.jwk // an Ed25519 signature over an EC key
	for name, assertion := range map[string]string{
		"another app":      with(func(c jwt.MapClaims) { c["iss"], c["sub"] = "app-other123", "app-other123" }),
		"sub of another":   with(func(c jwt.MapClaims) { c["sub"] = "app-other123" }),
		"another audience": with(func(c jwt.MapClaims) { c["aud"] = "https://other.example" }),
		"no audience":      with(func(c jwt.MapClaims) { delete(c, "aud") }),
		"expired":          with(func(c jwt.MapClaims) { c["exp"] = now.Add(-time.Minute).Unix() }),
		"no expiry":        with(func(c jwt.MapClaims) { delete(c, "exp") }),
		"expires too late": with(func(c jwt.MapClaims) { c["exp"] = now.Add(time.Hour).Unix() }),
		"issued later":     with(func(c jwt.MapClaims) { c["iat"] = now.Add(time.Hour).Unix() }),
		"no jwk":           ec.sign(t, claims(), false),
		"a private key":    private.sign(t, claims(), true),
		"alg and key":      mismatched.sign(t, claims(), true),
		"a weak RSA key":   rsaSigner(t, 1024).sign(t, claims(), true),
		"not a JWT":        "abc",
		"unsigned":         unsigned(t),
	} {
		if _, err := assertions().KeyOf(context.Background(), assertion, app); !errors.Is(err, clientapp.ErrInvalidClientAssertion) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// ISSUER_URL itself is an audience too.
	if _, err := assertions().KeyOf(context.Background(), with(func(c jwt.MapClaims) { c["aud"] = "https://auth.example" }), app); err != nil {
		t.Errorf("issuer as audience: %v", err)
	}
}

// An assertion that asks for a token names whom it asks for; one that proves the app names the app.
// Neither passes for the other at the endpoint it is addressed to.
func TestAssertionsThatAskForAToken(t *testing.T) {
	ctx := context.Background()
	ec := ecSigner(t)
	key, err := assertions().KeyOf(ctx, ec.sign(t, claims(), true), app)
	if err != nil {
		t.Fatal(err)
	}
	with := func(aud, iss string) string {
		c := claims()
		c["iss"], c["sub"], c["aud"] = iss, "sysuser-abcd1234", aud
		return ec.sign(t, c, true)
	}
	for _, aud := range []string{"https://auth.example", "https://auth.example/oauth2/token"} {
		asking := with(aud, app.String())
		if claimed, err := assertions().UncheckedAppOf(ctx, asking); err != nil || claimed != app {
			t.Errorf("%s: app = %s, %v", aud, claimed, err)
		}
		if subject, err := assertions().SubjectOf(ctx, asking, app, key); err != nil || subject != "sysuser-abcd1234" {
			t.Errorf("%s: subject = %q, %v", aud, subject, err)
		}
		if _, err := assertions().KeyOf(ctx, asking, app); !errors.Is(err, clientapp.ErrInvalidClientAssertion) {
			t.Errorf("%s: proves the app: %v", aud, err)
		}
	}
	for name, assertion := range map[string]string{
		"for another endpoint": ec.sign(t, claims(), false),
		"from another app":     with("https://auth.example", "app-other123"),
		"by another key":       ecSigner(t).sign(t, jwt.MapClaims{"iss": app.String(), "sub": "sysuser-abcd1234", "aud": "https://auth.example", "exp": now.Add(time.Minute).Unix()}, true),
	} {
		if subject, err := assertions().SubjectOf(ctx, assertion, app, key); !errors.Is(err, clientapp.ErrInvalidClientAssertion) || subject != "" {
			t.Errorf("%s: subject = %q, %v", name, subject, err)
		}
	}
	for _, assertion := range []string{"", "x", "a.b.c", ec.sign(t, jwt.MapClaims{"iss": "123"}, false)} {
		if _, err := assertions().UncheckedAppOf(ctx, assertion); !errors.Is(err, clientapp.ErrInvalidClientAssertion) {
			t.Errorf("%q: %v", assertion, err)
		}
	}
}

func unsigned(t *testing.T) string {
	token := jwt.NewWithClaims(jwt.SigningMethodNone, claims())
	token.Header["jwk"] = ecSigner(t).jwk
	signed, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}
