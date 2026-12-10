package token

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

const (
	testIssuer   = "https://auth.example.internal"
	testAudience = "https://api.example.internal"
)

// rsaKey signs in memory. K4 brings the real keys (states, KMS).
type rsaKey struct {
	kid     string
	private *rsa.PrivateKey
}

func (k rsaKey) KeyID() string     { return k.kid }
func (k rsaKey) Algorithm() string { return "RS256" }
func (k rsaKey) Sign(_ context.Context, input []byte) ([]byte, error) {
	digest := sha256.Sum256(input)
	return rsa.SignPKCS1v15(rand.Reader, k.private, crypto.SHA256, digest[:])
}

type memoryKeys struct {
	current rsaKey
	known   map[string]rsaKey
	err     error // returned by PublicKey, like a database that is down
}

func (m *memoryKeys) Signer(context.Context) (Signer, error) { return m.current, nil }
func (m *memoryKeys) PublicKey(_ context.Context, kid string) (crypto.PublicKey, string, error) {
	if m.err != nil {
		return nil, "", m.err
	}
	k, ok := m.known[kid]
	if !ok {
		return nil, "", ErrUnknownKey
	}
	return &k.private.PublicKey, k.Algorithm(), nil
}

func newRSAKey(t *testing.T, kid string) rsaKey {
	t.Helper()
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return rsaKey{kid: kid, private: private}
}

type fixture struct {
	keys   *memoryKeys
	tokens *StandardAccessTokens
	now    time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	k := newRSAKey(t, "k1")
	f := &fixture{keys: &memoryKeys{current: k, known: map[string]rsaKey{"k1": k}}, now: time.Unix(1_800_000_000, 0)}
	tokens, err := NewStandardAccessTokens(f.keys, testIssuer)
	if err != nil {
		t.Fatal(err)
	}
	tokens.now = func() time.Time { return f.now }
	f.tokens = tokens
	return f
}

func (f *fixture) issue(t *testing.T) string {
	t.Helper()
	claims, err := domain.StandardAccessClaims(domain.StandardAccessInput{
		Subject: "123", ClientID: "app-a", Audience: testAudience, Scopes: []string{"users:read"},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := f.tokens.Issue(context.Background(), claims, 10*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func decodePart(t *testing.T, raw string, i int) map[string]any {
	t.Helper()
	b, err := base64.RawURLEncoding.DecodeString(strings.Split(raw, ".")[i])
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestStandardAccessTokenRoundTrip(t *testing.T) {
	f := newFixture(t)
	raw := f.issue(t)

	header := decodePart(t, raw, 0)
	if header["typ"] != "at+jwt" || header["alg"] != "RS256" || header["kid"] != "k1" {
		t.Errorf("header = %v", header)
	}
	claims, err := f.tokens.Verify(context.Background(), raw, testAudience)
	if err != nil {
		t.Fatal(err)
	}
	if claims["iss"] != testIssuer || claims["iat"] != float64(f.now.Unix()) || claims["exp"] != float64(f.now.Add(10*time.Minute).Unix()) {
		t.Errorf("claims = %v", claims)
	}
	got, ok := domain.ParseStandardAccessClaims(claims)
	if !ok || got.Subject != "123" || got.ClientID != "app-a" || !got.HasScope("users:read") || got.JWTID == "" {
		t.Errorf("parsed = %+v, %v", got, ok)
	}
}

func TestStandardAccessTokenAcceptsTheFullMediaType(t *testing.T) {
	f := newFixture(t)
	raw := f.resign(t, f.issue(t), func(h map[string]any) { h["typ"] = "application/at+jwt" })
	if _, err := f.tokens.Verify(context.Background(), raw, testAudience); err != nil {
		t.Error(err)
	}
}

// resign changes the header of raw and signs it again with the current key.
func (f *fixture) resign(t *testing.T, raw string, change func(map[string]any)) string {
	t.Helper()
	header := decodePart(t, raw, 0)
	change(header)
	hb, _ := json.Marshal(header)
	input := base64.RawURLEncoding.EncodeToString(hb) + "." + strings.Split(raw, ".")[1]
	sig, err := f.keys.current.Sign(context.Background(), []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	return input + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestStandardAccessTokenRejects(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		token    func(*testing.T, *fixture) string
		audience string
		want     error
	}{
		"empty":                {func(*testing.T, *fixture) string { return "" }, testAudience, domain.ErrTokenMissing},
		"another audience":     {func(t *testing.T, f *fixture) string { return f.issue(t) }, "https://other.example.internal", domain.ErrTokenAudience},
		"no audience to check": {func(t *testing.T, f *fixture) string { return f.issue(t) }, "", domain.ErrTokenAudience},
		"expired": {func(t *testing.T, f *fixture) string {
			raw := f.issue(t)
			f.now = f.now.Add(10*time.Minute + time.Second)
			return raw
		}, testAudience, domain.ErrTokenExpired},
		"another issuer": {func(t *testing.T, f *fixture) string {
			other, _ := NewStandardAccessTokens(f.keys, "https://evil.example.internal")
			other.now = f.tokens.now
			claims, _ := domain.StandardAccessClaims(domain.StandardAccessInput{Subject: "1", ClientID: "c", Audience: testAudience})
			raw, err := other.Issue(context.Background(), claims, time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			return raw
		}, testAudience, domain.ErrTokenInvalid},
		// A legacy token (no typ) or an ID token signed with the same key is not an access token.
		"no typ": {func(t *testing.T, f *fixture) string {
			return f.resign(t, f.issue(t), func(h map[string]any) { delete(h, "typ") })
		}, testAudience, domain.ErrTokenInvalid},
		"typ JWT": {func(t *testing.T, f *fixture) string {
			return f.resign(t, f.issue(t), func(h map[string]any) { h["typ"] = "JWT" })
		}, testAudience, domain.ErrTokenInvalid},
		"no kid": {func(t *testing.T, f *fixture) string {
			return f.resign(t, f.issue(t), func(h map[string]any) { delete(h, "kid") })
		}, testAudience, domain.ErrTokenInvalid},
		"unknown key": {func(t *testing.T, f *fixture) string {
			f.keys.current = newRSAKey(t, "k2") // signs, but is not published
			return f.issue(t)
		}, testAudience, domain.ErrTokenInvalid},
		"tampered payload": {func(t *testing.T, f *fixture) string {
			parts := strings.Split(f.issue(t), ".")
			body, _ := json.Marshal(map[string]any{"sub": "1", "client_id": "c", "aud": testAudience, "iss": testIssuer, "exp": f.now.Add(time.Hour).Unix(), "jti": "x"})
			return parts[0] + "." + base64.RawURLEncoding.EncodeToString(body) + "." + parts[2]
		}, testAudience, domain.ErrTokenInvalid},
		// The key is for RS256; HS256 with the public key as the secret must not pass.
		"algorithm confusion": {func(t *testing.T, f *fixture) string {
			claims := jwt.MapClaims{"sub": "1", "client_id": "c", "aud": testAudience, "iss": testIssuer, "exp": f.now.Add(time.Hour).Unix(), "jti": "x"}
			tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
			tok.Header["kid"], tok.Header["typ"] = "k1", "at+jwt"
			raw, err := tok.SignedString(f.keys.current.private.PublicKey.N.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			return raw
		}, testAudience, domain.ErrTokenInvalid},
		"alg none": {func(t *testing.T, f *fixture) string {
			claims := jwt.MapClaims{"sub": "1", "client_id": "c", "aud": testAudience, "iss": testIssuer, "exp": f.now.Add(time.Hour).Unix(), "jti": "x"}
			tok := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
			tok.Header["kid"], tok.Header["typ"] = "k1", "at+jwt"
			raw, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
			if err != nil {
				t.Fatal(err)
			}
			return raw
		}, testAudience, domain.ErrTokenInvalid},
	} {
		f := newFixture(t)
		raw := tc.token(t, f)
		if _, err := f.tokens.Verify(ctx, raw, tc.audience); !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", name, err, tc.want)
		}
	}
}

// A key that cannot be read (e.g. the database is down) is not a bad token: the caller answers 500, not 401.
func TestStandardAccessTokenKeyReadFailure(t *testing.T) {
	f := newFixture(t)
	raw := f.issue(t)
	down := errors.New("db down")
	f.keys.err = down
	_, err := f.tokens.Verify(context.Background(), raw, testAudience)
	if !errors.Is(err, down) || errors.Is(err, domain.ErrTokenInvalid) {
		t.Errorf("err = %v", err)
	}
}

func TestStandardAccessTokensNeedAnIssuer(t *testing.T) {
	if _, err := NewStandardAccessTokens(&memoryKeys{}, ""); err == nil {
		t.Error("no error without an issuer")
	}
}
