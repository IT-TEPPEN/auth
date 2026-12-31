package value

import (
	"encoding/json"
	"errors"
	"testing"
)

const wiki = "https://auth.example/apis/api-wiki"

func detailsOf(t *testing.T, raw string) (AuthorizationDetails, error) {
	t.Helper()
	api, err := NewAPIIdentifier(wiki)
	if err != nil {
		t.Fatal(err)
	}
	return NewAuthorizationDetails(api, raw)
}

func TestAuthorizationDetailsKeepWhatTheAPIReads(t *testing.T) {
	details, err := detailsOf(t, ` [
		{"version": 1, "type": "`+wiki+`", "actions": ["read", "comment"], "targets": {"space": "team", "pages": [9007199254740993]},
			"conditions": {"source_networks": ["10.20.0.0/16", "192.0.2.7/32", "fd12:3456::/48"]}},
		{"version": 1, "type": "`+wiki+`", "actions": ["read"], "targets": {"pages": [1], "pages": [2]}, "conditions": {"source_networks": ["10.0.0.0/8"]}}
	] `)
	want := `[{"actions":["read","comment"],"conditions":{"source_networks":["10.20.0.0/16","192.0.2.7/32","fd12:3456::/48"]},"targets":{"pages":[9007199254740993],"space":"team"},"type":"` + wiki + `","version":1},` +
		`{"actions":["read"],"conditions":{"source_networks":["10.0.0.0/8"]},"targets":{"pages":[2]},"type":"` + wiki + `","version":1}]`
	if err != nil || details.JSON() != want || details.API().String() != wiki {
		t.Errorf("details = %s, %v\nwant %s", details.JSON(), err, want)
	}
}

func TestAuthorizationDetailsAreOneOrMoreObjects(t *testing.T) {
	object := objectWith(nil)
	for name, raw := range map[string]string{
		"nothing":              ``,
		"not JSON":             `wiki:read`,
		"null":                 `null`,
		"an empty array":       `[]`,
		"an object":            object,
		"more after the array": `[` + object + `] []`,
		"a null object":        `[` + object + `,null]`,
		"an empty object":      `[` + object + `,{}]`,
	} {
		refused(t, name, raw)
	}
}

// Leaving a member out must not read as allowing everything, nor a member nobody knows be skipped.
func TestAuthorizationDetailsHaveEveryMemberAndNoOther(t *testing.T) {
	for member, values := range map[string][]string{
		"version":    {``, `null`, `0`, `2`, `1.0`, `"1"`},
		"type":       {``, `null`, `"pages"`, `"https://auth.example/apis/api-other"`},
		"actions":    {``, `null`, `[]`, `"read"`, `[""]`, `[null]`, `["read", 1]`},
		"targets":    {``, `null`, `[]`, `"team"`},
		"conditions": {``, `null`, `{}`, `[]`, `{"source_networks": ["10.0.0.0/8"], "until": "18:00"}`, `{"Source_Networks": ["10.0.0.0/8"]}`},
		"Version":    {`1`},
		"project":    {`"team/app"`},
		// Of version 1, this is a condition.
		"source_networks": {`["10.0.0.0/8"]`},
	} {
		for _, value := range values {
			refused(t, member+"="+value, `[`+objectWith(nil)+`,`+objectWith(map[string]string{member: value})+`]`)
		}
	}
}

func TestSourceNetworksArePlaces(t *testing.T) {
	for name, networks := range map[string]string{
		"null":                    `null`,
		"no networks":             `[]`,
		"a network as a string":   `"10.0.0.0/8"`,
		"a number":                `[10]`,
		"an address":              `["10.0.0.1"]`,
		"a host name":             `["sandbox.example"]`,
		"an address in a network": `["10.0.0.1/8"]`,
		"everywhere":              `["0.0.0.0/0"]`,
		"everywhere in IPv6":      `["::/0"]`,
		"half of everywhere":      `["10.0.0.0/8","128.0.0.0/1"]`,
		"IPv4 written as IPv6":    `["::ffff:10.0.0.0/104"]`,
	} {
		refused(t, name, `[`+objectWith(map[string]string{"conditions": `{"source_networks":` + networks + `}`})+`]`)
	}
}

// objectWith is an object of version 1 with these members (in JSON) replaced; an empty one is left out.
func objectWith(replaced map[string]string) string {
	members := map[string]json.RawMessage{
		"version": json.RawMessage(`1`), "type": json.RawMessage(`"` + wiki + `"`), "actions": json.RawMessage(`["read"]`),
		"targets": json.RawMessage(`{}`), "conditions": json.RawMessage(`{"source_networks":["10.0.0.0/8"]}`),
	}
	for name, value := range replaced {
		if value == "" {
			delete(members, name)
			continue
		}
		members[name] = json.RawMessage(value)
	}
	object, err := json.Marshal(members)
	if err != nil {
		panic(err)
	}
	return string(object)
}

func refused(t *testing.T, name, raw string) {
	t.Helper()
	if details, err := detailsOf(t, raw); !errors.Is(err, ErrInvalidAuthorizationDetails) || !details.IsZero() {
		t.Errorf("%s: %s = %q, %v", name, raw, details.JSON(), err)
	}
}
