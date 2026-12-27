package jwk

import "testing"

// The thumbprint is that of RFC 7638 §3.1, and the stored JWK holds the required members only.
func TestTheThumbprintFollowsRFC7638(t *testing.T) {
	n := "0vx7agoebGcQSuuPiLJXZptN9nndrQmbXEps2aiAFbWhM78LhWx4cbbfAAtVT86zwu1RK7aPFFxuhDR1L6tSoc_BJECPebWKRXjBZCiFV4n3oknjhMstn64tZ_2W-5JsGY4Hc5n9yBXArwl93lqt7_RN5w6Cf0h4QyQ5v-65YGjQR0_FDW2QvzqY368QQMicAtaSqzs8KJZgnYb9c7d0zgdAZHzu6qMQvRL5hajrn1n91CbOpbISD08qNLyrdkt-bFTWhAI4vMQFh6WeZu0fM4lFd2NcRwr3XPksINHaQ-G_xBniIqbw0Ls1jF44-csFCur-kEgU8awapJzKnqDKgw"
	public, canonical, err := Parse([]byte(`{"kty":"RSA","n":"` + n + `","e":"AQAB","alg":"RS256","kid":"2011-04-29"}`))
	if err != nil || public == nil {
		t.Fatal(err)
	}
	if got := Thumbprint(canonical); got != "NzbLsXh8uDCcd-6MNwXF4W_7noWXFZAfHkxZsRGC9Xs" {
		t.Errorf("thumbprint = %s", got)
	}
	if string(canonical) != `{"e":"AQAB","kty":"RSA","n":"`+n+`"}` {
		t.Errorf("canonical = %s", canonical)
	}
}

func TestKeysAnAppMayNotUse(t *testing.T) {
	for name, raw := range map[string]string{
		"not JSON":         `x`,
		"null":             `null`,
		"unknown kty":      `{"kty":"oct","k":"AAAA"}`,
		"another EC curve": `{"kty":"EC","crv":"P-384","x":"AAAA","y":"AAAA"}`,
		"not on the curve": `{"kty":"EC","crv":"P-256","x":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","y":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}`,
		"short Ed25519":    `{"kty":"OKP","crv":"Ed25519","x":"AAAA"}`,
		"a private key":    `{"kty":"OKP","crv":"Ed25519","x":"11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo","d":"nWGxne_9WmC6hEr0kuwsxERJxWl7MmkZcDusAxyuf2A"}`,
	} {
		if _, canonical, err := Parse([]byte(raw)); err == nil {
			t.Errorf("%s: %s", name, canonical)
		}
	}
}
