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

func identifier(t *testing.T, s string) value.Identifier {
	t.Helper()
	i, err := value.NewIdentifier(s, value.HTTPSOnly)
	if err != nil {
		t.Fatal(err)
	}
	return i
}

func TestNewAPI(t *testing.T) {
	values, err := value.ValidateAPI(value.APIInput{Name: "注文", Scopes: []value.ScopeInput{{Name: "orders:read"}}})
	if err != nil {
		t.Fatal(err)
	}
	id, app, ident, by := value.RestoreAPIID("api-orders01"), value.RestoreAppID("app-orders01"), identifier(t, "https://auth.example/apis/api-orders01"), mustAccount(t, 7)
	api, err := NewAPI(id, app, ident, values, by, t0)
	if err != nil {
		t.Fatal(err)
	}
	if api.ID() != id || api.App() != app || api.IsSelf() || api.Identifier() != ident || api.Name().String() != "注文" ||
		api.Version() != 1 || api.CreatedAt() != t0 || api.UpdatedAt() != t0 || len(api.Scopes()) != 1 {
		t.Errorf("api = %+v", api)
	}
	registered, ok := api.Events()[0].(APIRegistered)
	if len(api.Events()) != 1 || !ok || registered.By != by || registered.API != id || registered.App != app || registered.Identifier != ident ||
		!slices.Equal(registered.Scopes, values.Scopes) {
		t.Errorf("events = %+v", api.Events())
	}

	for name, tc := range map[string]struct {
		id    value.APIID
		app   value.AppID
		ident value.Identifier
		by    value.AccountID
		want  error
	}{
		"no id":         {value.APIID{}, app, ident, by, value.ErrInvalidAPIID},
		"self id":       {value.SelfAPIID, app, ident, by, ErrDuplicateAPIID},
		"no app":        {id, value.AppID{}, ident, by, value.ErrInvalidAppID},
		"no identifier": {id, app, value.Identifier{}, by, ErrMissingIdentifier},
		"no actor":      {id, app, ident, value.AccountID{}, value.ErrInvalidAccountID},
	} {
		if _, err := NewAPI(tc.id, tc.app, tc.ident, values, tc.by, t0); !errors.Is(err, tc.want) {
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

func TestNewSelfAPI(t *testing.T) {
	api, err := NewSelfAPI(identifier(t, "https://auth.example/api"), t0)
	if err != nil {
		t.Fatal(err)
	}
	if !api.IsSelf() || api.ID() != value.SelfAPIID || api.Version() != 1 || api.CreatedAt() != t0 || api.UpdatedAt() != t0 {
		t.Errorf("api = %+v", api)
	}
	if got := value.ScopeNames(api.Scopes()); !slices.Equal(got, []string{"users:read", "organizations:read", "sites:read"}) {
		t.Errorf("scopes = %v", got)
	}
	events := api.Events()
	created, ok := events[0].(SelfAPICreated)
	if len(events) != 1 || !ok || created.API != value.SelfAPIID || created.Identifier.String() != "https://auth.example/api" ||
		len(created.Scopes) != 3 {
		t.Errorf("events = %+v", events)
	}
	if _, err := NewSelfAPI(value.Identifier{}, t0); !errors.Is(err, ErrMissingIdentifier) {
		t.Errorf("zero identifier: %v", err)
	}
}

func restoredSelf(t *testing.T, s APISnapshot) *API {
	t.Helper()
	api, err := NewSelfAPI(identifier(t, "https://auth.example/api"), t0)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := APISnapshot{
		ID: api.ID(), Identifier: api.Identifier(), Name: api.Name(), Description: api.Description(),
		Scopes: api.Scopes(), Version: 3, CreatedAt: t0, UpdatedAt: t0,
	}
	if s.Identifier != (value.Identifier{}) {
		snapshot.Identifier = s.Identifier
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
	if err := api.KeepSelf(identifier(t, "https://auth.example/api"), t1); err != nil {
		t.Fatal(err)
	}
	if len(api.Events()) != 0 || api.Version() != 3 || api.UpdatedAt() != t0 {
		t.Errorf("events = %v, version = %d, updated = %v", api.Events(), api.Version(), api.UpdatedAt())
	}
}

func TestKeepSelfFollowsTheIdentifier(t *testing.T) {
	api := restoredSelf(t, APISnapshot{})
	if err := api.KeepSelf(identifier(t, "https://new.example/api"), t1); err != nil {
		t.Fatal(err)
	}
	if api.Identifier().String() != "https://new.example/api" || api.Version() != 4 || api.UpdatedAt() != t1 {
		t.Errorf("api = %+v", api)
	}
	changed, ok := api.Events()[0].(SelfAPIChanged)
	if !ok || changed.IdentifierBefore.String() != "https://auth.example/api" || changed.IdentifierAfter.String() != "https://new.example/api" ||
		!slices.Equal(changed.ScopesBefore, changed.ScopesAfter) {
		t.Errorf("events = %+v", api.Events())
	}
}

func TestKeepSelfFollowsTheCode(t *testing.T) {
	old := []value.Scope{value.NewScope(value.RestoreScopeName("users:read"), value.RestoreDescription("古い説明"))}
	api := restoredSelf(t, APISnapshot{Scopes: old})
	if err := api.KeepSelf(identifier(t, "https://auth.example/api"), t1); err != nil {
		t.Fatal(err)
	}
	if got := value.ScopeNames(api.Scopes()); !slices.Equal(got, []string{"users:read", "organizations:read", "sites:read"}) || api.Version() != 4 {
		t.Errorf("scopes = %v, version = %d", got, api.Version())
	}
	changed, ok := api.Events()[0].(SelfAPIChanged)
	if !ok || !slices.Equal(changed.ScopesBefore, old) || len(changed.ScopesAfter) != 3 || changed.IdentifierBefore != changed.IdentifierAfter {
		t.Errorf("events = %+v", api.Events())
	}

	// A description alone is also kept.
	described := []value.Scope{value.NewScope(value.RestoreScopeName("users:read"), value.RestoreDescription("古い説明"))}
	described = append(described, api.Scopes()[1:]...)
	api = restoredSelf(t, APISnapshot{Scopes: described})
	if err := api.KeepSelf(identifier(t, "https://auth.example/api"), t1); err != nil || len(api.Events()) != 1 {
		t.Errorf("err = %v, events = %v", err, api.Events())
	}
}

func TestKeepSelfRefusals(t *testing.T) {
	other := restoredSelf(t, APISnapshot{ID: value.RestoreAPIID("api-other001")})
	if err := other.KeepSelf(identifier(t, "https://auth.example/api"), t1); !errors.Is(err, ErrNotSelfAPI) {
		t.Errorf("other API: %v", err)
	}
	if err := restoredSelf(t, APISnapshot{}).KeepSelf(value.Identifier{}, t1); !errors.Is(err, ErrMissingIdentifier) {
		t.Errorf("zero identifier: %v", err)
	}
}

func registered(t *testing.T) *API {
	t.Helper()
	values, err := value.ValidateAPI(value.APIInput{
		Name: "注文", Description: "説明",
		Scopes: []value.ScopeInput{{Name: "orders:read"}, {Name: "orders:write"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewAPI(value.RestoreAPIID("api-orders01"), value.RestoreAppID("app-orders01"),
		identifier(t, "https://auth.example/apis/api-orders01"), values, mustAccount(t, 7), t0)
	if err != nil {
		t.Fatal(err)
	}
	return RestoreAPI(APISnapshot{
		ID: api.ID(), App: api.App(), Identifier: api.Identifier(), Name: api.Name(), Description: api.Description(),
		Scopes: api.Scopes(), Version: api.Version(), CreatedAt: t0, UpdatedAt: t0,
	})
}

func changeOf(t *testing.T, in value.APIChangeInput) value.APIChange {
	t.Helper()
	change, err := value.ValidateAPIChange(in)
	if err != nil {
		t.Fatal(err)
	}
	return change
}

func TestChange(t *testing.T) {
	api := registered(t)
	by := mustAccount(t, 9)
	name, identifier := "受注", "https://auth.example/apis/api-orders01"
	scopes := []value.ScopeInput{{Name: "orders:read", Description: "読む"}, {Name: "orders:cancel"}}
	if err := api.Change(by, 1, &identifier, changeOf(t, value.APIChangeInput{Name: &name, Scopes: &scopes}), t1); err != nil {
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
	if err := api.Change(mustAccount(t, 9), 1, nil, changeOf(t, value.APIChangeInput{Name: &same}), t1); err != nil {
		t.Fatal(err)
	}
	if len(api.Events()) != 0 || api.Version() != 1 || api.UpdatedAt() != t0 {
		t.Errorf("events = %v, version = %d", api.Events(), api.Version())
	}
}

func TestChangeRefusals(t *testing.T) {
	other := "https://other.example"
	name := "a"
	change := value.APIChangeInput{Name: &name}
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
		if err := tc.api.Change(tc.by, tc.version, tc.identifier, changeOf(t, change), t1); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", label, err)
		}
		if len(tc.api.Events()) != 0 {
			t.Errorf("%s: events = %v", label, tc.api.Events())
		}
	}
}

func restoredAppAPI(t *testing.T) *API {
	t.Helper()
	return RestoreAPI(APISnapshot{
		ID: value.RestoreAPIID("api-orders01"), App: value.RestoreAppID("app-orders01"),
		Identifier: identifier(t, "https://auth.example/apis/api-orders01"), Name: value.RestoreAPIName("注文"),
		Version: 3, CreatedAt: t0, UpdatedAt: t0,
	})
}

func TestReissueFollowsTheIdentifier(t *testing.T) {
	api := restoredAppAPI(t)
	if err := api.Reissue(identifier(t, "https://new.example/apis/api-orders01"), t1); err != nil {
		t.Fatal(err)
	}
	if api.Identifier().String() != "https://new.example/apis/api-orders01" || api.Version() != 4 || api.UpdatedAt() != t1 {
		t.Errorf("api = %+v", api)
	}
	reissued, ok := api.Events()[0].(APIIdentifierReissued)
	if !ok || reissued.API != api.ID() || reissued.IdentifierBefore.String() != "https://auth.example/apis/api-orders01" ||
		reissued.IdentifierAfter.String() != "https://new.example/apis/api-orders01" {
		t.Errorf("events = %+v", api.Events())
	}
}

func TestReissueLeavesAnUnchangedAPI(t *testing.T) {
	api := restoredAppAPI(t)
	if err := api.Reissue(identifier(t, "https://auth.example/apis/api-orders01"), t1); err != nil {
		t.Fatal(err)
	}
	if len(api.Events()) != 0 || api.Version() != 3 || api.UpdatedAt() != t0 {
		t.Errorf("events = %v, version = %d, updated = %v", api.Events(), api.Version(), api.UpdatedAt())
	}
}

func TestReissueRefusals(t *testing.T) {
	if err := restoredSelf(t, APISnapshot{}).Reissue(identifier(t, "https://new.example/api"), t1); !errors.Is(err, ErrSelfAPIImmutable) {
		t.Errorf("self: %v", err)
	}
	if err := restoredAppAPI(t).Reissue(value.Identifier{}, t1); !errors.Is(err, ErrMissingIdentifier) {
		t.Errorf("no identifier: %v", err)
	}
}
