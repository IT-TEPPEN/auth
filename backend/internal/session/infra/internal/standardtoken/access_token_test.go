package standardtoken

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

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

type fixture struct {
	private *rsa.PrivateKey
	keys    *SigningKeyCache
	tokens  *StandardAccessTokens
	now     time.Time
}

func newFixture(t *testing.T) *fixture { return newFixtureWithKey(t, "k1") }

// newFixtureWithKey is a server whose only key is kid.
func newFixtureWithKey(t *testing.T, kid string) *fixture {
	t.Helper()
	f := &fixture{private: must(rsa.GenerateKey(rand.Reader, 2048)), now: time.Unix(1_800_000_000, 0)}
	clock := func() time.Time { return f.now }
	id := must(domain.NewKeyID(kid))
	key := must(domain.RestoreSigningKey(id, domain.StandardAccessTokenKeys, must(domain.NewRS256PublicKey(&f.private.PublicKey)),
		f.now, f.now, f.now.Add(domain.KeySigningPeriod), time.Time{}))
	f.keys = NewSigningKeyCache(nil, domain.StandardAccessTokenKeys, clock)
	f.keys.ring = must(domain.RestoreKeyRing(domain.StandardAccessTokenKeys, []domain.SigningKey{key}))
	f.keys.opened = map[domain.KeyID]*rsa.PrivateKey{id: f.private}
	f.tokens = must(NewStandardAccessTokens(f.keys, testIssuer))
	f.tokens.now = clock
	return f
}

// userToken is a token a user got through app-a for testAudience.
func (f *fixture) userToken(t *testing.T) domain.StandardAccessToken {
	t.Helper()
	client := must(domain.NewClientID("app-a"))
	tok, err := domain.NewStandardAccessToken(domain.StandardAccessTokenClaims{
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
	raw, err := f.tokens.Issue(context.Background(), tok)
	if err != nil {
		t.Fatal(err)
	}
	return raw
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

	got, err := f.tokens.Verify(context.Background(), raw, testAudience)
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

// Without scopes there is no scope claim.
func TestStandardAccessTokenForASystemUser(t *testing.T) {
	f := newFixture(t)
	systemUser := must(domain.SystemUserSubject("sysuser-abcd1234"))
	tok, err := domain.NewStandardAccessToken(domain.StandardAccessTokenClaims{
		Subject:  systemUser,
		Client:   must(domain.NewClientID("app-a")),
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
	got, err := f.tokens.Verify(context.Background(), raw, testAudience)
	if err != nil {
		t.Fatal(err)
	}
	if got != tok || got.Subject() != systemUser || !got.Scopes().IsEmpty() {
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
	sig, err := must(f.keys.signing()).sign([]byte(input))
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
		_, err := f.tokens.Verify(context.Background(), raw, testAudience)
		if !errors.Is(err, domain.ErrTokenInvalid) || !errors.Is(err, tc.reason) {
			t.Errorf("%s: err = %v, want %v with %v", name, err, domain.ErrTokenInvalid, tc.reason)
		}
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
	sig, err := must(f.keys.signing()).sign([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	return input + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestWrongAudienceTellsTheToken(t *testing.T) {
	f := newFixtureWithKey(t, "k1")
	other := must(domain.NewResourceAudience("https://other.example.internal"))
	issued := f.userToken(t)
	raw := must(f.tokens.Issue(context.Background(), issued))
	_, err := f.tokens.Verify(context.Background(), raw, other)
	if wrong := new(domain.WrongAudienceError); !errors.As(err, &wrong) || wrong.Token != issued {
		t.Errorf("err = %v, want one with %+v", err, issued)
	}
	// Not one that has ended, nor one this server did not issue.
	f.now = f.now.Add(time.Hour)
	if _, err := f.tokens.Verify(context.Background(), raw, other); errors.Is(err, domain.ErrTokenAudience) {
		t.Errorf("expired = %v", err)
	}
	f.now = f.now.Add(-time.Hour)
	parts := strings.Split(raw, ".")
	forged := parts[0] + "." + parts[1] + "." + strings.Split(must(f.tokens.Issue(context.Background(), must(domain.NewStandardAccessToken(domain.StandardAccessTokenClaims{
		Subject: issued.Subject(), Client: issued.Client(), Audience: other, ID: issued.JWTID(), IssuedAt: f.now, Lifetime: must(domain.NewAccessTokenLifetime(time.Minute)),
	})))), ".")[2]
	if _, err := f.tokens.Verify(context.Background(), forged, other); errors.Is(err, domain.ErrTokenAudience) {
		t.Errorf("forged = %v", err)
	}
}

func TestStandardAccessTokenRejects(t *testing.T) {
	ctx := context.Background()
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
			other, _ := NewStandardAccessTokens(f.keys, "https://evil.example.internal")
			other.now = f.tokens.now
			raw, err := other.Issue(context.Background(), f.userToken(t))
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
			return newFixtureWithKey(t, "k2").issue(t)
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
			raw, err := tok.SignedString(f.private.PublicKey.N.Bytes())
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
		if _, err := f.tokens.Verify(ctx, raw, tc.audience); !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", name, err, tc.want)
		}
	}
}

// Header checks keep their reason too.
func TestStandardAccessTokenRejectionKeepsTheReason(t *testing.T) {
	// Only RS256 is accepted today; the second one guards the day another is.
	accepted := standardAlgorithms
	standardAlgorithms = []string{"RS256", "RS512"}
	defer func() { standardAlgorithms = accepted }()
	for name, tc := range map[string]struct {
		token  func(*testing.T, *fixture) string
		reason error
	}{
		"typ JWT": {func(t *testing.T, f *fixture) string {
			return f.resign(t, f.issue(t), func(h map[string]any) { h["typ"] = "JWT" })
		}, domain.ErrNotStandardToken},
		"no kid": {func(t *testing.T, f *fixture) string {
			return f.resign(t, f.issue(t), func(h map[string]any) { delete(h, "kid") })
		}, errNoKeyID},
		"unknown key": {func(t *testing.T, f *fixture) string {
			return newFixtureWithKey(t, "k2").issue(t)
		}, errUnknownKey},
		"key for another algorithm": {func(t *testing.T, f *fixture) string {
			return f.resign(t, f.issue(t), func(h map[string]any) { h["alg"] = "RS512" })
		}, errAlgorithmMismatch},
	} {
		f := newFixture(t)
		raw := tc.token(t, f)
		_, err := f.tokens.Verify(context.Background(), raw, testAudience)
		if !errors.Is(err, domain.ErrTokenInvalid) || !errors.Is(err, tc.reason) {
			t.Errorf("%s: err = %v, want %v with %v", name, err, domain.ErrTokenInvalid, tc.reason)
		}
	}
}

// A server that has not loaded its keys (e.g. the database was down at startup) cannot call a token
// bad: the caller answers 500, not 401.
func TestStandardAccessTokenBeforeTheKeysAreLoaded(t *testing.T) {
	f := newFixture(t)
	raw := f.issue(t)
	tokens := must(NewStandardAccessTokens(NewSigningKeyCache(nil, domain.StandardAccessTokenKeys, nil), testIssuer))
	if _, err := tokens.Issue(context.Background(), f.userToken(t)); !errors.Is(err, errNoSigningKey) {
		t.Errorf("issue: err = %v", err)
	}
	_, err := tokens.Verify(context.Background(), raw, testAudience)
	if !errors.Is(err, errKeysNotLoaded) || errors.Is(err, domain.ErrTokenInvalid) {
		t.Errorf("err = %v", err)
	}
}

func TestStandardAccessTokensNeedAnIssuer(t *testing.T) {
	if _, err := NewStandardAccessTokens(nil, ""); err == nil {
		t.Error("no error without an issuer")
	}
}

// The apps a request went through are nested, the one that calls now outermost (RFC 8693 §4.1).
func TestActorsRoundTrip(t *testing.T) {
	f := newFixture(t)
	id := func(s string) domain.ClientID { return must(domain.NewClientID(s)) }
	token := func(client string, actors domain.ActorChain) domain.StandardAccessToken {
		return must(domain.NewStandardAccessToken(domain.StandardAccessTokenClaims{
			Subject: f.userToken(t).Subject(), Client: id(client), Actors: actors, Audience: testAudience,
			ID: must(domain.NewTokenID("jti-2")), IssuedAt: f.now, Lifetime: must(domain.NewAccessTokenLifetime(time.Minute)),
		}))
	}
	second := token("app-b", must(f.userToken(t).ActorsAt(id("app-b"))))
	third := token("app-c", must(second.ActorsAt(id("app-c"))))

	raw := f.sign(t, third)
	got, _ := json.Marshal(decodePart(t, raw, 1)["act"])
	if want := `{"act":{"act":{"sub":"app-a"},"sub":"app-b"},"sub":"app-c"}`; string(got) != want {
		t.Errorf("act = %s, want %s", got, want)
	}
	if verified, err := f.tokens.Verify(context.Background(), raw, testAudience); err != nil || verified != third {
		t.Errorf("verified = %+v, %v", verified, err)
	}

	for name, act := range map[string]any{
		"not an object":     "app-b",
		"no sub":            map[string]any{"act": map[string]any{"sub": "app-a"}},
		"one app":           map[string]any{"sub": "app-c"},
		"another client_id": map[string]any{"sub": "app-b", "act": map[string]any{"sub": "app-a"}},
	} {
		claims := f.tokens.claimsOf(third)
		claims["act"] = act
		raw := must(signJWS(must(f.keys.signing()), typAccessToken, claims))
		if _, err := f.tokens.Verify(context.Background(), raw, testAudience); !errors.Is(err, domain.ErrTokenInvalid) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
