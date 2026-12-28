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

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/platform/kms/local"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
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
	keys     *app.KeepSigningKeysInternalUsecase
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

func (f *signingKeysFixture) repository() *infra.PostgresSigningKeyRepository {
	return infra.NewPostgresSigningKeyRepository(f.db, f.envelope, f.events)
}

// service is another server on the same database.
func (f *signingKeysFixture) service() *app.KeepSigningKeysInternalUsecase {
	return app.NewKeepSigningKeysInternalUsecase(app.KeepSigningKeysInternalDeps{
		SigningKeyRepository: f.repository(),
		Now:                  func() time.Time { return f.now },
	})
}

var (
	keyAdmin    = principaltest.User(1, true)
	keyNotAdmin = principaltest.User(2, false)
)

// revoke runs RevokeSigningKeyUsecase with repository as the server's.
func (f *signingKeysFixture) revoke(actor principal.Principal, kid string, repository domain.SigningKeyRepository) ([]app.ListedSigningKey, error) {
	u := app.NewRevokeSigningKeyUsecase(app.RevokeSigningKeyDeps{SigningKeyRepository: repository, Now: func() time.Time { return f.now }})
	out, err := u.Run(context.Background(), app.RevokeSigningKeyInput{Actor: actor, KeyID: kid})
	return out.Keys, err
}

func (f *signingKeysFixture) rotate(actor principal.Principal) ([]app.ListedSigningKey, error) {
	u := app.NewRotateSigningKeysUsecase(app.RotateSigningKeysDeps{SigningKeyRepository: f.repository(), Now: func() time.Time { return f.now }})
	out, err := u.Run(context.Background(), app.RotateSigningKeysInput{Actor: actor})
	return out.Keys, err
}

// revokeOnly revokes a key and makes no new one, to see the revocation alone.
func (f *signingKeysFixture) revokeOnly(t *testing.T, id domain.KeyID) {
	t.Helper()
	by, err := domain.NewAccountID(keyAdmin.AccountID())
	if err != nil {
		t.Fatal(err)
	}
	err = f.repository().Update(context.Background(), domain.StandardAccessTokenKeys, f.now,
		func(_ context.Context, ring *domain.KeyRing, _ domain.NewKeyPair) error {
			_, err := ring.Revoke(by, id, f.now)
			return err
		})
	if err != nil {
		t.Fatal(err)
	}
}

// states lists the keys as "kid=state", oldest first, naming the kids k1, k2, ... in that order.
func states(keys []app.ListedSigningKey) string {
	var out []string
	for i, k := range keys {
		out = append(out, fmt.Sprintf("k%d=%s", i+1, k.State))
	}
	return strings.Join(out, " ")
}

func keep(ctx context.Context, u *app.KeepSigningKeysInternalUsecase) (*domain.KeyRing, error) {
	out, err := u.Run(ctx, app.KeepSigningKeysInternalInput{Purpose: domain.StandardAccessTokenKeys.String()})
	return out.Ring, err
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

func TestKeepSigningKeysCreatesTheFirstKeys(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	ring, err := keep(ctx, f.keys)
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
	again, err := keep(ctx, f.keys)
	if err != nil || len(again.Keys()) != 2 || len(f.events.events) != 2 {
		t.Errorf("second run: %v keys, %d events, %v", len(again.Keys()), len(f.events.events), err)
	}
	if s, _ := again.Signing(f.now); s.ID() != signing.ID() || !s.SigningUntil().Equal(signing.SigningUntil()) {
		t.Errorf("reloaded signing key = %v", s)
	}
}

// When the next key starts signing, a new next key is made and the old key's private half is deleted.
func TestKeepSigningKeysAddsTheNextKeyAndDropsOldPrivateKeys(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	first, err := keep(ctx, f.keys)
	if err != nil {
		t.Fatal(err)
	}
	old, _ := first.Signing(f.now)
	f.now = f.now.Add(domain.KeySigningPeriod)
	ring, err := keep(ctx, f.keys)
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
func TestKeepSigningKeysFromManyServers(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	var wg sync.WaitGroup
	errs := make(chan error, 5)
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := keep(ctx, f.service())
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

// A private half whose key is never added to the ring is refused at commit.
func TestPrivateKeyWithoutItsKeyIsRefused(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	err := f.repository().Update(ctx, domain.StandardAccessTokenKeys, f.now,
		func(_ context.Context, _ *domain.KeyRing, newKeyPair domain.NewKeyPair) error {
			_, _, err := newKeyPair()
			return err
		})
	if err == nil {
		t.Error("committed a private key without its key")
	}
	if len(f.privateKeys(t)) != 0 {
		t.Error("a private key was left behind")
	}
}

// A revocation saved by Update is read back.
func TestRevocationIsStored(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	ring, err := keep(ctx, f.keys)
	if err != nil {
		t.Fatal(err)
	}
	signing, _ := ring.Signing(f.now)
	if _, err := f.revoke(keyAdmin, signing.ID().String(), f.repository()); err != nil {
		t.Fatal(err)
	}
	loaded, err := f.repository().LoadKeyRing(ctx, domain.StandardAccessTokenKeys)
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

// Revoking the signing key: the next key signs at once, a new next key is made, and the audit log
// names the administrator (ADR-021 §4).
func TestRevokeTheSigningKey(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	ring, err := keep(ctx, f.keys)
	if err != nil {
		t.Fatal(err)
	}
	signing, _ := ring.Signing(f.now)
	next, _ := ring.Next(f.now)
	f.events.events = nil
	f.now = f.now.Add(time.Hour)

	keys, err := f.revoke(keyAdmin, signing.ID().String(), f.repository())
	if err != nil {
		t.Fatal(err)
	}
	if got, want := states(keys), "k1=revoked k2=signing k3=next"; got != want {
		t.Errorf("keys = %s, want %s", got, want)
	}
	if want := "user/1 signing_keys:revoke signing_keys/" + signing.ID().String() + " success\n" +
		"system/ signing_keys:create signing_keys/" + keys[2].Key.ID().String() + " success"; f.events.summary() != want {
		t.Errorf("audit = %s\nwant %s", f.events.summary(), want)
	}
	details := f.events.events[0].Details
	if details["state"] != "signing" || details["promoted"] != next.ID().String() || details["purpose"] != "standard_access_token" {
		t.Errorf("details = %v", details)
	}
	if _, ok := f.privateKeys(t)[signing.ID().String()]; ok {
		t.Error("the revoked key's private half is kept")
	}
}

// Revocation needs neither KMS nor a new key: it stands when no key can be made, and the next run of
// KeepSigningKeysInternalUsecase makes the missing key.
func TestRevocationStandsWithoutKMS(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	ring, err := keep(ctx, f.keys)
	if err != nil {
		t.Fatal(err)
	}
	next, _ := ring.Next(f.now)
	withoutKMS := infra.NewPostgresSigningKeyRepository(f.db, nil, f.events)
	f.events.events = nil
	keys, err := f.revoke(keyAdmin, next.ID().String(), withoutKMS)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := states(keys), "k1=signing k2=revoked"; got != want {
		t.Errorf("keys = %s, want %s", got, want)
	}
	if details := f.events.events[0].Details; details["state"] != "next" || details["promoted"] != nil {
		t.Errorf("details = %v", details)
	}
	if ring, err = keep(ctx, f.keys); err != nil {
		t.Fatal(err)
	}
	if _, ok := ring.Next(f.now); !ok {
		t.Error("no next key after KeepSigningKeysInternalUsecase")
	}
}

func TestRevokeRefusals(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	ring, err := keep(ctx, f.keys)
	if err != nil {
		t.Fatal(err)
	}
	signing, _ := ring.Signing(f.now)
	kid := signing.ID().String()
	f.events.events = nil

	_, err = f.revoke(keyNotAdmin, kid, f.repository())
	if d := new(audit.Denial); !errors.As(err, &d) || !errors.Is(err, app.ErrNotAllowedRevokeSigningKey) ||
		d.Action != "signing_keys:revoke" || d.Target.ID != kid {
		t.Errorf("not an admin: %v", err)
	}
	for _, unknown := range []string{"no-such-kid", ""} {
		if _, err := f.revoke(keyAdmin, unknown, f.repository()); !errors.Is(err, domain.ErrUnknownSigningKey) {
			t.Errorf("unknown kid %q: %v", unknown, err)
		}
	}
	if _, err := f.revoke(keyAdmin, kid, f.repository()); err != nil {
		t.Fatal(err)
	}
	if _, err := f.revoke(keyAdmin, kid, f.repository()); !errors.Is(err, domain.ErrKeyNotRevocable) {
		t.Errorf("twice: %v", err)
	}
}

// Rotating: the next key signs now, the current one verifies only (its tokens stay valid), a new
// next key is made, and the audit log names the administrator.
func TestRotateSigningKeys(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	ring, err := keep(ctx, f.keys)
	if err != nil {
		t.Fatal(err)
	}
	signing, _ := ring.Signing(f.now)
	next, _ := ring.Next(f.now)
	f.events.events = nil
	f.now = f.now.Add(time.Hour)

	_, err = f.rotate(keyNotAdmin)
	if d := new(audit.Denial); !errors.As(err, &d) || !errors.Is(err, app.ErrNotAllowedRotateSigningKeys) || d.Action != "signing_keys:rotate" {
		t.Errorf("not an admin: %v", err)
	}
	keys, err := f.rotate(keyAdmin)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := states(keys), "k1=verify_only k2=signing k3=next"; got != want {
		t.Errorf("keys = %s, want %s", got, want)
	}
	if want := "user/1 signing_keys:rotate signing_keys/" + next.ID().String() + " success\n" +
		"system/ signing_keys:create signing_keys/" + keys[2].Key.ID().String() + " success"; f.events.summary() != want {
		t.Errorf("audit = %s\nwant %s", f.events.summary(), want)
	}
	if previous := f.events.events[0].Details["previous"]; previous != signing.ID().String() {
		t.Errorf("previous = %v", previous)
	}
}
