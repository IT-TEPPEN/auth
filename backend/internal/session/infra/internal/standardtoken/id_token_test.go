package standardtoken

import (
	"context"
	"errors"
	"testing"

	"github.com/golang-jwt/jwt/v5"

	"github.com/IT-TEPPEN/auth/internal/session/domain"
)

// An id_token_hint is read even after it expired, but only if this server signed it as an ID token.
func TestIDTokenHint(t *testing.T) {
	f := newFixture(t)
	tokens := must(NewIDTokens(f.keys, testIssuer))
	sign := func(typ, kid string, claims jwt.MapClaims) string {
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		tok.Header["typ"] = typ
		tok.Header["kid"] = kid
		return must(tok.SignedString(f.private))
	}
	expired := jwt.MapClaims{"iss": testIssuer, "sub": "123", "aud": "app-a", "iat": f.now.Unix() - 7200, "exp": f.now.Unix() - 3600}

	hint, err := tokens.Read(context.Background(), sign("JWT", "k1", expired))
	if err != nil || hint.Person() != must(domain.NewAccountID(123)) || hint.Client().String() != "app-a" {
		t.Fatalf("expired ID token = %+v, %v", hint, err)
	}
	other := jwt.MapClaims{"iss": "https://other.example", "sub": "123", "aud": "app-a"}
	system := jwt.MapClaims{"iss": testIssuer, "sub": "sysuser-a1", "aud": "app-a"}
	for name, raw := range map[string]string{
		"access token": sign("at+jwt", "k1", expired),
		"other issuer": sign("JWT", "k1", other),
		"unknown key":  sign("JWT", "k9", expired),
		"system user":  sign("JWT", "k1", system),
		"not a JWT":    "x",
	} {
		if _, err := tokens.Read(context.Background(), raw); !errors.Is(err, domain.ErrTokenInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
