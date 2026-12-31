package value

import (
	"errors"
	"strings"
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
		{"type": "`+wiki+`", "source_networks": ["10.20.0.0/16", "192.0.2.7/32", "fd12:3456::/48"], "pages": [9007199254740993], "actions": {"comment": true}},
		{"type": "`+wiki+`", "source_networks": ["10.0.0.0/8"], "pages": [1], "pages": [2]}
	] `)
	want := `[{"actions":{"comment":true},"pages":[9007199254740993],"source_networks":["10.20.0.0/16","192.0.2.7/32","fd12:3456::/48"],"type":"` + wiki + `"},` +
		`{"pages":[2],"source_networks":["10.0.0.0/8"],"type":"` + wiki + `"}]`
	if err != nil || details.JSON() != want || details.API().String() != wiki {
		t.Errorf("details = %s, %v\nwant %s", details.JSON(), err, want)
	}
}

func TestAuthorizationDetailsNameTheAPIAndThePlace(t *testing.T) {
	object := func(networks string) string { return `{"type":"` + wiki + `","source_networks":` + networks + `}` }
	for name, raw := range map[string]string{
		"nothing":                 ``,
		"not JSON":                `wiki:read`,
		"null":                    `null`,
		"an empty array":          `[]`,
		"an object":               object(`["10.0.0.0/8"]`),
		"more after the array":    `[` + object(`["10.0.0.0/8"]`) + `] []`,
		"a null object":           `[null]`,
		"no type":                 `[{"source_networks":["10.0.0.0/8"]}]`,
		"another API":             `[` + object(`["10.0.0.0/8"]`) + `,{"type":"https://auth.example/apis/api-other","source_networks":["10.0.0.0/8"]}]`,
		"no place":                `[{"type":"` + wiki + `"}]`,
		"no place in the second":  `[` + object(`["10.0.0.0/8"]`) + `,{"type":"` + wiki + `"}]`,
		"no networks":             `[` + object(`[]`) + `]`,
		"a network as a string":   `[` + object(`"10.0.0.0/8"`) + `]`,
		"a number":                `[` + object(`[10]`) + `]`,
		"an address":              `[` + object(`["10.0.0.1"]`) + `]`,
		"a host name":             `[` + object(`["sandbox.example"]`) + `]`,
		"an address in a network": `[` + object(`["10.0.0.1/8"]`) + `]`,
		"everywhere":              `[` + object(`["0.0.0.0/0"]`) + `]`,
		"everywhere in IPv6":      `[` + object(`["::/0"]`) + `]`,
		"half of everywhere":      `[` + object(`["10.0.0.0/8","128.0.0.0/1"]`) + `]`,
		"IPv4 written as IPv6":    `[` + object(`["::ffff:10.0.0.0/104"]`) + `]`,
	} {
		if details, err := detailsOf(t, raw); !errors.Is(err, ErrInvalidAuthorizationDetails) || !details.IsZero() {
			t.Errorf("%s: %s = %q, %v", name, strings.TrimSpace(raw), details.JSON(), err)
		}
	}
}
