package model

import (
	"errors"
	"slices"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

func TestTokenGrantReceiver(t *testing.T) {
	admin := mustAccount(t, 1)
	gitlab, database := value.RestoreAuthorizationDetailsType("gitlab_mcp"), value.RestoreAuthorizationDetailsType("database_mcp")
	api := RestoreAPI(APISnapshot{ID: value.RestoreAPIID("api-gitlab01"), App: value.RestoreAppID("app-gitlab01"), Version: 3, UpdatedAt: t0})

	if err := api.WithdrawTokenGrantReceiver(admin, t1); err != nil || len(api.Events()) != 0 || api.TokenGrantReceiver() != nil {
		t.Fatalf("withdraw before the approval: %v %+v", err, api.Events())
	}
	for _, types := range [][]value.AuthorizationDetailsType{{gitlab}, {gitlab}, {gitlab, database}} { // the second changes nothing
		if err := api.ApproveTokenGrantReceiver(types, admin, t1); err != nil {
			t.Fatal(err)
		}
		if got := api.TokenGrantReceiver(); got == nil || !slices.Equal(got.Types, types) || got.ApprovedBy != admin || got.ApprovedAt != t1 {
			t.Errorf("receiver = %+v", got)
		}
	}
	if len(api.Events()) != 2 || api.Version() != 3 || api.UpdatedAt() != t1 {
		t.Errorf("events = %+v, version = %d", api.Events(), api.Version())
	}
	if err := api.WithdrawTokenGrantReceiver(admin, t1); err != nil || api.TokenGrantReceiver() != nil || len(api.Events()) != 3 {
		t.Errorf("withdraw: %v %+v", err, api.Events())
	}
}

func TestTokenGrantReceiverRefuses(t *testing.T) {
	admin, types := mustAccount(t, 1), []value.AuthorizationDetailsType{value.RestoreAuthorizationDetailsType("gitlab_mcp")}
	other := RestoreAPI(APISnapshot{ID: value.RestoreAPIID("api-gitlab01"), App: value.RestoreAppID("app-gitlab01")})
	for name, tc := range map[string]struct {
		err, want error
	}{
		"the auth app's own API": {authAppAPI().ApproveTokenGrantReceiver(types, admin, t1), ErrSelfAPIImmutable},
		"no type":                {other.ApproveTokenGrantReceiver(nil, admin, t1), ErrNoAuthorizationDetailsType},
		"no actor":               {other.ApproveTokenGrantReceiver(types, value.AccountID{}, t1), value.ErrInvalidAccountID},
		"no actor to withdraw":   {other.WithdrawTokenGrantReceiver(value.AccountID{}, t1), value.ErrInvalidAccountID},
	} {
		if !errors.Is(tc.err, tc.want) {
			t.Errorf("%s: %v", name, tc.err)
		}
	}
	if other.TokenGrantReceiver() != nil {
		t.Error("a refused approval approved the API")
	}
}
