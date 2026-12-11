//go:build integration

package app_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
	"github.com/IT-TEPPEN/auth/internal/session/infra"
)

func (f *signingKeysFixture) jwks(t *testing.T) []string {
	t.Helper()
	u := app.NewGetStandardJWKSUsecase(app.GetStandardJWKSDeps{
		SigningKeyRepository: infra.NewSigningKeyRepository(f.db),
		Now:                  func() time.Time { return f.now },
	})
	out, err := u.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if out.Keys == nil {
		t.Error("Keys is nil")
	}
	ring, err := infra.NewSigningKeyRepository(f.db).LoadKeyRing(context.Background(), domain.StandardAccessTokenKeys)
	if err != nil {
		t.Fatal(err)
	}
	kids := []string{}
	for _, k := range out.Keys {
		kids = append(kids, k.ID.String())
		stored, ok := ring.Verifier(k.ID, f.now)
		if !ok || !stored.PublicKey().RSA().Equal(k.PublicKey.RSA()) {
			t.Errorf("%s: not the stored public key", k.ID)
		}
	}
	return kids
}

// The JWKS follows the keys' schedule: next, signing and verify-only keys are in it; retired and
// revoked keys are not.
func TestGetStandardJWKSFollowsTheSchedule(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	if got := f.jwks(t); len(got) != 0 {
		t.Errorf("before the first key: %v", got)
	}

	ring, err := keep(ctx, f.keys)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := ring.Signing(f.now)
	b, _ := ring.Next(f.now)
	if got, want := f.jwks(t), []string{a.ID().String(), b.ID().String()}; !slices.Equal(got, want) {
		t.Errorf("signing and next: %v, want %v", got, want)
	}

	// b starts signing: a only verifies, and a new next key c is made.
	f.now = f.now.Add(domain.KeySigningPeriod)
	if ring, err = keep(ctx, f.keys); err != nil {
		t.Fatal(err)
	}
	c, _ := ring.Next(f.now)
	if got, want := f.jwks(t), []string{a.ID().String(), b.ID().String(), c.ID().String()}; !slices.Equal(got, want) {
		t.Errorf("with a verify-only key: %v, want %v", got, want)
	}

	// a retires once the tokens it signed have expired.
	f.now = f.now.Add(domain.StandardAccessTokenKeys.VerifyWindow())
	if got, want := f.jwks(t), []string{b.ID().String(), c.ID().String()}; !slices.Equal(got, want) {
		t.Errorf("after a retired: %v, want %v", got, want)
	}

	// A revoked key leaves at once, without waiting for any reload.
	repository := infra.NewSigningKeyRepository(f.db)
	if ring, err = repository.LoadKeyRing(ctx, domain.StandardAccessTokenKeys); err != nil {
		t.Fatal(err)
	}
	if _, err := ring.Revoke(c.ID(), f.now); err != nil {
		t.Fatal(err)
	}
	if err := repository.SaveKeyRing(ctx, ring); err != nil {
		t.Fatal(err)
	}
	if got, want := f.jwks(t), []string{b.ID().String()}; !slices.Equal(got, want) {
		t.Errorf("after c revoked: %v, want %v", got, want)
	}
}

// Keys that cannot be read are an error, not an empty JWKS: an empty one would make other
// applications refuse every token until their cache expires.
func TestGetStandardJWKSWithoutTheDatabase(t *testing.T) {
	f := newSigningKeys(t)
	if _, err := keep(context.Background(), f.keys); err != nil {
		t.Fatal(err)
	}
	u := app.NewGetStandardJWKSUsecase(app.GetStandardJWKSDeps{SigningKeyRepository: infra.NewSigningKeyRepository(f.db)})
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if out, err := u.Run(canceled); err == nil {
		t.Errorf("no error: %d keys", len(out.Keys))
	}
}
