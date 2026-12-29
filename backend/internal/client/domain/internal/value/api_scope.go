package value

import "strings"

// APIScope is a scope of one API. Another API may have a scope of the same name. The standard scopes
// (openid, profile, email and offline_access) are the auth app's own, SelfAPIID's.
type APIScope struct {
	api  APIID
	name ScopeName
}

func NewAPIScope(rawAPI, rawName string) (APIScope, error) {
	api, err := NewAPIID(rawAPI)
	if err != nil {
		return APIScope{}, err
	}
	name, err := NewScopeName(rawName)
	if err != nil {
		return APIScope{}, err
	}
	return APIScope{api: api, name: name}, nil
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAPIScope(api, name string) APIScope {
	return APIScope{api: APIID{value: api}, name: ScopeName{value: name}}
}

func (s APIScope) API() APIID      { return s.api }
func (s APIScope) Name() ScopeName { return s.name }

func (s APIScope) IsOfflineAccess() bool { return s.api == SelfAPIID && s.name == OfflineAccess }

// Compare orders scopes by API, then by name.
func (s APIScope) Compare(other APIScope) int {
	if c := strings.Compare(s.api.value, other.api.value); c != 0 {
		return c
	}
	return strings.Compare(s.name.value, other.name.value)
}
