//go:build integration

package app_test

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/x509"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/platform/kms/local"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
	"github.com/IT-TEPPEN/auth/internal/session/infra"
)

type signingKeysFixture struct {
	pool     *pgxpool.Pool
	db       *database.DB
	envelope *kms.Envelope
	events   *auditEvents
	now      time.Time
	keys     *app.SigningKeys
}

func newSigningKeys(t *testing.T) *signingKeysFixture {
	t.Helper()
	ctx := context.Background()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	master, err := local.New(bytes.Repeat([]byte{9}, kms.DataKeySize))
	if err != nil {
		t.Fatal(err)
	}
	envelope, err := kms.NewEnvelope(master)
	if err != nil {
		t.Fatal(err)
	}
	f := &signingKeysFixture{
		pool: pool, db: database.NewDB(pool), envelope: envelope, events: &auditEvents{},
		now: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	f.keys = f.service()
	return f
}

// service is another server on the same database.
func (f *signingKeysFixture) service() *app.SigningKeys {
	return app.NewSigningKeys(app.SigningKeyDeps{
		Tx: f.db, Locker: f.db, Audit: f.events,
		Keys:  infra.NewSigningKeys(f.db),
		Pairs: infra.NewSigningKeyPairs(f.db, f.envelope),
		Now:   func() time.Time { return f.now },
	})
}

func (f *signingKeysFixture) privateKeys(t *testing.T) map[string]kms.Sealed {
	t.Helper()
	rows, err := f.pool.Query(context.Background(), `SELECT kid, ciphertext, encrypted_key FROM standard_signing_private_keys`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]kms.Sealed{}
	for rows.Next() {
		var kid string
		var s kms.Sealed
		if err := rows.Scan(&kid, &s.Ciphertext, &s.EncryptedKey); err != nil {
			t.Fatal(err)
		}
		out[kid] = s
	}
	return out
}

func TestEnsureCreatesTheFirstKeys(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	ring, err := f.keys.Ensure(ctx, domain.StandardAccessTokenKeys)
	if err != nil {
		t.Fatal(err)
	}
	signing, ok1 := ring.Signing(f.now)
	next, ok2 := ring.Next(f.now)
	if !ok1 || !ok2 || len(ring.Keys()) != 2 {
		t.Fatalf("keys = %v", ring.Keys())
	}
	if got := f.events.summary(); strings.Count(got, "system/ signing_keys:create signing_keys/") != 2 {
		t.Errorf("audit = %s", got)
	}

	// The private halves are sealed, open only with their own kid, and match the public halves.
	sealed := f.privateKeys(t)
	for _, k := range []domain.SigningKey{signing, next} {
		s, ok := sealed[k.ID().String()]
		if !ok {
			t.Fatalf("no private key for %s", k.ID())
		}
		der, err := f.envelope.Open(ctx, s, map[string]string{"kid": k.ID().String(), "purpose": "standard_access_token"})
		if err != nil {
			t.Fatal(err)
		}
		private, err := x509.ParsePKCS8PrivateKey(der)
		if err != nil {
			t.Fatal(err)
		}
		if !private.(*rsa.PrivateKey).PublicKey.Equal(k.PublicKey().RSA()) {
			t.Errorf("%s: the private key does not match", k.ID())
		}
		if _, err := f.envelope.Open(ctx, s, map[string]string{"kid": "other", "purpose": "standard_access_token"}); !errors.Is(err, kms.ErrDecrypt) {
			t.Errorf("opened under another kid: %v", err)
		}
	}

	// Loaded again, the ring is the same.
	again, err := f.keys.Ensure(ctx, domain.StandardAccessTokenKeys)
	if err != nil || len(again.Keys()) != 2 || len(f.events.events) != 2 {
		t.Errorf("second Ensure: %v keys, %d events, %v", len(again.Keys()), len(f.events.events), err)
	}
	if s, _ := again.Signing(f.now); s.ID() != signing.ID() || !s.SigningUntil().Equal(signing.SigningUntil()) {
		t.Errorf("reloaded signing key = %v", s)
	}
}

// When the next key starts signing, a new next key is made and the old key's private half is deleted.
func TestEnsureAddsTheNextKeyAndDropsOldPrivateKeys(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	first, err := f.keys.Ensure(ctx, domain.StandardAccessTokenKeys)
	if err != nil {
		t.Fatal(err)
	}
	old, _ := first.Signing(f.now)
	f.now = f.now.Add(domain.KeySigningPeriod)
	ring, err := f.keys.Ensure(ctx, domain.StandardAccessTokenKeys)
	if err != nil {
		t.Fatal(err)
	}
	if len(ring.Keys()) != 3 || ring.NeedsKey(f.now) {
		t.Errorf("keys = %d", len(ring.Keys()))
	}
	if _, ok := f.privateKeys(t)[old.ID().String()]; ok {
		t.Error("the old key's private half is still stored")
	}
	if len(f.privateKeys(t)) != 2 {
		t.Errorf("private keys = %d", len(f.privateKeys(t)))
	}
	if _, ok := ring.Verifier(old.ID(), f.now); !ok {
		t.Error("the old key no longer verifies")
	}
}

// Servers that start together make the keys once.
func TestEnsureFromManyServers(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	var wg sync.WaitGroup
	errs := make(chan error, 5)
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := f.service().Ensure(ctx, domain.StandardAccessTokenKeys)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM standard_signing_keys`).Scan(&n); err != nil || n != 2 {
		t.Errorf("keys = %d, %v", n, err)
	}
}

// A private half whose key is never saved is refused at commit.
func TestPrivateKeyWithoutItsKeyIsRefused(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	pairs := infra.NewSigningKeyPairs(f.db, f.envelope)
	err := f.db.WithinTx(ctx, func(ctx context.Context) error {
		_, _, err := pairs.Generate(ctx, domain.StandardAccessTokenKeys)
		return err
	})
	if err == nil {
		t.Error("committed a private key without its key")
	}
	if len(f.privateKeys(t)) != 0 {
		t.Error("a private key was left behind")
	}
}

// A revocation saved by SaveKeyRing is read back.
func TestRevocationIsStored(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	ring, err := f.keys.Ensure(ctx, domain.StandardAccessTokenKeys)
	if err != nil {
		t.Fatal(err)
	}
	signing, _ := ring.Signing(f.now)
	if _, err := ring.Revoke(signing.ID(), f.now); err != nil {
		t.Fatal(err)
	}
	store := infra.NewSigningKeys(f.db)
	if err := store.SaveKeyRing(ctx, ring); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.LoadKeyRing(ctx, domain.StandardAccessTokenKeys)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := loaded.Verifier(signing.ID(), f.now); ok {
		t.Error("the revoked key verifies after loading")
	}
	if next, ok := loaded.Signing(f.now); !ok || next.ID() == signing.ID() {
		t.Errorf("signing after revocation = %v, %v", next.ID(), ok)
	}
}

// Standard tokens are signed and verified with the current keys, and a revocation reaches the
// server at its next reload, within KeyReloadInterval.
func TestStandardTokensFollowARevocation(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	codec, err := infra.NewStandardAccessTokens("https://auth.example.internal")
	if err != nil {
		t.Fatal(err)
	}
	tokens := app.NewStandardTokens(f.keys, codec)
	if err := tokens.Prepare(ctx); err != nil {
		t.Fatal(err)
	}
	audience, _ := domain.NewResourceAudience("https://api.example.internal")
	client, _ := domain.NewClientID("batch")
	subject, _ := domain.ClientSubject(client)
	lifetime, _ := domain.NewAccessTokenLifetime(time.Minute)
	issued := 0
	issue := func() string {
		t.Helper()
		issued++
		// The codec checks exp with the real clock, so the token is issued now.
		id, _ := domain.NewTokenID(fmt.Sprintf("jti-%d", issued))
		tok, err := domain.NewStandardAccessToken(domain.StandardAccessTokenInput{
			Subject: subject, Client: client, Audience: audience, ID: id, IssuedAt: time.Now(), Lifetime: lifetime,
		})
		if err != nil {
			t.Fatal(err)
		}
		raw, err := tokens.Issue(ctx, tok)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}

	first := issue()
	if _, err := tokens.Verify(ctx, first, audience); err != nil {
		t.Fatalf("Verify: %v", err)
	}
	signing, err := codec.KeyID(ctx, first)
	if err != nil {
		t.Fatal(err)
	}

	// Another server revokes the signing key.
	store := infra.NewSigningKeys(f.db)
	ring, err := store.LoadKeyRing(ctx, domain.StandardAccessTokenKeys)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ring.Revoke(signing, f.now); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveKeyRing(ctx, ring); err != nil {
		t.Fatal(err)
	}

	// Until the reload, this server still uses what it read.
	f.now = f.now.Add(app.KeyReloadInterval - time.Second)
	if _, err := tokens.Verify(ctx, first, audience); err != nil {
		t.Errorf("before the reload: %v", err)
	}
	f.now = f.now.Add(time.Second)
	if _, err := tokens.Verify(ctx, first, audience); !errors.Is(err, domain.ErrTokenInvalid) || !errors.Is(err, domain.ErrUnknownSigningKey) {
		t.Errorf("after the reload: %v", err)
	}
	second := issue()
	if next, err := codec.KeyID(ctx, second); err != nil || next == signing {
		t.Fatalf("key after the revocation = %v, %v", next, err)
	}
	if _, err := tokens.Verify(ctx, second, audience); err != nil {
		t.Errorf("a token from the new key: %v", err)
	}
	published, err := tokens.PublishedKeys(ctx)
	if err != nil || len(published) != 2 { // the promoted key and a new next key
		t.Errorf("published = %d, %v", len(published), err)
	}

	// Keys that cannot be read are not a bad token: the caller answers 500, not 401.
	f.now = f.now.Add(app.KeyReloadInterval)
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := tokens.Verify(canceled, second, audience); err == nil || errors.Is(err, domain.ErrTokenInvalid) {
		t.Errorf("keys not read: %v", err)
	}
}
