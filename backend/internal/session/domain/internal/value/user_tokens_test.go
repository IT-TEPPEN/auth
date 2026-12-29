package value

import (
	"errors"
	"testing"
	"time"
)

func TestUserTokensComeFromOneGrant(t *testing.T) {
	client, _ := NewClientID("app-1")
	account, _ := NewAccountID(7)
	other, _ := NewAccountID(8)
	signIn, _ := NewSignInID("s1")
	scopes, _ := ParseScopeSet("openid email")
	grant, err := NewAuthorizationGrant(AuthorizationGrantValues{
		Client: client, Account: account, SignIn: signIn, Scopes: scopes, AuthTime: time.Unix(1000, 0), Method: PasswordSignIn,
	})
	if err != nil {
		t.Fatal(err)
	}
	audience, _ := NewResourceAudience("https://auth.example/api")
	lifetime, _ := NewAccessTokenLifetime(5 * time.Minute)
	settings := UserTokenSettings{Audience: audience, Lifetime: lifetime}
	id, _ := NewTokenID("jti-1")
	now := time.Unix(2000, 0)

	tokens, err := NewUserTokens(grant, Subject{AccountID: account}, settings, id, now)
	if err != nil {
		t.Fatal(err)
	}
	access, idToken := tokens.Access(), tokens.IDToken()
	if access.Subject().String() != "7" || access.Client() != client || access.Audience() != audience || access.Scopes() != scopes ||
		idToken.Client() != client || !idToken.ExpiresAt().Equal(access.ExpiresAt()) {
		t.Errorf("tokens = %+v %+v", access, idToken)
	}

	if _, err := NewUserTokens(grant, Subject{AccountID: account, Deactivated: true}, settings, id, now); !errors.Is(err, ErrAccountDeactivated) {
		t.Errorf("deactivated: %v", err)
	}
	if _, err := NewUserTokens(grant, Subject{AccountID: other}, settings, id, now); !errors.Is(err, ErrInvalidIDToken) {
		t.Errorf("someone else: %v", err)
	}
	if _, err := NewUserTokens(AuthorizationGrant{}, Subject{AccountID: account}, settings, id, now); !errors.Is(err, ErrInvalidAuthorizationGrant) {
		t.Errorf("no grant: %v", err)
	}
}

func TestRefreshNarrowsTheScopes(t *testing.T) {
	client, _ := NewClientID("app-1")
	account, _ := NewAccountID(7)
	signIn, _ := NewSignInID("s1")
	scopes, _ := ParseScopeSet("openid email profile")
	grant, _ := NewAuthorizationGrant(AuthorizationGrantValues{
		Client: client, Account: account, SignIn: signIn, Scopes: scopes, AuthTime: time.Unix(1000, 0), Method: PasswordSignIn,
	})
	narrow, _ := ParseScopeSet("openid email")
	if got, err := grant.Narrowed(narrow); err != nil || got.Scopes() != narrow {
		t.Errorf("narrower: %v %v", got.Scopes(), err)
	}
	if got, err := grant.Narrowed(ScopeSet{}); err != nil || got.Scopes() != scopes {
		t.Errorf("none: %v %v", got.Scopes(), err)
	}
	wider, _ := ParseScopeSet("openid offline_access")
	if _, err := grant.Narrowed(wider); !errors.Is(err, ErrScopeNotGranted) {
		t.Errorf("wider: %v", err)
	}
}

// An app that refreshes with the scope of its request names other APIs' scopes too.
func TestGrantNarrowsTheScopesOfEveryAPI(t *testing.T) {
	account, _ := NewAccountID(7)
	client, _ := NewClientID("app-1")
	signIn, _ := NewSignInID("s1")
	own, _ := ParseScopeSet("openid sites:read")
	items, _ := ParseScopeSet("items:read items:write")
	expenses, _ := NewAPIID("api-expenses")
	grant, err := NewAuthorizationGrant(AuthorizationGrantValues{
		Client: client, Account: account, SignIn: signIn, Scopes: own, AuthTime: time.Unix(1000, 0), Method: PasswordSignIn,
		APIScopes: NewAPIScopes(map[APIID]ScopeSet{expenses: items}),
	})
	if err != nil {
		t.Fatal(err)
	}
	narrow, _ := ParseScopeSet("openid items:read")
	got, err := grant.Narrowed(narrow)
	if err != nil || got.Scopes().String() != "openid" || got.APIScopes().Of(expenses).String() != "items:read" {
		t.Errorf("narrowed = %v %v, %v", got.Scopes(), got.APIScopes(), err)
	}
	wider, _ := ParseScopeSet("openid items:delete")
	if _, err := grant.Narrowed(wider); !errors.Is(err, ErrScopeNotGranted) {
		t.Errorf("wider: %v", err)
	}
}
