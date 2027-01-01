package value

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net/netip"
)

var ErrInvalidAuthorizationDetails = errors.New("許すことの書き方（authorization_details）が正しくありません")

// AuthorizationDetails says what a temporary token allows at one API (RFC 9396): each of its
// permissions, one at least.
type AuthorizationDetails struct {
	api         ResourceAudience
	permissions []Permission
}

// Permission allows its actions on its targets, under its conditions.
type Permission struct {
	actions    []Action
	targets    Targets
	conditions Conditions
}

// Action is in the API's own words.
type Action struct{ value string }

// Targets is a JSON object in the API's own terms. What an empty one means is the API's to say too.
type Targets struct{ object string }

// Conditions are for the API to check whenever the token is used.
type Conditions struct{ sourceNetworks []SourceNetwork }

// SourceNetwork is where the token may be used from.
type SourceNetwork struct{ prefix netip.Prefix }

// widestSourceNetwork is the prefix length of the largest private blocks (10.0.0.0/8, fd00::/8). A
// wider network is no longer a place.
const widestSourceNetwork = 8

func NewAction(s string) (Action, error) {
	if s == "" {
		return Action{}, ErrInvalidAuthorizationDetails
	}
	return Action{value: s}, nil
}

func NewTargets(object string) (Targets, error) {
	if v := jsontext.Value(object); !v.IsValid() || v.Kind() != jsontext.KindBeginObject {
		return Targets{}, ErrInvalidAuthorizationDetails
	}
	return Targets{object: object}, nil
}

func NewSourceNetwork(cidr string) (SourceNetwork, error) {
	prefix, err := netip.ParsePrefix(cidr)
	if err != nil || prefix != prefix.Masked() || prefix.Bits() < widestSourceNetwork ||
		prefix.Addr().Is4In6() { // no IPv4 caller would match it
		return SourceNetwork{}, ErrInvalidAuthorizationDetails
	}
	return SourceNetwork{prefix: prefix}, nil
}

// permissionJSON is an object of authorization_details (ADR-015 §2).
type permissionJSON struct {
	Version    int            `json:"version"`
	Type       string         `json:"type"`
	Actions    []string       `json:"actions"`
	Targets    jsontext.Value `json:"targets"`
	Conditions struct {
		SourceNetworks []string `json:"source_networks"`
	} `json:"conditions"`
}

const permissionVersion = 1

// ParseAuthorizationDetails returns ErrInvalidAuthorizationDetails unless every object is for api and
// has all the members of permissionJSON, and no other: a misspelled one would allow more than was meant.
func ParseAuthorizationDetails(api ResourceAudience, raw string) (AuthorizationDetails, error) {
	if api.IsZero() {
		return AuthorizationDetails{}, ErrInvalidResourceAudience
	}
	var objects []permissionJSON
	if err := json.Unmarshal([]byte(raw), &objects, json.RejectUnknownMembers(true)); err != nil {
		return AuthorizationDetails{}, ErrInvalidAuthorizationDetails
	}
	permissions, err := eachOf(objects, func(object permissionJSON) (Permission, error) {
		if object.Version != permissionVersion || object.Type != api.String() {
			return Permission{}, ErrInvalidAuthorizationDetails
		}
		return object.permission()
	})
	if err != nil {
		return AuthorizationDetails{}, err
	}
	return AuthorizationDetails{api: api, permissions: permissions}, nil
}

func (in permissionJSON) permission() (Permission, error) {
	actions, err := eachOf(in.Actions, NewAction)
	if err != nil {
		return Permission{}, err
	}
	targets, err := NewTargets(string(in.Targets))
	if err != nil {
		return Permission{}, err
	}
	networks, err := eachOf(in.Conditions.SourceNetworks, NewSourceNetwork)
	if err != nil {
		return Permission{}, err
	}
	return Permission{actions: actions, targets: targets, conditions: Conditions{sourceNetworks: networks}}, nil
}

// eachOf refuses an empty list: it would leave open whether it allows nothing or everything.
func eachOf[In, Out any](list []In, parse func(In) (Out, error)) ([]Out, error) {
	if len(list) == 0 {
		return nil, ErrInvalidAuthorizationDetails
	}
	out := make([]Out, len(list))
	for i, in := range list {
		var err error
		if out[i], err = parse(in); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (d AuthorizationDetails) API() ResourceAudience { return d.api }

func (d AuthorizationDetails) IsZero() bool { return len(d.permissions) == 0 }

// MarshalJSON writes what ParseAuthorizationDetails reads.
func (d AuthorizationDetails) MarshalJSON() ([]byte, error) {
	objects := make([]permissionJSON, len(d.permissions))
	for i, p := range d.permissions {
		object := permissionJSON{Version: permissionVersion, Type: d.api.String(), Targets: jsontext.Value(p.targets.object)}
		for _, action := range p.actions {
			object.Actions = append(object.Actions, action.value)
		}
		for _, network := range p.conditions.sourceNetworks {
			object.Conditions.SourceNetworks = append(object.Conditions.SourceNetworks, network.prefix.String())
		}
		objects[i] = object
	}
	return json.Marshal(objects)
}
