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
	values, err := value.ValidateAPI(value.APIInput{
		Identifier: "https://orders.example", Name: "注文", Scopes: []value.ScopeInput{{Name: "orders:read"}},
	}, value.HTTPSOnly)
	if err != nil {
		t.Fatal(err)
	}
	id, by := value.RestoreAPIID("api-orders01"), mustAccount(t, 7)
	api, err := NewAPI(id, values, by, t0)
	if err != nil {
		t.Fatal(err)
	}
	if api.ID() != id || api.IsSelf() || api.Identifier() != values.Identifier || api.Name().String() != "注文" ||
		api.Version() != 1 || api.CreatedAt() != t0 || api.UpdatedAt() != t0 || len(api.Scopes()) != 1 {
		t.Errorf("api = %+v", api)
	}
	registered, ok := api.Events()[0].(APIRegistered)
	if len(api.Events()) != 1 || !ok || registered.By != by || registered.API != id || registered.Identifier != values.Identifier ||
		!slices.Equal(registered.Scopes, values.Scopes) {
		t.Errorf("events = %+v", api.Events())
	}

	for name, tc := range map[string]struct {
		id     value.APIID
		values value.APIValues
		by     value.AccountID
		want   error
	}{
		"no id":         {value.APIID{}, values, by, value.ErrInvalidAPIID},
		"self id":       {value.SelfAPIID, values, by, ErrDuplicateAPIID},
		"no identifier": {id, value.APIValues{}, by, ErrMissingIdentifier},
		"no actor":      {id, values, value.AccountID{}, value.ErrInvalidAccountID},
	} {
		if _, err := NewAPI(tc.id, tc.values, tc.by, t0); !errors.Is(err, tc.want) {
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
