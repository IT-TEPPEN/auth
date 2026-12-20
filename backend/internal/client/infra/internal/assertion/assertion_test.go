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
		"iss": app.String(), "sub": app.String(), "aud": "https://auth.example/oauth2/device_authorization",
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
		// Later questions are signed with the same key, which no longer needs to be in the header.
		if err := assertions().Check(context.Background(), s.sign(t, claims(), false), app, key); err != nil {
			t.Errorf("%s: check: %v", name, err)
		}
	}
}

// The thumbprint is that of RFC 7638 §3.1, and the stored JWK holds the required members only.
func TestTheThumbprintFollowsRFC7638(t *testing.T) {
	n := "0vx7agoebGcQSuuPiLJXZptN9nndrQmbXEps2aiAFbWhM78LhWx4cbbfAAtVT86zwu1RK7aPFFxuhDR1L6tSoc_BJECPebWKRXjBZCiFV4n3oknjhMstn64tZ_2W-5JsGY4Hc5n9yBXArwl93lqt7_RN5w6Cf0h4QyQ5v-65YGjQR0_FDW2QvzqY368QQMicAtaSqzs8KJZgnYb9c7d0zgdAZHzu6qMQvRL5hajrn1n91CbOpbISD08qNLyrdkt-bFTWhAI4vMQFh6WeZu0fM4lFd2NcRwr3XPksINHaQ-G_xBniIqbw0Ls1jF44-csFCur-kEgU8awapJzKnqDKgw"
	public, canonical, err := readJWK([]byte(`{"kty":"RSA","n":"` + n + `","e":"AQAB","alg":"RS256","kid":"2011-04-29"}`))
	if err != nil || public == nil {
		t.Fatal(err)
	}
	if got := thumbprint(canonical); got != "NzbLsXh8uDCcd-6MNwXF4W_7noWXFZAfHkxZsRGC9Xs" {
		t.Errorf("thumbprint = %s", got)
	}
	if string(canonical) != `{"e":"AQAB","kty":"RSA","n":"`+n+`"}` {
		t.Errorf("canonical = %s", canonical)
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

	key, err := assertions().KeyOf(context.Background(), ec.sign(t, claims(), true), app)
	if err != nil {
		t.Fatal(err)
	}
	if err := assertions().Check(context.Background(), ed.sign(t, claims(), true), app, key); !errors.Is(err, clientapp.ErrInvalidClientAssertion) {
		t.Errorf("signed with another key: %v", err)
	}
	if err := assertions().Check(context.Background(), ecSigner(t).sign(t, claims(), false), app, key); !errors.Is(err, clientapp.ErrInvalidClientAssertion) {
		t.Errorf("another EC key: %v", err)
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
