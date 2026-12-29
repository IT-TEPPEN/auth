package model

import (
	"errors"
	"testing"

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
