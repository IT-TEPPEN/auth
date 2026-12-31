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

// AuthorizationDetails says what a grant allows at one API (RFC 9396): one or more JSON objects, in
// the API's own terms. Only two members mean something here, and every object has them:
//   - type, the API's identifier;
//   - source_networks, the networks the token may be used from (CIDR).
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
		if object["type"] != api.String() || !areSourceNetworks(object["source_networks"]) {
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

func areSourceNetworks(member any) bool {
	networks, ok := member.([]any)
	return ok && len(networks) > 0 && !slices.ContainsFunc(networks, func(network any) bool { return !isSourceNetwork(network) })
}

// widestSourceNetwork is the prefix length of the largest private blocks (10.0.0.0/8, fd00::/8). A
// wider network is no longer a place.
const widestSourceNetwork = 8

func isSourceNetwork(network any) bool {
	cidr, _ := network.(string)
	prefix, err := netip.ParsePrefix(cidr)
	return err == nil && prefix == prefix.Masked() && prefix.Bits() >= widestSourceNetwork &&
		!prefix.Addr().Is4In6() // no IPv4 caller would match it
}
