package value

import (
	"cmp"
	"errors"
	"maps"
	"slices"
)

var ErrInvalidAPIID = errors.New("API の ID が正しくありません")

// APIID is the ID of another app's API, which the client context issues.
type APIID struct{ value string }

func NewAPIID(s string) (APIID, error) {
	if s == "" || !isVisibleASCII(s) {
		return APIID{}, ErrInvalidAPIID
	}
	return APIID{value: s}, nil
}

func (id APIID) String() string { return id.value }

// APIScopes are scopes of other apps' APIs. Two APIs may have scopes of the same name (ADR-026 §5).
// The auth app's own scopes are a ScopeSet.
type APIScopes struct{ byAPI map[APIID]ScopeSet }

// NewAPIScopes leaves out the APIs without scopes.
func NewAPIScopes(byAPI map[APIID]ScopeSet) APIScopes {
	kept := maps.Clone(byAPI)
	maps.DeleteFunc(kept, func(_ APIID, scopes ScopeSet) bool { return scopes.IsEmpty() })
	return APIScopes{byAPI: kept}
}

// APIs are those with scopes, sorted by ID.
func (s APIScopes) APIs() []APIID {
	return slices.SortedFunc(maps.Keys(s.byAPI), func(a, b APIID) int { return cmp.Compare(a.value, b.value) })
}

func (s APIScopes) Of(api APIID) ScopeSet { return s.byAPI[api] }

func (s APIScopes) IsEmpty() bool { return len(s.byAPI) == 0 }

// Union is the scopes in s or other.
func (s APIScopes) Union(other APIScopes) APIScopes {
	all := map[APIID]ScopeSet{}
	maps.Copy(all, s.byAPI)
	for api, scopes := range other.byAPI {
		all[api] = all[api].Union(scopes)
	}
	return APIScopes{byAPI: all}
}

// Intersect keeps the scopes with a name in names, whichever API they are of.
func (s APIScopes) Intersect(names ScopeSet) APIScopes {
	kept := map[APIID]ScopeSet{}
	for api, scopes := range s.byAPI {
		kept[api] = scopes.Intersect(names)
	}
	return NewAPIScopes(kept)
}
