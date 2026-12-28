package model

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/client/domain/internal/value"
)

var (
	t0 = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	t1 = t0.Add(time.Hour)
)

func issuerURL(t *testing.T, s string) value.IssuerURL {
	t.Helper()
	u, err := value.NewIssuerURL(s, value.HTTPSOnly)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestNewAPI(t *testing.T) {
	values, err := apiValuesOf(apiSpec{Name: "注文", Scopes: []scopeSpec{{Name: "orders:read"}}})
	if err != nil {
		t.Fatal(err)
	}
	id, app, by := value.RestoreAPIID("api-orders01"), value.RestoreAppID("app-orders01"), mustAccount(t, 7)
	api, err := NewAPI(id, app, values, by, t0)
	if err != nil {
		t.Fatal(err)
	}
	if api.ID() != id || api.App() != app || api.IsSelf() || api.Identifier(issuerURL(t, "https://auth.example")).String() != "https://auth.example/apis/api-orders01" || api.Name().String() != "注文" ||
		api.Version() != 1 || api.CreatedAt() != t0 || api.UpdatedAt() != t0 || len(api.Scopes()) != 1 {
		t.Errorf("api = %+v", api)
	}
	registered, ok := api.Events()[0].(APIRegistered)
	if len(api.Events()) != 1 || !ok || registered.By != by || registered.API != id || registered.App != app ||
		!slices.Equal(registered.Scopes, values.Scopes) {
		t.Errorf("events = %+v", api.Events())
	}

	for name, tc := range map[string]struct {
		id   value.APIID
		app  value.AppID
		by   value.AccountID
		want error
	}{
		"no id":    {value.APIID{}, app, by, value.ErrInvalidAPIID},
		"self id":  {value.SelfAPIID, app, by, ErrDuplicateAPIID},
		"no app":   {id, value.AppID{}, by, value.ErrInvalidAppID},
		"no actor": {id, app, value.AccountID{}, value.ErrInvalidAccountID},
	} {
		if _, err := NewAPI(tc.id, tc.app, values, tc.by, t0); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func mustAccount(t *testing.T, v int64) value.AccountID {
	t.Helper()
	id, err := value.NewAccountID(v)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// authAppAPI is the auth app's API of people, organizations and sites.
func authAppAPI() *API {
	api, err := NewSelfAPI(value.SelfAPIID, t0)
	if err != nil {
		panic(err)
	}
	return api
}

// The secrets service's API is also the auth app's own; tokens name it by its own identifier.
func TestTheSecretsServiceHasItsOwnAPI(t *testing.T) {
	api, err := NewSelfAPI(value.SecretsAPIID, t0)
	if err != nil || !api.IsSelf() || !api.App().IsZero() ||
		api.Identifier(issuerURL(t, "https://auth.example")).String() != "https://auth.example/apis/api-secrets" {
		t.Fatalf("api = %+v, %v", api, err)
	}
	scope, ok := api.Scope(value.RestoreScopeName("secrets:read"))
	if len(api.Scopes()) != 1 || !ok || scope.GrantPolicy() != value.OnRequestByApprovedApp {
		t.Errorf("scopes = %+v", api.Scopes())
	}
	if _, err := NewSelfAPI(value.RestoreAPIID("api-other001"), t0); err != ErrNotSelfAPI {
		t.Errorf("an API of an app: %v", err)
	}
}

func TestNewSelfAPI(t *testing.T) {
	api := authAppAPI()
	if !api.IsSelf() || api.ID() != value.SelfAPIID || api.Version() != 1 || api.CreatedAt() != t0 || api.UpdatedAt() != t0 ||
		api.Identifier(issuerURL(t, "https://auth.example")).String() != "https://auth.example/api" {
		t.Errorf("api = %+v", api)
	}
	if got := value.ScopeNames(api.Scopes()); !slices.Equal(got, []string{"users:read", "organizations:read", "sites:read", "own-organization:read"}) {
		t.Errorf("scopes = %v", got)
	}
	events := api.Events()
	created, ok := events[0].(SelfAPICreated)
	if len(events) != 1 || !ok || created.API != value.SelfAPIID || len(created.Scopes) != 4 {
		t.Errorf("events = %+v", events)
	}
}

func restoredSelf(t *testing.T, s APISnapshot) *API {
	t.Helper()
	api := authAppAPI()
	snapshot := APISnapshot{
		ID: api.ID(), Name: api.Name(), Description: api.Description(),
		Scopes: api.Scopes(), Version: 3, CreatedAt: t0, UpdatedAt: t0,
	}
	if s.Scopes != nil {
		snapshot.Scopes = s.Scopes
	}
	if s.ID != (value.APIID{}) {
		snapshot.ID = s.ID
	}
	return RestoreAPI(snapshot)
}

func TestKeepSelfLeavesAnUnchangedAPI(t *testing.T) {
	api := restoredSelf(t, APISnapshot{})
	if err := api.KeepSelf(t1); err != nil {
		t.Fatal(err)
	}
	if len(api.Events()) != 0 || api.Version() != 3 || api.UpdatedAt() != t0 {
		t.Errorf("events = %v, version = %d, updated = %v", api.Events(), api.Version(), api.UpdatedAt())
	}
}

func TestKeepSelfFollowsTheCode(t *testing.T) {
	old := []value.Scope{value.NewScope(value.RestoreScopeName("users:read"), value.RestoreDescription("古い説明"), value.AfterApproval)}
	api := restoredSelf(t, APISnapshot{Scopes: old})
	if err := api.KeepSelf(t1); err != nil {
		t.Fatal(err)
	}
	if got := value.ScopeNames(api.Scopes()); !slices.Equal(got, []string{"users:read", "organizations:read", "sites:read", "own-organization:read"}) || api.Version() != 4 {
		t.Errorf("scopes = %v, version = %d", got, api.Version())
	}
	changed, ok := api.Events()[0].(SelfAPIChanged)
	if !ok || !slices.Equal(changed.ScopesBefore, old) || len(changed.ScopesAfter) != 4 {
		t.Errorf("events = %+v", api.Events())
	}

	// A description alone is also kept.
	described := []value.Scope{value.NewScope(value.RestoreScopeName("users:read"), value.RestoreDescription("古い説明"), value.AfterApproval)}
	described = append(described, api.Scopes()[1:]...)
	api = restoredSelf(t, APISnapshot{Scopes: described})
	if err := api.KeepSelf(t1); err != nil || len(api.Events()) != 1 {
		t.Errorf("err = %v, events = %v", err, api.Events())
	}
}

func TestKeepSelfRefusals(t *testing.T) {
	other := restoredSelf(t, APISnapshot{ID: value.RestoreAPIID("api-other001")})
	if err := other.KeepSelf(t1); !errors.Is(err, ErrNotSelfAPI) {
		t.Errorf("other API: %v", err)
	}
}

func registered(t *testing.T) *API {
	t.Helper()
	values, err := apiValuesOf(apiSpec{
		Name: "注文", Description: "説明",
		Scopes: []scopeSpec{{Name: "orders:read"}, {Name: "orders:write"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewAPI(value.RestoreAPIID("api-orders01"), value.RestoreAppID("app-orders01"), values, mustAccount(t, 7), t0)
	if err != nil {
		t.Fatal(err)
	}
	return RestoreAPI(APISnapshot{
		ID: api.ID(), App: api.App(), Name: api.Name(), Description: api.Description(),
		Scopes: api.Scopes(), Version: api.Version(), CreatedAt: t0, UpdatedAt: t0,
	})
}

func changeOf(t *testing.T, in apiChangeSpec) value.APIChange {
	t.Helper()
	change, err := apiChangeOf(in)
	if err != nil {
		t.Fatal(err)
	}
	return change
}

func TestChange(t *testing.T) {
	api := registered(t)
	by := mustAccount(t, 9)
	name, identifier := "受注", "https://auth.example/apis/api-orders01"
	scopes := []scopeSpec{{Name: "orders:read", Description: "読む"}, {Name: "orders:cancel"}}
	if err := api.Change(by, 1, &identifier, issuerURL(t, "https://auth.example"), changeOf(t, apiChangeSpec{Name: &name, Scopes: &scopes}), t1); err != nil {
		t.Fatal(err)
	}
	if api.Name().String() != "受注" || api.Description().String() != "説明" || api.Version() != 2 || api.UpdatedAt() != t1 ||
		!slices.Equal(value.ScopeNames(api.Scopes()), []string{"orders:read", "orders:cancel"}) || api.Scopes()[0].Description().String() != "読む" {
		t.Errorf("api = %+v", api)
	}
	changed, ok := api.Events()[0].(APIChanged)
	if len(api.Events()) != 1 || !ok || changed.By != by || changed.API != api.ID() ||
		changed.NameBefore.String() != "注文" || changed.NameAfter.String() != "受注" ||
		changed.DescriptionBefore != changed.DescriptionAfter ||
		!slices.Equal(value.ScopeNames(changed.ScopesBefore), []string{"orders:read", "orders:write"}) ||
		!slices.Equal(changed.ScopesAfter, api.Scopes()) {
		t.Errorf("events = %+v", api.Events())
	}
}

func TestChangeWithoutAChange(t *testing.T) {
	api := registered(t)
	same := "注文"
	if err := api.Change(mustAccount(t, 9), 1, nil, issuerURL(t, "https://auth.example"), changeOf(t, apiChangeSpec{Name: &same}), t1); err != nil {
		t.Fatal(err)
	}
	if len(api.Events()) != 0 || api.Version() != 1 || api.UpdatedAt() != t0 {
		t.Errorf("events = %v, version = %d", api.Events(), api.Version())
	}
}

func TestChangeRefusals(t *testing.T) {
	// What another ISSUER_URL would build: the identifier follows the deployment, not what was sent.
	other := "https://other.example/apis/api-orders01"
	name := "a"
	change := apiChangeSpec{Name: &name}
	self := restoredSelf(t, APISnapshot{})
	for label, tc := range map[string]struct {
		api        *API
		by         value.AccountID
		version    int64
		identifier *string
		want       error
	}{
		"self":       {self, mustAccount(t, 9), self.Version(), nil, ErrSelfAPIImmutable},
		"old":        {registered(t), mustAccount(t, 9), 0, nil, ErrVersionConflict},
		"newer":      {registered(t), mustAccount(t, 9), 2, nil, ErrVersionConflict},
		"identifier": {registered(t), mustAccount(t, 9), 1, &other, ErrIdentifierImmutable},
		"no actor":   {registered(t), value.AccountID{}, 1, nil, value.ErrInvalidAccountID},
	} {
		if err := tc.api.Change(tc.by, tc.version, tc.identifier, issuerURL(t, "https://auth.example"), changeOf(t, change), t1); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", label, err)
		}
		if len(tc.api.Events()) != 0 {
			t.Errorf("%s: events = %v", label, tc.api.Events())
		}
	}
}

// The API's own name and description are kept too, not only its scopes.
func TestKeepSelfFollowsTheNameAndDescription(t *testing.T) {
	self := authAppAPI()
	for label, snapshot := range map[string]APISnapshot{
		"name":        {Name: value.RestoreAPIName("古い名前"), Description: self.Description()},
		"description": {Name: self.Name(), Description: value.RestoreDescription("古い説明")},
	} {
		snapshot.ID, snapshot.Scopes, snapshot.Version, snapshot.CreatedAt, snapshot.UpdatedAt = self.ID(), self.Scopes(), 3, t0, t0
		api := RestoreAPI(snapshot)
		if err := api.KeepSelf(t1); err != nil {
			t.Fatal(err)
		}
		if api.Name() != self.Name() || api.Description() != self.Description() || api.Version() != 4 || len(api.Events()) != 1 {
			t.Errorf("%s: api = %+v, events = %v", label, api, api.Events())
		}
	}
}
