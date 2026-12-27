//go:build integration

package app_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/platform/kms/local"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
	"github.com/IT-TEPPEN/auth/internal/session/infra"
)

// signingServer signs and verifies tokens with the keys it loaded.
type signingServer struct {
	keys   *infra.SigningKeyCache
	tokens *infra.StandardAccessTokens
}

func (f *signingKeysFixture) server(t *testing.T, repository *infra.PostgresSigningKeyRepository) signingServer {
	t.Helper()
	keys := infra.NewSigningKeyCache(repository, domain.StandardAccessTokenKeys, func() time.Time { return f.now })
	tokens, err := infra.NewStandardAccessTokens(keys, "https://auth.example.internal")
	if err != nil {
		t.Fatal(err)
	}
	return signingServer{keys: keys, tokens: tokens}
}

func (s signingServer) reload(t *testing.T) {
	t.Helper()
	if err := s.keys.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
}

var ordersAPI = mustBe(domain.NewResourceAudience("https://auth.example.internal/apis/api-orders"))

func mustBe[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func (s signingServer) issue() (string, error) {
	return s.tokens.Issue(context.Background(), mustBe(domain.NewStandardAccessToken(domain.StandardAccessTokenClaims{
		Subject:  mustBe(domain.UserSubject(mustBe(domain.NewAccountID(1)))),
		Client:   mustBe(domain.NewClientID("app-a")),
		Audience: ordersAPI,
		ID:       mustBe(domain.NewTokenID("jti-1")),
		IssuedAt: time.Now(),
		Lifetime: mustBe(domain.NewAccessTokenLifetime(time.Hour)),
	})))
}

// signsWith issues a token and checks that its kid is id.
func (s signingServer) signsWith(t *testing.T, id domain.KeyID) string {
	t.Helper()
	raw, err := s.issue()
	if err != nil {
		t.Fatal(err)
	}
	header, err := base64.RawURLEncoding.DecodeString(strings.Split(raw, ".")[0])
	if err != nil {
		t.Fatal(err)
	}
	var h struct{ Kid string }
	if err := json.Unmarshal(header, &h); err != nil || h.Kid != id.String() {
		t.Errorf("signed with %s, want %s (%v)", h.Kid, id, err)
	}
	return raw
}

func (s signingServer) verify(raw string) error {
	_, err := s.tokens.Verify(context.Background(), raw, ordersAPI)
	return err
}

// Every server signs with the same key, verifies the others' tokens, and moves to the next key on
// time, even when it cannot reload.
func TestServersSignWithTheSharedKeys(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	a, b := f.server(t, f.repository()), f.server(t, f.repository())
	if _, err := a.issue(); err == nil {
		t.Error("signed before any key was loaded")
	}
	ring := mustBe(keep(ctx, f.keys))
	signing, _ := ring.Signing(f.now)
	next, _ := ring.Next(f.now)
	a.reload(t)
	b.reload(t)
	old := a.signsWith(t, signing.ID())
	if err := b.verify(old); err != nil {
		t.Errorf("another server's token: %v", err)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := a.keys.Reload(canceled); err == nil {
		t.Error("reloaded without the database")
	}
	a.signsWith(t, signing.ID())
	f.now = signing.SigningUntil()
	a.signsWith(t, next.ID())
	if err := a.verify(old); err != nil {
		t.Errorf("a token of the key that stopped signing: %v", err)
	}
	f.now = signing.RetiresAt()
	if err := a.verify(old); !errors.Is(err, domain.ErrTokenInvalid) {
		t.Errorf("a token of a retired key: %v", err)
	}
}

// A revocation takes effect at the next reload: the revoked key no longer verifies and the next one signs.
func TestReloadFollowsARevocation(t *testing.T) {
	f := newSigningKeys(t)
	ring := mustBe(keep(context.Background(), f.keys))
	signing, _ := ring.Signing(f.now)
	next, _ := ring.Next(f.now)
	server := f.server(t, f.repository())
	server.reload(t)
	raw := server.signsWith(t, signing.ID())

	f.revokeOnly(t, signing.ID())
	server.reload(t)
	if err := server.verify(raw); !errors.Is(err, domain.ErrTokenInvalid) {
		t.Errorf("a token of the revoked key: %v", err)
	}
	server.signsWith(t, next.ID())
}

// Without the master key a server reports it and does not sign, but still verifies.
func TestKeysThatDoNotOpenStillVerify(t *testing.T) {
	f := newSigningKeys(t)
	mustBe(keep(context.Background(), f.keys))
	good := f.server(t, f.repository())
	good.reload(t)
	raw := mustBe(good.issue())

	other := mustBe(kms.NewEnvelope(mustBe(local.New(bytes.Repeat([]byte{8}, kms.DataKeySize)))))
	bad := f.server(t, infra.NewPostgresSigningKeyRepository(f.db, other, f.events))
	if err := bad.keys.Reload(context.Background()); err == nil {
		t.Error("opened with another master key")
	}
	if _, err := bad.issue(); err == nil {
		t.Error("signed with a key that did not open")
	}
	if err := bad.verify(raw); err != nil {
		t.Errorf("verify: %v", err)
	}
}
