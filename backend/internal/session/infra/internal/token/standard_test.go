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

	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

const testIssuer = "https://auth.example.internal"

var testAudience = must(domain.NewResourceAudience("https://api.example.internal"))

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// rsaKey signs in memory; the real keys are tested with their use case (session/app).
type rsaKey struct {
	kid     string
	private *rsa.PrivateKey
}

func (k rsaKey) KeyID() domain.KeyID { return must(domain.NewKeyID(k.kid)) }
func (k rsaKey) Algorithm() string   { return "RS256" }
func (k rsaKey) Sign(_ context.Context, input []byte) ([]byte, error) {
	digest := sha256.Sum256(input)
	return rsa.SignPKCS1v15(rand.Reader, k.private, crypto.SHA256, digest[:])
}

var _ app.Signer = rsaKey{}

func (k rsaKey) publicKey() domain.SigningPublicKey {
	return must(domain.NewRS256PublicKey(&k.private.PublicKey))
}

func newRSAKey(t *testing.T, kid string) rsaKey {
	t.Helper()
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return rsaKey{kid: kid, private: private}
}

// fixture signs with signer and verifies with verifier's public key; the use case picks both from
// the key ring (unknown kids are tested there).
type fixture struct {
	signer   rsaKey
	verifier rsaKey
	tokens   *StandardAccessTokens
	now      time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	k := newRSAKey(t, "k1")
	f := &fixture{signer: k, verifier: k, now: time.Unix(1_800_000_000, 0)}
	tokens, err := NewStandardAccessTokens(testIssuer)
	if err != nil {
		t.Fatal(err)
	}
	tokens.now = func() time.Time { return f.now }
	f.tokens = tokens
	return f
}

// userToken is a token a user got through app-a for testAudience.
func (f *fixture) userToken(t *testing.T) domain.StandardAccessToken {
	t.Helper()
	client := must(domain.NewClientID("app-a"))
	tok, err := domain.NewStandardAccessToken(domain.StandardAccessTokenInput{
		Subject:  must(domain.UserSubject(must(domain.NewAccountID(123)))),
		Client:   client,
		Audience: testAudience,
		Scopes:   must(domain.NewScopeSet(must(domain.NewScope("users:read")))),
		ID:       must(domain.NewTokenID("jti-1")),
		IssuedAt: f.now,
		Lifetime: must(domain.NewAccessTokenLifetime(10 * time.Minute)),
	})
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func (f *fixture) sign(t *testing.T, tok domain.StandardAccessToken) string {
	t.Helper()
	raw, err := f.tokens.Issue(context.Background(), tok, f.signer)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// verify reads the kid first, as the use case does, then checks raw with the verifier's key.
func (f *fixture) verify(raw string, audience domain.ResourceAudience) (domain.StandardAccessToken, error) {
	ctx := context.Background()
	if _, err := f.tokens.KeyID(ctx, raw); err != nil {
		return domain.StandardAccessToken{}, err
	}
	return f.tokens.Verify(ctx, raw, audience, f.verifier.publicKey())
}

func (f *fixture) issue(t *testing.T) string {
	t.Helper()
	return f.sign(t, f.userToken(t))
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
	payload := decodePart(t, raw, 1)
	want := map[string]any{
		"iss": testIssuer, "sub": "123", "client_id": "app-a", "aud": testAudience.String(),
		"scope": "users:read", "jti": "jti-1",
		"iat": float64(f.now.Unix()), "exp": float64(f.now.Add(10 * time.Minute).Unix()),
	}
	if len(payload) != len(want) {
		t.Errorf("payload = %v", payload)
	}
	for k, v := range want {
		if payload[k] != v {
			t.Errorf("%s = %v, want %v", k, payload[k], v)
		}
	}

	got, err := f.verify(raw, testAudience)
	if err != nil {
		t.Fatal(err)
	}
	if got != f.userToken(t) {
		t.Errorf("verified = %+v, want %+v", got, f.userToken(t))
	}
	if id, ok := got.Subject().AccountID(); !ok || id.Int64() != 123 {
		t.Errorf("subject = %v", got.Subject())
	}
}

// A client acting for itself (client_credentials) has sub == client_id and no scope claim when it has no scopes.
func TestStandardAccessTokenForAClient(t *testing.T) {
	f := newFixture(t)
	client := must(domain.NewClientID("batch-job"))
	tok, err := domain.NewStandardAccessToken(domain.StandardAccessTokenInput{
		Subject:  must(domain.ClientSubject(client)),
		Client:   client,
		Audience: testAudience,
		ID:       must(domain.NewTokenID("jti-2")),
		IssuedAt: f.now,
		Lifetime: must(domain.NewAccessTokenLifetime(time.Minute)),
	})
	if err != nil {
		t.Fatal(err)
	}
	raw := f.sign(t, tok)
	if _, ok := decodePart(t, raw, 1)["scope"]; ok {
		t.Error("scope claim without scopes")
	}
	got, err := f.verify(raw, testAudience)
	if err != nil {
		t.Fatal(err)
	}
	if id, ok := got.Subject().ClientID(); !ok || id != client || !got.Scopes().IsEmpty() {
		t.Errorf("verified = %+v", got)
	}
}

// resignPayload replaces the payload of raw and signs it again with the current key, as a
// server holding the key would: the signature is valid, so only the claim rules can reject it.
func (f *fixture) resignPayload(t *testing.T, raw string, change func(map[string]any)) string {
	t.Helper()
	payload := decodePart(t, raw, 1)
	change(payload)
	pb, _ := json.Marshal(payload)
	input := strings.Split(raw, ".")[0] + "." + base64.RawURLEncoding.EncodeToString(pb)
	sig, err := f.signer.Sign(context.Background(), []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	return input + "." + base64.RawURLEncoding.EncodeToString(sig)
}

// Signed tokens whose claims break the domain's rules are not accepted.
func TestStandardAccessTokenRejectsBadClaims(t *testing.T) {
	// reason is the rule the claims break, kept in the error for the logs.
	for name, tc := range map[string]struct {
		change func(map[string]any)
		reason error
	}{
		"sub is neither a user nor the client": {func(c map[string]any) { c["sub"] = "someone" }, domain.ErrInvalidTokenSubject},
		"user id 0":                            {func(c map[string]any) { c["sub"] = "0" }, domain.ErrInvalidTokenSubject},
		"no client_id":                         {func(c map[string]any) { delete(c, "client_id") }, domain.ErrInvalidClientID},
		"no jti":                               {func(c map[string]any) { delete(c, "jti") }, domain.ErrInvalidTokenID},
		"no iat":                               {func(c map[string]any) { delete(c, "iat") }, errNoIssuedAt},
		"scope not a string":                   {func(c map[string]any) { c["scope"] = []string{"users:read"} }, domain.ErrInvalidScope},
		"duplicate scope":                      {func(c map[string]any) { c["scope"] = "a a" }, domain.ErrInvalidScope},
		"lifetime over an hour": {func(c map[string]any) {
			c["exp"] = c["iat"].(float64) + float64(time.Hour/time.Second) + 1
		}, domain.ErrInvalidAccessTokenLifetime},
		"iat in the future": {func(c map[string]any) { c["iat"] = c["exp"].(float64) + 1 }, jwt.ErrTokenUsedBeforeIssued},
	} {
		f := newFixture(t)
		raw := f.resignPayload(t, f.issue(t), tc.change)
		_, err := f.verify(raw, testAudience)
		if !errors.Is(err, domain.ErrTokenInvalid) || !errors.Is(err, tc.reason) {
			t.Errorf("%s: err = %v, want %v with %v", name, err, domain.ErrTokenInvalid, tc.reason)
		}
	}
}

func TestStandardAccessTokenAcceptsTheFullMediaType(t *testing.T) {
	f := newFixture(t)
	raw := f.resign(t, f.issue(t), func(h map[string]any) { h["typ"] = "application/at+jwt" })
	if _, err := f.verify(raw, testAudience); err != nil {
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
	sig, err := f.signer.Sign(context.Background(), []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	return input + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestStandardAccessTokenRejects(t *testing.T) {
	for name, tc := range map[string]struct {
		token    func(*testing.T, *fixture) string
		audience domain.ResourceAudience
		want     error
	}{
		"empty":                {func(*testing.T, *fixture) string { return "" }, testAudience, domain.ErrTokenMissing},
		"another audience":     {func(t *testing.T, f *fixture) string { return f.issue(t) }, must(domain.NewResourceAudience("https://other.example.internal")), domain.ErrTokenAudience},
		"no audience to check": {func(t *testing.T, f *fixture) string { return f.issue(t) }, domain.ResourceAudience{}, domain.ErrTokenAudience},
		"expired": {func(t *testing.T, f *fixture) string {
			raw := f.issue(t)
			f.now = f.now.Add(10*time.Minute + time.Second)
			return raw
		}, testAudience, domain.ErrTokenExpired},
		"another issuer": {func(t *testing.T, f *fixture) string {
			other, _ := NewStandardAccessTokens("https://evil.example.internal")
			other.now = f.tokens.now
			raw, err := other.Issue(context.Background(), f.userToken(t), f.signer)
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
		"signed by another key": {func(t *testing.T, f *fixture) string {
			f.signer = newRSAKey(t, "k1") // same kid, different key
			return f.issue(t)
		}, testAudience, domain.ErrTokenInvalid},
		"tampered payload": {func(t *testing.T, f *fixture) string {
			parts := strings.Split(f.issue(t), ".")
			body, _ := json.Marshal(map[string]any{"sub": "1", "client_id": "c", "aud": testAudience.String(), "iss": testIssuer, "exp": f.now.Add(time.Hour).Unix(), "jti": "x"})
			return parts[0] + "." + base64.RawURLEncoding.EncodeToString(body) + "." + parts[2]
		}, testAudience, domain.ErrTokenInvalid},
		// The key is for RS256; HS256 with the public key as the secret must not pass.
		"algorithm confusion": {func(t *testing.T, f *fixture) string {
			claims := jwt.MapClaims{"sub": "1", "client_id": "c", "aud": testAudience.String(), "iss": testIssuer, "exp": f.now.Add(time.Hour).Unix(), "jti": "x"}
			tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
			tok.Header["kid"], tok.Header["typ"] = "k1", "at+jwt"
			raw, err := tok.SignedString(f.signer.private.PublicKey.N.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			return raw
		}, testAudience, domain.ErrTokenInvalid},
		"alg none": {func(t *testing.T, f *fixture) string {
			claims := jwt.MapClaims{"sub": "1", "client_id": "c", "aud": testAudience.String(), "iss": testIssuer, "exp": f.now.Add(time.Hour).Unix(), "jti": "x"}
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
		if _, err := f.verify(raw, tc.audience); !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", name, err, tc.want)
		}
	}
}

// Header checks keep their reason too.
func TestStandardAccessTokenRejectionKeepsTheReason(t *testing.T) {
	for name, tc := range map[string]struct {
		token  func(*testing.T, *fixture) string
		reason error
	}{
		"typ JWT": {func(t *testing.T, f *fixture) string {
			return f.resign(t, f.issue(t), func(h map[string]any) { h["typ"] = "JWT" })
		}, errNotAccessToken},
		"no kid": {func(t *testing.T, f *fixture) string {
			return f.resign(t, f.issue(t), func(h map[string]any) { delete(h, "kid") })
		}, errNoKeyID},
		"signed by another key": {func(t *testing.T, f *fixture) string {
			f.signer = newRSAKey(t, "k1")
			return f.issue(t)
		}, rsa.ErrVerification},
	} {
		f := newFixture(t)
		raw := tc.token(t, f)
		_, err := f.verify(raw, testAudience)
		if !errors.Is(err, domain.ErrTokenInvalid) || !errors.Is(err, tc.reason) {
			t.Errorf("%s: err = %v, want %v with %v", name, err, domain.ErrTokenInvalid, tc.reason)
		}
	}
}

func TestStandardAccessTokenKeyID(t *testing.T) {
	f := newFixture(t)
	kid, err := f.tokens.KeyID(context.Background(), f.issue(t))
	if err != nil || kid.String() != "k1" {
		t.Errorf("kid = %v, %v", kid, err)
	}
	if _, err := f.tokens.KeyID(context.Background(), ""); !errors.Is(err, domain.ErrTokenMissing) {
		t.Errorf("empty: err = %v", err)
	}
	if _, err := f.tokens.KeyID(context.Background(), "not.a.jwt"); !errors.Is(err, domain.ErrTokenInvalid) {
		t.Errorf("garbage: err = %v", err)
	}
}

// Without a key nothing is accepted, even a token that is otherwise right.
func TestStandardAccessTokenNeedsAKey(t *testing.T) {
	f := newFixture(t)
	_, err := f.tokens.Verify(context.Background(), f.issue(t), testAudience, domain.SigningPublicKey{})
	if !errors.Is(err, domain.ErrTokenInvalid) || !errors.Is(err, domain.ErrInvalidPublicKey) {
		t.Errorf("err = %v", err)
	}
}

func TestStandardAccessTokensNeedAnIssuer(t *testing.T) {
	if _, err := NewStandardAccessTokens(""); err == nil {
		t.Error("no error without an issuer")
	}
}
