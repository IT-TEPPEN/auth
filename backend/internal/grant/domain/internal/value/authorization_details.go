package value

import (
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"slices"
	"strings"
)

var ErrInvalidAuthorizationDetails = errors.New("許すことの書き方（authorization_details）が正しくありません")

// AuthorizationDetails says what a grant allows at one API (RFC 9396): one or more JSON objects, each
// allowing its actions on its targets under its conditions. The API gives actions and targets their
// meaning (ADR-015 §2).
type AuthorizationDetails struct {
	api  APIIdentifier
	json string
}

func NewAuthorizationDetails(api APIIdentifier, raw string) (AuthorizationDetails, error) {
	if api.IsZero() {
		return AuthorizationDetails{}, ErrInvalidAPIIdentifier
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var objects []map[string]any
	if err := decoder.Decode(&objects); err != nil || len(objects) == 0 {
		return AuthorizationDetails{}, ErrInvalidAuthorizationDetails
	}
	if _, err := decoder.Token(); err != io.EOF {
		return AuthorizationDetails{}, ErrInvalidAuthorizationDetails
	}
	for _, object := range objects {
		if !isVersion1(object, api) {
			return AuthorizationDetails{}, ErrInvalidAuthorizationDetails
		}
	}
	// Written again, so that the API reads what was checked: of a repeated member, only one is left.
	checked, err := json.Marshal(objects)
	if err != nil {
		return AuthorizationDetails{}, err
	}
	return AuthorizationDetails{api: api, json: string(checked)}, nil
}

func (d AuthorizationDetails) API() APIIdentifier { return d.api }

func (d AuthorizationDetails) JSON() string { return d.json }

func (d AuthorizationDetails) IsZero() bool { return d.json == "" }

func isVersion1(object map[string]any, api APIIdentifier) bool {
	_, hasTargets := object["targets"].(map[string]any)
	return hasOnly(object, "version", "type", "actions", "targets", "conditions") &&
		object["version"] == json.Number("1") &&
		object["type"] == api.String() &&
		isListOf(isAction, object["actions"]) &&
		hasTargets &&
		areConditions(object["conditions"])
}

func areConditions(member any) bool {
	conditions, ok := member.(map[string]any)
	return ok && hasOnly(conditions, "source_networks") && isListOf(isSourceNetwork, conditions["source_networks"])
}

func hasOnly(object map[string]any, names ...string) bool {
	for name := range object {
		if !slices.Contains(names, name) {
			return false
		}
	}
	return true
}

// isListOf is false for an empty list: it would leave open whether it means nothing or everything.
func isListOf(isElement func(any) bool, member any) bool {
	list, ok := member.([]any)
	return ok && len(list) > 0 && !slices.ContainsFunc(list, func(element any) bool { return !isElement(element) })
}

func isAction(element any) bool {
	action, ok := element.(string)
	return ok && action != ""
}

// widestSourceNetwork is the prefix length of the largest private blocks (10.0.0.0/8, fd00::/8). A
// wider network is no longer a place.
const widestSourceNetwork = 8

func isSourceNetwork(element any) bool {
	cidr, _ := element.(string)
	prefix, err := netip.ParsePrefix(cidr)
	return err == nil && prefix == prefix.Masked() && prefix.Bits() >= widestSourceNetwork &&
		!prefix.Addr().Is4In6() // no IPv4 caller would match it
}
