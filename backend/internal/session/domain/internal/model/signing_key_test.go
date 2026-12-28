package model

import (
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

var (
	publicOnce sync.Once
	publicKey  value.SigningPublicKey
)

func testPublicKey(t *testing.T) value.SigningPublicKey {
	t.Helper()
	publicOnce.Do(func() {
		private, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			panic(err)
		}
		if publicKey, err = value.NewRS256PublicKey(&private.PublicKey); err != nil {
			panic(err)
		}
	})
	return publicKey
}

var t0 = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

// admin is the administrator who revokes and rotates.
var admin = func() value.AccountID {
	id, err := value.NewAccountID(1)
	if err != nil {
		panic(err)
	}
	return id
}()

const day = 24 * time.Hour

// ring adds keys named k1, k2, ... while the ring needs them, as the use case does.
type ringFixture struct {
	t    *testing.T
	ring *KeyRing
	n    int
}

func newRing(t *testing.T) *ringFixture {
	t.Helper()
	r, err := RestoreKeyRing(value.StandardAccessTokenKeys, nil)
	if err != nil {
		t.Fatal(err)
	}
	return &ringFixture{t: t, ring: r}
}

func (f *ringFixture) fill(now time.Time) {
	f.t.Helper()
	for f.ring.NeedsKey(now) {
		f.n++
		id, _ := value.NewKeyID(fmt.Sprintf("k%d", f.n))
		if _, err := f.ring.AddKey(id, testPublicKey(f.t), now); err != nil {
			f.t.Fatal(err)
		}
	}
}

func (f *ringFixture) key(name string) SigningKey {
	f.t.Helper()
	for _, k := range f.ring.Keys() {
		if k.ID().String() == name {
			return k
		}
	}
	f.t.Fatalf("no key %s", name)
	return SigningKey{}
}

func (f *ringFixture) states(now time.Time) string {
	s := ""
	for _, k := range f.ring.Keys() {
		s += fmt.Sprintf("%s=%s ", k.ID(), k.State(now))
	}
	return s
}

func kid(s string) value.KeyID {
	id, _ := value.NewKeyID(s)
	return id
}

// The first key signs at once; the second waits until the first ends.
func TestFirstKeys(t *testing.T) {
	f := newRing(t)
	f.fill(t0)
	if got, want := f.states(t0), "k1=signing k2=next "; got != want {
		t.Errorf("states = %q, want %q", got, want)
	}
	if k2 := f.key("k2"); !k2.SigningFrom().Equal(t0.Add(value.KeySigningPeriod)) {
		t.Errorf("k2 signs from %v", k2.SigningFrom())
	}
	if f.ring.NeedsKey(t0) {
		t.Error("still needs a key")
	}
	if _, err := f.ring.AddKey(kid("k9"), testPublicKey(t), t0); !errors.Is(err, ErrKeyRingFull) {
		t.Errorf("AddKey on a full ring: %v", err)
	}
}

// Time alone moves the keys along; the ring asks for a new next key when the next one starts.
func TestKeysMoveWithTime(t *testing.T) {
	f := newRing(t)
	f.fill(t0)
	end := t0.Add(value.KeySigningPeriod)
	window := value.StandardAccessTokenKeys.VerifyWindow()
	for _, c := range []struct {
		at   time.Time
		want string
	}{
		{end.Add(-time.Second), "k1=signing k2=next "},
		{end, "k1=verify_only k2=signing "},
		{end.Add(window - time.Second), "k1=verify_only k2=signing "},
		{end.Add(window), "k1=retired k2=signing "},
	} {
		if got := f.states(c.at); got != c.want {
			t.Errorf("at %v: %q, want %q", c.at, got, c.want)
		}
	}
	if !f.ring.NeedsKey(end) {
		t.Fatal("no new next key asked for")
	}
	f.fill(end)
	if k3 := f.key("k3"); !k3.SigningFrom().Equal(end.Add(value.KeySigningPeriod)) || !k3.PublishedAt().Equal(end) {
		t.Errorf("k3 = %v..%v", k3.PublishedAt(), k3.SigningFrom())
	}
}

// Exactly one key signs at any time, and the next one is published a day or more before it signs.
func TestOneSigningKeyAtATime(t *testing.T) {
	f := newRing(t)
	for now := t0; now.Before(t0.Add(200 * day)); now = now.Add(6 * time.Hour) {
		f.fill(now)
		signing := 0
		for _, k := range f.ring.Keys() {
			if k.State(now) == value.KeySigning {
				signing++
			}
			if k.SigningFrom().After(t0) && k.SigningFrom().Sub(k.PublishedAt()) < value.KeyPublishLead {
				t.Fatalf("%s published %v before signing", k.ID(), k.SigningFrom().Sub(k.PublishedAt()))
			}
		}
		if signing != 1 {
			t.Fatalf("at %v: %d keys sign: %s", now, signing, f.states(now))
		}
	}
}

func TestRevokeTheSigningKey(t *testing.T) {
	f := newRing(t)
	f.fill(t0)
	now := t0.Add(3 * day)
	revoked, err := f.ring.Revoke(admin, kid("k1"), now)
	if err != nil {
		t.Fatal(err)
	}
	if at, ok := revoked.RevokedAt(); !ok || !at.Equal(now) {
		t.Errorf("revoked at %v, %v", at, ok)
	}
	if got, want := f.states(now), "k1=revoked k2=signing "; got != want {
		t.Errorf("states = %q, want %q", got, want)
	}
	if _, ok := f.ring.Verifier(kid("k1"), now); ok {
		t.Error("a revoked key still verifies")
	}
	if len(f.ring.Published(now)) != 1 {
		t.Errorf("published = %v", f.ring.Published(now))
	}
	if !f.ring.NeedsKey(now) {
		t.Error("no new next key asked for")
	}
	f.fill(now)
	if got, want := f.states(now), "k1=revoked k2=signing k3=next "; got != want {
		t.Errorf("states = %q, want %q", got, want)
	}
}

// When the next key is revoked shortly before it would sign, the current key signs until a new
// next key has been published long enough.
func TestRevokeTheNextKeyJustBeforeItSigns(t *testing.T) {
	f := newRing(t)
	f.fill(t0)
	now := t0.Add(value.KeySigningPeriod - time.Hour)
	if _, err := f.ring.Revoke(admin, kid("k2"), now); err != nil {
		t.Fatal(err)
	}
	f.fill(now)
	k1, k3 := f.key("k1"), f.key("k3")
	if !k3.SigningFrom().Equal(now.Add(value.KeyPublishLead)) || !k1.SigningUntil().Equal(k3.SigningFrom()) {
		t.Errorf("k1 until %v, k3 from %v", k1.SigningUntil(), k3.SigningFrom())
	}
}

func TestRevokeRefusals(t *testing.T) {
	f := newRing(t)
	f.fill(t0)
	if _, err := f.ring.Revoke(admin, kid("nope"), t0); !errors.Is(err, ErrUnknownSigningKey) {
		t.Errorf("unknown: %v", err)
	}
	if _, err := f.ring.Revoke(admin, kid("k1"), t0); err != nil {
		t.Fatal(err)
	}
	if _, err := f.ring.Revoke(admin, kid("k1"), t0); !errors.Is(err, ErrKeyNotRevocable) {
		t.Errorf("twice: %v", err)
	}
	g := newRing(t)
	g.fill(t0)
	later := t0.Add(value.KeySigningPeriod + value.StandardAccessTokenKeys.VerifyWindow())
	if _, err := g.ring.Revoke(admin, kid("k1"), later); !errors.Is(err, ErrKeyNotRevocable) {
		t.Errorf("retired: %v", err)
	}
}

// The events name the administrator, the key and what took its place (the audit log reads them).
func TestRevokeAndRotateRecordEvents(t *testing.T) {
	f := newRing(t)
	f.fill(t0)
	f.ring.events = nil
	now := t0.Add(3 * day)
	if _, err := f.ring.Revoke(admin, kid("k1"), now); err != nil {
		t.Fatal(err)
	}
	f.fill(now) // k3 next
	if _, err := f.ring.Revoke(admin, kid("k3"), now); err != nil {
		t.Fatal(err)
	}
	f.fill(now) // k4 next
	if err := f.ring.Rotate(admin, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range f.ring.Events() {
		switch e := e.(type) {
		case SigningKeyRevoked:
			promoted := "-"
			if e.Promoted != nil {
				promoted = e.Promoted.ID().String() + "=" + e.Promoted.State(now).String()
			}
			got = append(got, fmt.Sprintf("revoked %s by %d (was %s, promoted %s)", e.Key.ID(), e.By.Int64(), e.Before, promoted))
		case SigningKeysRotated:
			got = append(got, fmt.Sprintf("rotated %s -> %s by %d", e.Previous.ID(), e.Signing.ID(), e.By.Int64()))
		case SigningKeyCreated:
			got = append(got, "created "+e.Key.ID().String())
		}
	}
	want := []string{
		"revoked k1 by 1 (was signing, promoted k2=signing)",
		"created k3",
		"revoked k3 by 1 (was next, promoted -)",
		"created k4",
		"rotated k2 -> k4 by 1",
	}
	if !slices.Equal(got, want) {
		t.Errorf("events:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestRotate(t *testing.T) {
	f := newRing(t)
	f.fill(t0)
	now := t0.Add(2 * day)
	if err := f.ring.Rotate(admin, now); err != nil {
		t.Fatal(err)
	}
	if got, want := f.states(now), "k1=verify_only k2=signing "; got != want {
		t.Errorf("states = %q, want %q", got, want)
	}
	if k1 := f.key("k1"); !k1.RetiresAt().Equal(now.Add(value.StandardAccessTokenKeys.VerifyWindow())) {
		t.Errorf("k1 retires at %v", k1.RetiresAt())
	}
	if err := f.ring.Rotate(admin, now); !errors.Is(err, ErrNoNextKey) {
		t.Errorf("without a next key: %v", err)
	}
}

// If only a next key is left, it signs at once instead of overlapping with a new key.
func TestOnlyANextKeyLeft(t *testing.T) {
	f := newRing(t)
	f.fill(t0)
	if _, err := f.ring.Revoke(admin, kid("k1"), t0); err != nil { // k2 signs now
		t.Fatal(err)
	}
	f.fill(t0)                                                     // k3 next
	if _, err := f.ring.Revoke(admin, kid("k2"), t0); err != nil { // k3 signs now
		t.Fatal(err)
	}
	now := t0.Add(time.Hour)
	f.fill(now)
	if got, want := f.states(now), "k1=revoked k2=revoked k3=signing k4=next "; got != want {
		t.Errorf("states = %q, want %q", got, want)
	}
}

func TestPrivateKeyIsKeptOnlyWhileNeeded(t *testing.T) {
	f := newRing(t)
	f.fill(t0)
	end := t0.Add(value.KeySigningPeriod)
	if !f.key("k1").NeedsPrivateKey(t0) || !f.key("k2").NeedsPrivateKey(t0) {
		t.Error("signing and next keys need their private key")
	}
	if f.key("k1").NeedsPrivateKey(end) {
		t.Error("a verify-only key keeps its private key")
	}
}

func TestRestoreKeyRingRefusesMixedKeys(t *testing.T) {
	k, err := RestoreSigningKey(kid("k1"), value.StandardAccessTokenKeys, testPublicKey(t), t0, t0, t0.Add(day), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreKeyRing(value.StandardAccessTokenKeys, []SigningKey{k, k}); !errors.Is(err, ErrInvalidKeyRing) {
		t.Errorf("duplicate: %v", err)
	}
	if _, err := RestoreKeyRing(value.KeyPurpose{}, []SigningKey{k}); !errors.Is(err, ErrInvalidKeyRing) {
		t.Errorf("no purpose: %v", err)
	}
	if _, err := RestoreSigningKey(kid("k1"), value.StandardAccessTokenKeys, testPublicKey(t), t0, t0.Add(-time.Second), t0, time.Time{}); !errors.Is(err, ErrInvalidSigningKey) {
		t.Errorf("signs before it is published: %v", err)
	}
}

func TestAddedKeysMakeEvents(t *testing.T) {
	f := newRing(t)
	if got := f.ring.Events(); len(got) != 0 {
		t.Errorf("restored ring has events: %+v", got)
	}
	f.fill(t0)
	events := f.ring.Events()
	if len(events) != 2 {
		t.Fatalf("events = %+v", events)
	}
	for i, name := range []string{"k1", "k2"} {
		if created, ok := events[i].(SigningKeyCreated); !ok || created.Key.ID().String() != name ||
			!created.Key.SigningFrom().Equal(f.key(name).SigningFrom()) {
			t.Errorf("event %d = %+v", i, events[i])
		}
	}
}
