package model

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

func newSignIn(t *testing.T, now time.Time) *SignIn {
	t.Helper()
	account, _ := value.NewAccountID(7)
	id, _ := value.NewSignInID("abc")
	hash, _ := value.NewSignInKeyHash(strings.Repeat("0f", 32))
	s, err := NewSignIn(id, account, hash, value.PasswordSignIn, now)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSignInLifetime(t *testing.T) {
	t0 := time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)
	idle := 7 * 24 * time.Hour
	s := newSignIn(t, t0)
	if s.AuthTime() != t0 || s.LastUsedAt() != t0 || s.Method() != value.PasswordSignIn || s.IsEnded() {
		t.Fatalf("new = %+v", s)
	}

	// Each use keeps it for another idle period, up to 30 days after the password.
	for day := 6; day <= 29; day += 6 {
		at := t0.Add(time.Duration(day) * 24 * time.Hour)
		if err := s.Use(at, idle); err != nil {
			t.Fatalf("day %d: %v", day, err)
		}
		if s.LastUsedAt() != at || s.AuthTime() != t0 {
			t.Fatalf("day %d: %+v", day, s)
		}
	}
	if err := s.Use(t0.Add(MaxSignInLifetime), idle); !errors.Is(err, ErrSignInNotFound) {
		t.Errorf("at 30 days: %v", err)
	}

	unused := newSignIn(t, t0)
	if err := unused.Use(t0.Add(idle), idle); !errors.Is(err, ErrSignInNotFound) || unused.LastUsedAt() != t0 {
		t.Errorf("idle: %v, last used %v", err, unused.LastUsedAt())
	}
	if !unused.IsValid(t0.Add(idle-time.Second), idle) {
		t.Error("valid just before the idle limit")
	}

	ended := newSignIn(t, t0)
	ended.End()
	if err := ended.Use(t0.Add(time.Minute), idle); !errors.Is(err, ErrSignInNotFound) || !ended.IsEnded() {
		t.Errorf("ended: %v", err)
	}
}

func TestNewSignInRefusesMissingParts(t *testing.T) {
	account, _ := value.NewAccountID(7)
	id, _ := value.NewSignInID("abc")
	hash, _ := value.NewSignInKeyHash(strings.Repeat("0f", 32))
	now := time.Now()
	for name, err := range map[string]error{
		"id":      second(NewSignIn(value.SignInID{}, account, hash, value.PasswordSignIn, now)),
		"account": second(NewSignIn(id, value.AccountID{}, hash, value.PasswordSignIn, now)),
		"hash":    second(NewSignIn(id, account, value.SignInKeyHash{}, value.PasswordSignIn, now)),
		"method":  second(NewSignIn(id, account, hash, value.SignInMethod{}, now)),
	} {
		if err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func second(_ *SignIn, err error) error { return err }

func TestSignInAllowsTheTokensOfItsOwnGrants(t *testing.T) {
	now := time.Now()
	s := signInAt(t, now.Add(-time.Hour))
	grantOf := func(signIn string, account int64) value.AuthorizationGrant {
		t.Helper()
		client, _ := value.NewClientID("app-1")
		id, _ := value.NewSignInID(signIn)
		a, _ := value.NewAccountID(account)
		g, err := value.NewAuthorizationGrant(value.AuthorizationGrantValues{
			Client: client, Account: a, SignIn: id, AuthTime: s.AuthTime(), Method: value.PasswordSignIn,
		})
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	own := grantOf(s.ID().String(), s.Account().Int64())
	if !s.Allows(own, now, time.Hour*24) {
		t.Error("its own grant while valid")
	}
	if s.Allows(grantOf("other", s.Account().Int64()), now, time.Hour*24) || s.Allows(grantOf(s.ID().String(), 99), now, time.Hour*24) {
		t.Error("another sign-in's grant")
	}
	if s.Allows(own, now, time.Minute) {
		t.Error("after the idle limit")
	}
	s.End()
	if s.Allows(own, now, time.Hour*24) {
		t.Error("after it ended")
	}
}

// An offline grant outlives its sign-in, and its refresh does not keep the sign-in going.
func TestOfflineGrantsOutliveTheSignIn(t *testing.T) {
	now := time.Now()
	s := signInAt(t, now.Add(-time.Hour))
	client, _ := value.NewClientID("app-1")
	scopes, _ := value.ParseScopeSet("openid offline_access")
	offline, err := value.NewAuthorizationGrant(value.AuthorizationGrantValues{
		Client: client, Account: s.Account(), SignIn: s.ID(), Scopes: scopes, AuthTime: s.AuthTime(), Method: value.PasswordSignIn,
	})
	if err != nil {
		t.Fatal(err)
	}
	used := s.LastUsedAt()
	if err := s.Refresh(offline, now, 24*time.Hour); err != nil || !s.LastUsedAt().Equal(used) {
		t.Errorf("offline refresh: %v, last used %v", err, s.LastUsedAt())
	}
	s.End()
	if !s.Allows(offline, now, 24*time.Hour) || s.Refresh(offline, now.Add(60*24*time.Hour), time.Hour) != nil {
		t.Error("after the sign-in ended")
	}
	online, _ := value.NewAuthorizationGrant(value.AuthorizationGrantValues{
		Client: client, Account: s.Account(), SignIn: s.ID(), AuthTime: s.AuthTime(), Method: value.PasswordSignIn,
	})
	if err := s.Refresh(online, now, 24*time.Hour); !errors.Is(err, ErrSignInNotFound) {
		t.Errorf("online after the end: %v", err)
	}
}

// A revoked sign-in stops its offline grants too, whether the person had signed out before or not.
func TestRevokedSignInsAllowNothing(t *testing.T) {
	now := time.Now()
	valid := signInAt(t, now.Add(-time.Hour))
	client, _ := value.NewClientID("app-1")
	scopes, _ := value.ParseScopeSet("openid offline_access")
	offline, err := value.NewAuthorizationGrant(value.AuthorizationGrantValues{
		Client: client, Account: valid.Account(), SignIn: valid.ID(), Scopes: scopes, AuthTime: valid.AuthTime(), Method: value.PasswordSignIn,
	})
	if err != nil {
		t.Fatal(err)
	}
	revoked := RestoreSignIn(SignInSnapshot{
		ID: valid.ID(), Account: valid.Account(), KeyHash: valid.KeyHash(), Method: valid.Method(),
		SignedInAt: valid.AuthTime(), LastUsedAt: valid.LastUsedAt(), Ended: true, Revoked: true,
	})
	if revoked.Allows(offline, now, 24*time.Hour) {
		t.Error("Allows its offline grant")
	}
	if err := revoked.Refresh(offline, now, 24*time.Hour); !errors.Is(err, ErrSignInNotFound) {
		t.Errorf("Refresh: %v", err)
	}
	if err := revoked.Use(now, 24*time.Hour); !errors.Is(err, ErrSignInNotFound) {
		t.Errorf("Use: %v", err)
	}
}
