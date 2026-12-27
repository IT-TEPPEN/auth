package claims

import (
	"reflect"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

func idToken(t *testing.T, scope string, person value.Subject, nonce string) value.IDToken {
	t.Helper()
	client, _ := value.NewClientID("app-1")
	signIn, _ := value.NewSignInID("s1")
	scopes, _ := value.ParseScopeSet(scope)
	n, _ := value.NewNonce(nonce)
	grant, err := value.NewAuthorizationGrant(value.AuthorizationGrantValues{
		Client: client, Account: person.AccountID, SignIn: signIn, Scopes: scopes, Nonce: n,
		AuthTime: time.Unix(1000, 0), Method: value.PasswordSignIn,
	})
	if err != nil {
		t.Fatal(err)
	}
	audience, _ := value.NewResourceAudience("https://auth.example/api")
	lifetime, _ := value.NewAccessTokenLifetime(5 * time.Minute)
	id, _ := value.NewTokenID("jti-1")
	tokens, err := value.NewUserTokens(grant, person, value.UserTokenSettings{Audience: audience, Lifetime: lifetime}, id, time.Unix(2000, 500))
	if err != nil {
		t.Fatal(err)
	}
	return tokens.IDToken()
}

func TestIDTokenReleasesWhatTheScopesAllow(t *testing.T) {
	person := value.Subject{
		AccountID: accountID(t, 7), Email: "a@example.com", EmailVerified: true, IsAdmin: true,
		Profile:      &value.SubjectProfile{EmployeeNum: "A001", LastName: "山田", FirstName: "太郎"},
		Organization: &value.Organization{ID: 3, Name: "課"},
	}
	base := map[string]any{
		"sub": "7", "aud": "app-1", "iat": int64(2000), "exp": int64(2300), "auth_time": int64(1000), "amr": []string{"pwd"},
	}

	if got := IDToken(idToken(t, "openid", person, "")); !reflect.DeepEqual(got, base) {
		t.Errorf("openid: %v", got)
	}

	want := map[string]any{"nonce": "n-1", "name": "山田 太郎", "family_name": "山田", "given_name": "太郎",
		"email": "a@example.com", "email_verified": true}
	for k, v := range base {
		want[k] = v
	}
	if got := IDToken(idToken(t, "openid profile email own-organization:read", person, "n-1")); !reflect.DeepEqual(got, want) {
		t.Errorf("profile email: %v", got)
	}

	person.Profile = nil
	if got := IDToken(idToken(t, "openid profile", person, "")); !reflect.DeepEqual(got, base) {
		t.Errorf("no profile yet: %v", got)
	}
}
