package value

import (
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"
)

const wiki = "https://auth.example/apis/api-wiki"

func detailsOf(t *testing.T, raw string) (AuthorizationDetails, error) {
	t.Helper()
	api, err := NewResourceAudience(wiki)
	if err != nil {
		t.Fatal(err)
	}
	return ParseAuthorizationDetails(api, raw)
}

func TestAuthorizationDetailsAreWrittenAsTheyWereRead(t *testing.T) {
	raw := `[{"version":1,"type":"` + wiki + `","actions":["read","comment"],"targets":{"space":"team","pages":[9007199254740993]},` +
		`"conditions":{"source_networks":["10.20.0.0/16","192.0.2.7/32","fd12:3456::/48"]}},` +
		`{"version":1,"type":"` + wiki + `","actions":["read"],"targets":{},"conditions":{"source_networks":["10.0.0.0/8"]}}]`
	details, err := detailsOf(t, " "+strings.ReplaceAll(raw, `,"`, ", \n\"")+" ")
	if err != nil || details.API().String() != wiki {
		t.Fatalf("details of %s, %v", details.API(), err)
	}
	if written, err := json.Marshal(details); err != nil || string(written) != raw {
		t.Errorf("written %s, %v\nwant %s", written, err, raw)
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
	if _, err := detailsOf(t, `[`+objectWith(nil)+`]`); err != nil {
		t.Fatal(err)
	}
	for member, values := range map[string][]string{
		"version":    {``, `null`, `0`, `2`, `1.0`, `"1"`},
		"type":       {``, `null`, `"pages"`, `"https://auth.example/apis/api-other"`},
		"actions":    {``, `null`, `[]`, `"read"`, `[""]`, `[null]`, `["read", 1]`},
		"targets":    {``, `null`, `[]`, `"team"`, `{"pages": [1], "pages": [2]}`},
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
	twice := strings.Replace(objectWith(nil), `"actions"`, `"actions":["delete"],"actions"`, 1)
	refused(t, "actions twice", `[`+twice+`]`)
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

// objectWith is an object with these members (in JSON) replaced; an empty one is left out.
func objectWith(replaced map[string]string) string {
	members := map[string]string{
		"version": `1`, "type": `"` + wiki + `"`, "actions": `["read"]`, "targets": `{}`, "conditions": `{"source_networks":["10.0.0.0/8"]}`,
	}
	for name, value := range replaced {
		members[name] = value
	}
	var object []string
	for name, value := range members {
		if value != "" {
			object = append(object, `"`+name+`":`+value)
		}
	}
	return `{` + strings.Join(object, ",") + `}`
}

func refused(t *testing.T, name, raw string) {
	t.Helper()
	if details, err := detailsOf(t, raw); !errors.Is(err, ErrInvalidAuthorizationDetails) || !details.IsZero() {
		t.Errorf("%s: %s = %v, %v", name, raw, details, err)
	}
}

func TestTargetsAreAnObject(t *testing.T) {
	for _, object := range []string{``, `null`, `[]`, `{`, `{} {}`, `{"pages":1,"pages":2}`} {
		if targets, err := NewTargets(object); !errors.Is(err, ErrInvalidAuthorizationDetails) {
			t.Errorf("%q = %v, %v", object, targets, err)
		}
	}
}
