package model

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

func refreshHash(t *testing.T, c string) value.RefreshTokenHash {
	t.Helper()
	h, err := value.NewRefreshTokenHash(strings.Repeat(c, 64))
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestRefreshTokenIsReplacedAtEachUse(t *testing.T) {
	now := time.Now()
	client, _ := value.NewClientID("app-1")
	other, _ := value.NewClientID("app-2")
	account, _ := value.NewAccountID(7)
	signIn, _ := value.NewSignInID("s1")
	nonce, _ := value.NewNonce("n-1")
	scopes, _ := value.ParseScopeSet("openid profile")
	grant, err := value.NewAuthorizationGrant(value.AuthorizationGrantValues{
		Client: client, Account: account, SignIn: signIn, Scopes: scopes, Nonce: nonce, AuthTime: now, Method: value.PasswordSignIn,
	})
	if err != nil {
		t.Fatal(err)
	}
	id, _ := value.NewRefreshTokenID("rt-1")
	request, _ := value.NewAuthorizationRequestID("r1")
	t1, t2, t3, t4 := refreshHash(t, "1"), refreshHash(t, "2"), refreshHash(t, "3"), refreshHash(t, "4")
	token, err := NewRefreshToken(id, grant, request, t1, now)
	if err != nil {
		t.Fatal(err)
	}
	if token.Grant().Nonce().String() != "" {
		t.Error("the nonce stays with the sign-in that asked for it")
	}

	if _, err := token.Rotate(other, t1, t2, now); !errors.Is(err, ErrRefreshTokenInvalid) {
		t.Errorf("another app: %v", err)
	}
	got, err := token.Rotate(client, t1, t2, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Client() != client || got.Scopes() != scopes {
		t.Errorf("grant = %+v", got)
	}
	// Another request with t1, at nearly the same time.
	if _, err := token.Rotate(client, t1, t3, now.Add(RefreshTokenGrace-time.Second)); err != nil {
		t.Errorf("within the grace: %v", err)
	}
	if token.Current() != t3 || token.Previous() != t2 {
		t.Errorf("current %v previous %v", token.Current(), token.Previous())
	}
	later := now.Add(time.Hour)
	if _, err := token.Rotate(client, t2, t4, later); !errors.Is(err, ErrRefreshTokenReused) {
		t.Errorf("after the grace: %v", err)
	}
	if _, err := token.Rotate(client, t1, t4, later); !errors.Is(err, ErrRefreshTokenReused) {
		t.Errorf("an older one: %v", err)
	}
	if token.Current() != t3 {
		t.Error("a reused token changed the grant")
	}
}

func TestStoppedRefreshTokenIsRefused(t *testing.T) {
	client, _ := value.NewClientID("app-1")
	token := RestoreRefreshToken(RefreshTokenSnapshot{
		Grant: grantFor(t, client), Current: refreshHash(t, "1"), StoppedAt: time.Now(),
	})
	if _, err := token.Rotate(client, refreshHash(t, "1"), refreshHash(t, "2"), time.Now()); !errors.Is(err, ErrRefreshTokenInvalid) {
		t.Errorf("stopped: %v", err)
	}
}

func grantFor(t *testing.T, client value.ClientID) value.AuthorizationGrant {
	t.Helper()
	account, _ := value.NewAccountID(7)
	signIn, _ := value.NewSignInID("s1")
	g, err := value.NewAuthorizationGrant(value.AuthorizationGrantValues{
		Client: client, Account: account, SignIn: signIn, AuthTime: time.Now(), Method: value.PasswordSignIn,
	})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestOfflineRefreshTokenEndsWhenUnused(t *testing.T) {
	now := time.Now()
	client, _ := value.NewClientID("app-1")
	account, _ := value.NewAccountID(7)
	signIn, _ := value.NewSignInID("s1")
	scopes, _ := value.ParseScopeSet("openid offline_access")
	grant, _ := value.NewAuthorizationGrant(value.AuthorizationGrantValues{
		Client: client, Account: account, SignIn: signIn, Scopes: scopes, AuthTime: now, Method: value.PasswordSignIn,
	})
	id, _ := value.NewRefreshTokenID("rt-1")
	request, _ := value.NewAuthorizationRequestID("r1")
	token, err := NewRefreshToken(id, grant, request, refreshHash(t, "1"), now)
	if err != nil {
		t.Fatal(err)
	}
	used := now.Add(OfflineRefreshTokenIdle - time.Second)
	if _, err := token.Rotate(client, refreshHash(t, "1"), refreshHash(t, "2"), used); err != nil {
		t.Fatalf("used within 90 days: %v", err)
	}
	if _, err := token.Rotate(client, refreshHash(t, "2"), refreshHash(t, "3"), used.Add(OfflineRefreshTokenIdle)); !errors.Is(err, ErrRefreshTokenInvalid) {
		t.Errorf("unused for 90 days: %v", err)
	}
}
