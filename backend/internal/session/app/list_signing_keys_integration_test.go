//go:build integration

package app_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
	"github.com/IT-TEPPEN/auth/internal/session/app"
	"github.com/IT-TEPPEN/auth/internal/session/domain"
	"github.com/IT-TEPPEN/auth/internal/session/infra"
)

func (f *signingKeysFixture) list() *app.ListSigningKeysUsecase {
	return app.NewListSigningKeysUsecase(app.ListSigningKeysDeps{
		SigningKeyRepository: infra.NewSigningKeyRepository(f.db),
		Now:                  func() time.Time { return f.now },
	})
}

// listed returns "kid:state" for every key, as an administrator sees them now.
func (f *signingKeysFixture) listed(t *testing.T) []string {
	t.Helper()
	out, err := f.list().Run(context.Background(), app.ListSigningKeysInput{Actor: principaltest.User(1, true)})
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, k := range out.Keys {
		got = append(got, k.Key.ID().String()+":"+k.State.String())
	}
	return got
}

// Every key is listed, retired and revoked ones too, with its state at the time of the listing.
func TestListSigningKeysShowsEveryState(t *testing.T) {
	ctx := context.Background()
	f := newSigningKeys(t)
	if got := f.listed(t); len(got) != 0 {
		t.Errorf("before the first key: %v", got)
	}

	ring, err := keep(ctx, f.keys)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := ring.Signing(f.now)
	b, _ := ring.Next(f.now)
	id := func(k domain.SigningKey) string { return k.ID().String() }
	if got, want := f.listed(t), []string{id(a) + ":signing", id(b) + ":next"}; !slices.Equal(got, want) {
		t.Errorf("first keys: %v, want %v", got, want)
	}

	f.now = f.now.Add(domain.KeySigningPeriod)
	if ring, err = keep(ctx, f.keys); err != nil {
		t.Fatal(err)
	}
	c, _ := ring.Next(f.now)
	if got, want := f.listed(t), []string{id(a) + ":verify_only", id(b) + ":signing", id(c) + ":next"}; !slices.Equal(got, want) {
		t.Errorf("after the rotation: %v, want %v", got, want)
	}

	f.now = f.now.Add(domain.StandardAccessTokenKeys.VerifyWindow())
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
	if got, want := f.listed(t), []string{id(a) + ":retired", id(b) + ":signing", id(c) + ":revoked"}; !slices.Equal(got, want) {
		t.Errorf("retired and revoked: %v, want %v", got, want)
	}
}

// Only administrators see the keys; a refusal names its action for the audit log.
func TestListSigningKeysIsForAdministrators(t *testing.T) {
	f := newSigningKeys(t)
	if _, err := keep(context.Background(), f.keys); err != nil {
		t.Fatal(err)
	}
	out, err := f.list().Run(context.Background(), app.ListSigningKeysInput{Actor: principaltest.User(2, false)})
	var denial *audit.Denial
	if !errors.Is(err, app.ErrNotAllowedListSigningKeys) || !errors.As(err, &denial) || denial.Action != "signing_keys:list" {
		t.Errorf("err = %v", err)
	}
	if len(out.Keys) != 0 {
		t.Errorf("keys shown to a user: %d", len(out.Keys))
	}
}

func TestListSigningKeysWithoutTheDatabase(t *testing.T) {
	f := newSigningKeys(t)
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := f.list().Run(canceled, app.ListSigningKeysInput{Actor: principaltest.User(1, true)}); err == nil {
		t.Error("no error")
	}
}
