package model

import (
	"errors"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

func TestIssuedAccessTokenGivesTheScopesOfOneAPI(t *testing.T) {
	expenses, _ := value.NewAPIID("api-1")
	stock, _ := value.NewAPIID("api-2")
	set := func(s string) value.ScopeSet {
		t.Helper()
		scopes, err := value.ParseScopeSet(s)
		if err != nil {
			t.Fatal(err)
		}
		return scopes
	}
	apis := func(ofExpenses, ofStock string) value.APIScopes {
		return value.NewAPIScopes(map[value.APIID]value.ScopeSet{expenses: set(ofExpenses), stock: set(ofStock)})
	}
	token := RestoreIssuedAccessToken(IssuedAccessTokenSnapshot{APIScopes: apis("items:read items:write", "items:read")})
	for name, c := range map[string]struct {
		api       value.APIID
		asked     string
		delegated value.APIScopes
		want      string
		err       error
	}{
		"every scope":                           {expenses, "", apis("items:read items:write", ""), "items:read items:write", nil},
		"asked":                                 {expenses, "items:read", apis("items:read items:write", ""), "items:read", nil},
		"one taken away since":                  {expenses, "", apis("items:write", ""), "items:write", nil},
		"asked for the one taken away":          {expenses, "items:read", apis("items:write", ""), "", value.ErrScopeNotGranted},
		"all taken away":                        {expenses, "", apis("", "items:read"), "", ErrAPINotGranted},
		"another API's scope":                   {stock, "items:write", apis("items:write", "items:read items:write"), "", value.ErrScopeNotGranted},
		"allowed to the app, not by the person": {stock, "", apis("", "items:write"), "", ErrAPINotGranted},
	} {
		got, err := token.ScopesFor(c.api, set(c.asked), c.delegated)
		if !errors.Is(err, c.err) || got.String() != c.want {
			t.Errorf("%s = %q, %v", name, got, err)
		}
	}
}

// A traded token leads back to the same sign-in, and is no way to the APIs of the app that signed in.
func TestTradedTokensKeepTheSignIn(t *testing.T) {
	refreshToken, err := value.NewRefreshTokenID("refresh-1")
	if err != nil {
		t.Fatal(err)
	}
	api, _ := value.NewAPIID("api-1")
	scopes, _ := value.ParseScopeSet("items:read")
	account, _ := value.NewAccountID(1)
	subject, _ := value.UserSubject(account)
	client, _ := value.NewClientID("app-1")
	audience, _ := value.NewResourceAudience("https://auth.example.com/apis/api-1")
	id, _ := value.NewTokenID("jti-2")
	lifetime, _ := value.NewAccessTokenLifetime(time.Minute)
	token, err := value.NewStandardAccessToken(value.StandardAccessTokenClaims{
		Subject: subject, Client: client, Audience: audience, Scopes: scopes, ID: id, IssuedAt: time.Unix(1_800_000_000, 0), Lifetime: lifetime,
	})
	if err != nil {
		t.Fatal(err)
	}
	issued := RestoreIssuedAccessToken(IssuedAccessTokenSnapshot{
		RefreshToken: refreshToken, APIScopes: value.NewAPIScopes(map[value.APIID]value.ScopeSet{api: scopes}),
	})

	traded, err := issued.Traded(token)
	if err != nil || traded.ID() != id || traded.RefreshToken() != refreshToken || !traded.APIScopes().IsEmpty() || !traded.ExpiresAt().Equal(token.ExpiresAt()) {
		t.Errorf("traded = %+v, %v", traded, err)
	}
	if _, err := issued.Traded(value.StandardAccessToken{}); err == nil {
		t.Error("traded for no token")
	}
}
